package shifts

import (
	"context"
	"database/sql"
	"slices"

	"pos/internal/database"
	"pos/internal/domain"
)

const (
	defaultOpeningFloat = 200000
	shiftSalesGoal      = 1200000
)

type SalesTotalsFinder interface {
	FindSalesTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID ShiftID) (SalesTotals, error)
}

type CashMovementTotalsFinder interface {
	FindCashMovementTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID ShiftID) (CashMovementTotals, error)
}

type RefundTotalsFinder interface {
	FindRefundTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID ShiftID) (RefundTotals, error)
}

type ActingUserFinder interface {
	FindActingUserWith(ctx context.Context, permission domain.PermissionCode) (domain.UserID, error)
}

type TotalsFinders struct {
	Sales         SalesTotalsFinder
	CashMovements CashMovementTotalsFinder
	Refunds       RefundTotalsFinder
}

type RegisterService struct {
	ctx   context.Context
	store *Store
}

type DenominationService struct{}

type ShiftService struct {
	ctx         context.Context
	store       *Store
	totals      TotalsFinders
	actingUsers ActingUserFinder
}

type RegisterStatusService struct {
	ctx    context.Context
	store  *Store
	totals TotalsFinders
}

func (finders TotalsFinders) findActivity(ctx context.Context, querier database.Querier, shiftID ShiftID) (shiftActivity, error) {
	salesTotals, err := finders.Sales.FindSalesTotalsByShiftID(ctx, querier, shiftID)
	if err != nil {
		return shiftActivity{}, err
	}
	return finders.findCashActivity(ctx, querier, shiftID, salesTotals)
}

func (finders TotalsFinders) findCashActivity(ctx context.Context, querier database.Querier, shiftID ShiftID, salesTotals SalesTotals) (shiftActivity, error) {
	cashMovementTotals, err := finders.CashMovements.FindCashMovementTotalsByShiftID(ctx, querier, shiftID)
	if err != nil {
		return shiftActivity{}, err
	}
	refundTotals, err := finders.Refunds.FindRefundTotalsByShiftID(ctx, querier, shiftID)
	return shiftActivity{sales: salesTotals, cashMovements: cashMovementTotals, refunds: refundTotals}, err
}

func NewRegisterService(store *Store) *RegisterService {
	return &RegisterService{store: store}
}

func (service *RegisterService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *RegisterService) Index() ([]RegisterResource, error) {
	registers, err := service.store.FindActiveRegisters(service.ctx)
	if err != nil {
		return nil, err
	}
	return toRegisterResources(registers), nil
}

func NewDenominationService() *DenominationService {
	return &DenominationService{}
}

func (service *DenominationService) Index() []int64 {
	return slices.Clone(denominations)
}

func NewShiftService(store *Store, totals TotalsFinders, actingUsers ActingUserFinder) *ShiftService {
	return &ShiftService{store: store, totals: totals, actingUsers: actingUsers}
}

func (service *ShiftService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *ShiftService) Store(request OpenShiftRequest) (ShiftResource, error) {
	actingUserID, err := service.findShiftOpener(service.ctx, request)
	if err != nil {
		return ShiftResource{}, err
	}
	openedShift, err := service.openShift(service.ctx, request, actingUserID)
	if err != nil {
		return ShiftResource{}, err
	}
	return toShiftResource(openedShift, shiftActivity{}), nil
}

func (service *ShiftService) findShiftOpener(ctx context.Context, request OpenShiftRequest) (domain.UserID, error) {
	actingUserID, err := service.actingUsers.FindActingUserWith(ctx, domain.PermissionShiftOpen)
	if err != nil {
		return 0, err
	}
	return actingUserID, service.ensureShiftCanBeOpened(ctx, request)
}

func (service *ShiftService) ensureShiftCanBeOpened(ctx context.Context, request OpenShiftRequest) error {
	if err := request.validate(); err != nil {
		return err
	}
	if err := service.ensureNoShiftIsOpen(ctx); err != nil {
		return err
	}
	return service.ensureRegisterExists(ctx, request.RegisterID)
}

func (service *ShiftService) ensureNoShiftIsOpen(ctx context.Context) error {
	openShift, err := service.store.FindOpenShift(ctx)
	if err != nil {
		return err
	}
	if openShift != nil {
		return ErrShiftAlreadyOpen
	}
	return nil
}

func (service *ShiftService) ensureRegisterExists(ctx context.Context, registerID RegisterID) error {
	registerExists, err := service.store.ExistsActiveRegisterByID(ctx, registerID)
	if err != nil {
		return err
	}
	if !registerExists {
		return ErrRegisterNotFound
	}
	return nil
}

func (service *ShiftService) openShift(ctx context.Context, request OpenShiftRequest, actingUserID domain.UserID) (Shift, error) {
	if err := service.store.InsertOpenShift(ctx, buildOpenShiftFrom(request, actingUserID)); err != nil {
		return Shift{}, err
	}
	return service.findRequiredOpenShift(ctx)
}

func buildOpenShiftFrom(request OpenShiftRequest, actingUserID domain.UserID) Shift {
	return Shift{
		RegisterID:   request.RegisterID,
		OpenedBy:     User{ID: actingUserID},
		OpenedAt:     domain.CurrentTimestamp(),
		OpeningFloat: request.OpeningFloat,
		SalesGoal:    shiftSalesGoal,
		OpeningNote:  request.trimmedNote(),
	}
}

func (service *ShiftService) findRequiredOpenShift(ctx context.Context) (Shift, error) {
	return NewOpenShiftReader(service.store).FindOpenShift(ctx)
}

func (service *ShiftService) Update(request CloseShiftRequest) (ClosingAuditResource, error) {
	actingUserID, err := service.findShiftCloser(service.ctx, request)
	if err != nil {
		return ClosingAuditResource{}, err
	}
	closedShift, err := service.closeOpenShift(service.ctx, request, actingUserID)
	if err != nil {
		return ClosingAuditResource{}, err
	}
	return toClosingAuditResource(closedShift), nil
}

func (service *ShiftService) findShiftCloser(ctx context.Context, request CloseShiftRequest) (domain.UserID, error) {
	actingUserID, err := service.actingUsers.FindActingUserWith(ctx, domain.PermissionShiftClose)
	if err != nil {
		return 0, err
	}
	return actingUserID, request.validate()
}

func (service *ShiftService) closeOpenShift(ctx context.Context, request CloseShiftRequest, actingUserID domain.UserID) (Shift, error) {
	transaction, err := service.store.Begin(ctx)
	if err != nil {
		return Shift{}, err
	}
	defer transaction.Rollback()
	closedShift, err := service.closeWithin(ctx, transaction, request, actingUserID)
	if err != nil {
		return Shift{}, err
	}
	return closedShift, transaction.Commit()
}

func (service *ShiftService) closeWithin(ctx context.Context, transaction *sql.Tx, request CloseShiftRequest, actingUserID domain.UserID) (Shift, error) {
	shiftToClose, err := service.store.MarkOpenShiftClosed(ctx, transaction, actingUserID, domain.CurrentTimestamp())
	if err != nil {
		return Shift{}, err
	}
	activity, err := service.totals.findActivity(ctx, transaction, shiftToClose.ID)
	if err != nil {
		return Shift{}, err
	}
	return service.saveClosingAudit(ctx, transaction, shiftToClose, request, activity)
}

func (service *ShiftService) saveClosingAudit(ctx context.Context, transaction *sql.Tx, shift Shift, request CloseShiftRequest, activity shiftActivity) (Shift, error) {
	closedShift, err := withClosingAudit(shift, request, activity)
	if err != nil {
		return Shift{}, err
	}
	return closedShift, service.store.SaveClosingAudit(ctx, transaction, closedShift, request.cashCountLines())
}

func withClosingAudit(shift Shift, request CloseShiftRequest, activity shiftActivity) (Shift, error) {
	cashCounted, err := request.cashCounted()
	if err != nil {
		return Shift{}, err
	}
	cashExpected, err := activity.expectedCash(shift.OpeningFloat)
	shift.CoinsCounted = request.CoinsCounted
	shift.CashCounted = cashCounted
	shift.CashExpected = cashExpected
	shift.CashDifference = cashCounted - cashExpected
	shift.NextFloat = request.NextFloat
	shift.closingActivity = activity
	return shift, err
}

func NewRegisterStatusService(store *Store, totals TotalsFinders) *RegisterStatusService {
	return &RegisterStatusService{store: store, totals: totals}
}

func (service *RegisterStatusService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *RegisterStatusService) Show() (RegisterStatusResource, error) {
	openShift, err := service.findOpenShiftResource(service.ctx)
	if err != nil {
		return RegisterStatusResource{}, err
	}
	return service.withNextShift(service.ctx, RegisterStatusResource{Shift: openShift})
}

func (service *RegisterStatusService) findOpenShiftResource(ctx context.Context) (*ShiftResource, error) {
	openShift, err := service.store.FindOpenShift(ctx)
	if err != nil || openShift == nil {
		return nil, err
	}
	activity, err := service.totals.findActivity(ctx, service.store.Querier(), openShift.ID)
	shiftResource := toShiftResource(*openShift, activity)
	return &shiftResource, err
}

func (service *RegisterStatusService) withNextShift(ctx context.Context, status RegisterStatusResource) (RegisterStatusResource, error) {
	lastShiftID, err := service.store.FindLastShiftID(ctx)
	if err != nil {
		return status, err
	}
	status.NextShiftID = lastShiftID + 1
	return service.withLastClosing(ctx, status)
}

func (service *RegisterStatusService) withLastClosing(ctx context.Context, status RegisterStatusResource) (RegisterStatusResource, error) {
	status.SuggestedOpeningFloat = defaultOpeningFloat
	lastClosedShift, err := service.store.FindLastClosedShift(ctx)
	if err != nil || lastClosedShift == nil {
		return status, err
	}
	lastClosing := toClosingAuditResource(*lastClosedShift)
	status.LastClosing = &lastClosing
	status.SuggestedOpeningFloat = lastClosedShift.NextFloat
	return status, nil
}
