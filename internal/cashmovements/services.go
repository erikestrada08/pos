package cashmovements

import (
	"context"
	"database/sql"
	"errors"

	"pos/internal/database"
	"pos/internal/domain"
	"pos/internal/shifts"
)

type OpenShiftFinder interface {
	FindOpenShift(ctx context.Context) (shifts.Shift, error)
}

type ExpectedCashFinder interface {
	FindOpenShiftWithExpectedCash(ctx context.Context, querier database.Querier) (shifts.Shift, int64, error)
}

type ActingUserFinder interface {
	FindActingUserWith(ctx context.Context, permission domain.PermissionCode) (domain.UserID, error)
}

type CashMovementCategoryService struct {
	ctx   context.Context
	store *Store
}

type CashMovementService struct {
	ctx          context.Context
	store        *Store
	openShifts   OpenShiftFinder
	expectedCash ExpectedCashFinder
	actingUsers  ActingUserFinder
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

func NewCashMovementService(store *Store, openShifts OpenShiftFinder, expectedCash ExpectedCashFinder, actingUsers ActingUserFinder) *CashMovementService {
	return &CashMovementService{store: store, openShifts: openShifts, expectedCash: expectedCash, actingUsers: actingUsers}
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
	cashMovement, err := service.buildCashMovement(service.ctx, request)
	if err != nil {
		return CashMovementResource{}, err
	}
	storedCashMovement, err := service.recordWithinCashLimit(service.ctx, cashMovement)
	if err != nil {
		return CashMovementResource{}, err
	}
	return toCashMovementResource(storedCashMovement), nil
}

func (service *CashMovementService) buildCashMovement(ctx context.Context, request StoreCashMovementRequest) (CashMovement, error) {
	actingUserID, err := service.findCashMovementAuthor(ctx, request)
	if err != nil {
		return CashMovement{}, err
	}
	category, err := service.store.FindActiveCategoryByID(ctx, request.CategoryID)
	return CashMovement{
		UserID:    actingUserID,
		CreatedAt: domain.CurrentTimestamp(),
		Category:  category,
		Amount:    request.Amount,
		Note:      request.trimmedNote(),
	}, err
}

func (service *CashMovementService) findCashMovementAuthor(ctx context.Context, request StoreCashMovementRequest) (domain.UserID, error) {
	actingUserID, err := service.actingUsers.FindActingUserWith(ctx, domain.PermissionCashMovementManage)
	if err != nil {
		return 0, err
	}
	return actingUserID, request.validate()
}

func (service *CashMovementService) recordWithinCashLimit(ctx context.Context, cashMovement CashMovement) (CashMovement, error) {
	transaction, err := service.store.Begin(ctx)
	if err != nil {
		return CashMovement{}, err
	}
	defer transaction.Rollback()
	storedCashMovement, err := service.insertWithinCashLimit(ctx, transaction, cashMovement)
	if err != nil {
		return CashMovement{}, err
	}
	return storedCashMovement, transaction.Commit()
}

func (service *CashMovementService) insertWithinCashLimit(ctx context.Context, transaction *sql.Tx, cashMovement CashMovement) (CashMovement, error) {
	openShift, expectedCash, err := service.expectedCash.FindOpenShiftWithExpectedCash(ctx, transaction)
	if err != nil {
		return CashMovement{}, err
	}
	if cashMovement.exceedsCash(expectedCash) {
		return CashMovement{}, ErrCashMovementExceedsCash
	}
	cashMovement.ShiftID = openShift.ID
	return service.store.Insert(ctx, transaction, cashMovement)
}
