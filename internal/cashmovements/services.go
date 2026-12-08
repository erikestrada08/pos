package cashmovements

import (
	"context"
	"errors"

	"pos/internal/domain"
	"pos/internal/shifts"
)

type OpenShiftFinder interface {
	FindOpenShift(ctx context.Context) (shifts.Shift, error)
}

type ActingUserFinder interface {
	FindActingUserID(ctx context.Context) (domain.UserID, error)
}

type CashMovementCategoryService struct {
	ctx   context.Context
	store *Store
}

type CashMovementService struct {
	ctx         context.Context
	store       *Store
	openShifts  OpenShiftFinder
	actingUsers ActingUserFinder
}

func NewCashMovementCategoryService(store *Store) *CashMovementCategoryService {
	return &CashMovementCategoryService{store: store}
}

func (service *CashMovementCategoryService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *CashMovementCategoryService) Index() ([]CategoryResource, error) {
	categories, err := service.store.FindActiveCategories(service.ctx)
	if err != nil {
		return nil, err
	}
	return toCategoryResources(categories), nil
}

func NewCashMovementService(store *Store, openShifts OpenShiftFinder, actingUsers ActingUserFinder) *CashMovementService {
	return &CashMovementService{store: store, openShifts: openShifts, actingUsers: actingUsers}
}

func (service *CashMovementService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *CashMovementService) Index() ([]CashMovementResource, error) {
	openShift, err := service.openShifts.FindOpenShift(service.ctx)
	if errors.Is(err, shifts.ErrRegisterClosed) {
		return []CashMovementResource{}, nil
	}
	if err != nil {
		return nil, err
	}
	return service.listMovementsOf(service.ctx, openShift.ID)
}

func (service *CashMovementService) listMovementsOf(ctx context.Context, shiftID shifts.ShiftID) ([]CashMovementResource, error) {
	cashMovements, err := service.store.FindByShiftID(ctx, shiftID)
	if err != nil {
		return nil, err
	}
	return toCashMovementResources(cashMovements), nil
}

func (service *CashMovementService) Store(request StoreCashMovementRequest) (CashMovementResource, error) {
	if err := request.validate(); err != nil {
		return CashMovementResource{}, err
	}
	cashMovement, err := service.buildCashMovement(service.ctx, request)
	if err != nil {
		return CashMovementResource{}, err
	}
	return service.recordCashMovement(service.ctx, cashMovement)
}

func (service *CashMovementService) buildCashMovement(ctx context.Context, request StoreCashMovementRequest) (CashMovement, error) {
	attribution, err := service.findAttribution(ctx)
	if err != nil {
		return CashMovement{}, err
	}
	category, err := service.store.FindActiveCategoryByID(ctx, request.CategoryID)
	return CashMovement{
		ShiftID:   attribution.shiftID,
		UserID:    attribution.userID,
		CreatedAt: domain.CurrentTimestamp(),
		Category:  category,
		Amount:    request.Amount,
		Note:      request.trimmedNote(),
	}, err
}

func (service *CashMovementService) findAttribution(ctx context.Context) (cashMovementAttribution, error) {
	actingUserID, err := service.actingUsers.FindActingUserID(ctx)
	if err != nil {
		return cashMovementAttribution{}, err
	}
	openShift, err := service.openShifts.FindOpenShift(ctx)
	return cashMovementAttribution{shiftID: openShift.ID, userID: actingUserID}, err
}

func (service *CashMovementService) recordCashMovement(ctx context.Context, cashMovement CashMovement) (CashMovementResource, error) {
	storedCashMovement, err := service.store.Insert(ctx, cashMovement)
	if err != nil {
		return CashMovementResource{}, err
	}
	return toCashMovementResource(storedCashMovement), nil
}
