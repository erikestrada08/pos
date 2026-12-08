package shifts

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"pos/internal/database"
	"pos/internal/database/databasetest"
	"pos/internal/domain"
)

const shiftFixtures = `
	INSERT INTO register (id, name, deleted_at) VALUES
		(101, 'Caja prueba A', NULL),
		(102, 'Caja prueba B', NULL),
		(103, 'Caja prueba eliminada', '2026-01-01T00:00:00.000Z');
	INSERT INTO role (id, name) VALUES (101, 'Rol prueba');
	INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES
		(101, 101, '101', 'Juan Pérez Gómez', 'hash'),
		(102, 101, '102', 'Beto Ruiz', 'hash');`

const (
	countCashCountLinesByShiftID = `SELECT COUNT(*) FROM shift_cash_count WHERE shift_id = ?`
	selectShiftUsersByID         = `SELECT opened_by_user_id, closed_by_user_id FROM shift WHERE id = ?`
	countShifts                  = `SELECT COUNT(*) FROM shift`
)

var errSessionRequired = domain.DomainError{Code: "AUTH_SESSION_REQUIRED", Message: "La sesión expiró, inicia sesión"}

var errPermissionDenied = domain.DomainError{Code: "AUTH_PERMISSION_DENIED", Message: "No tienes permiso para esta operación"}

type fakeActingUsers struct {
	userID           domain.UserID
	err              error
	deniedPermission domain.PermissionCode
}

func (actingUsers *fakeActingUsers) FindActingUserWith(ctx context.Context, permission domain.PermissionCode) (domain.UserID, error) {
	if permission == actingUsers.deniedPermission {
		return 0, errPermissionDenied
	}
	return actingUsers.userID, actingUsers.err
}

type fakeTotals struct {
	sales         SalesTotals
	cashMovements CashMovementTotals
	refunds       RefundTotals
}

func (totals fakeTotals) FindSalesTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID ShiftID) (SalesTotals, error) {
	return totals.sales, nil
}

func (totals fakeTotals) FindCashMovementTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID ShiftID) (CashMovementTotals, error) {
	return totals.cashMovements, nil
}

func (totals fakeTotals) FindRefundTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID ShiftID) (RefundTotals, error) {
	return totals.refunds, nil
}

type shiftsFixture struct {
	database      *sql.DB
	store         *Store
	shiftService  *ShiftService
	statusService *RegisterStatusService
	actingUsers   *fakeActingUsers
}

func openShifts(t *testing.T, totals fakeTotals) shiftsFixture {
	t.Helper()
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, shiftFixtures)
	store := NewStore(testDatabase)
	finders := TotalsFinders{Sales: totals, CashMovements: totals, Refunds: totals}
	actingUsers := &fakeActingUsers{userID: 101}
	shiftService := NewShiftService(store, finders, actingUsers)
	shiftService.SetContext(context.Background())
	statusService := NewRegisterStatusService(store, finders)
	statusService.SetContext(context.Background())
	return shiftsFixture{database: testDatabase, store: store, shiftService: shiftService, statusService: statusService, actingUsers: actingUsers}
}

func (fixture shiftsFixture) open(t *testing.T, openingFloat int64) ShiftResource {
	t.Helper()
	openedShift, err := fixture.shiftService.Store(OpenShiftRequest{RegisterID: 101, OpeningFloat: openingFloat, OpeningNote: "  inicio  "})
	if err != nil {
		t.Fatalf("open shift: %v", err)
	}
	return openedShift
}

func (fixture shiftsFixture) status(t *testing.T) RegisterStatusResource {
	t.Helper()
	status, err := fixture.statusService.Show()
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	return status
}

func TestSchemaRejectsTwoOpenShiftsOnSameRegister(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	insertOpen := `INSERT INTO shift (register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal) VALUES (101, 101, 'open', '2026-01-01T00:00:00.000Z', 0, 0)`
	databasetest.Exec(t, fixture.database, insertOpen)
	databasetest.ExecExpectingFailure(t, fixture.database, insertOpen)
}

func TestOpenShiftReaderFailsWhenRegisterIsClosed(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	_, err := NewOpenShiftReader(fixture.store).FindOpenShift(context.Background())
	if !errors.Is(err, ErrRegisterClosed) {
		t.Fatalf("got %v", err)
	}
	fixture.open(t, 0)
	openShift, err := NewOpenShiftReader(fixture.store).FindOpenShift(context.Background())
	if err != nil || openShift.RegisterName != "Caja prueba A" {
		t.Fatalf("got %+v, %v", openShift, err)
	}
}

func TestRegisterIndexListsActiveRegisters(t *testing.T) {
	service := NewRegisterService(openShifts(t, fakeTotals{}).store)
	service.SetContext(context.Background())
	registers, err := service.Index()
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	names := []string{}
	for _, register := range registers {
		names = append(names, register.Name)
	}
	if !slices.Contains(names, "Caja prueba A") || slices.Contains(names, "Caja prueba eliminada") {
		t.Fatalf("got %v", names)
	}
}

func TestDenominationIndexListsBillsFromHighestToLowest(t *testing.T) {
	expected := []int64{100000, 50000, 20000, 10000, 5000, 2000, 1000}
	if got := NewDenominationService().Index(); !slices.Equal(got, expected) {
		t.Fatalf("got %v", got)
	}
}

func TestOpenShiftStartsWithZeroTotalsAndGoal(t *testing.T) {
	fixture := openShifts(t, fakeTotals{sales: SalesTotals{Tickets: 9}})
	openedShift := fixture.open(t, 200000)
	if openedShift.OpeningFloat != 200000 || openedShift.SalesGoal != shiftSalesGoal || openedShift.Totals.Tickets != 0 {
		t.Fatalf("got %+v", openedShift)
	}
	if openedShift.OpeningNote != "inicio" || openedShift.RegisterName != "Caja prueba A" {
		t.Fatalf("got %+v", openedShift)
	}
	if openedShift.Cashier != (CashierResource{ID: 101, Name: "Juan Pérez Gómez", Initials: "JP"}) {
		t.Fatalf("got %+v", openedShift)
	}
	if status := fixture.status(t); status.Shift == nil || status.Shift.ID != openedShift.ID {
		t.Fatalf("status does not show the open shift: %+v", status.Shift)
	}
}

func TestOpenShiftRejectsInvalidRequests(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	cases := []struct {
		request  OpenShiftRequest
		expected error
	}{
		{OpenShiftRequest{RegisterID: 101, OpeningFloat: -1}, ErrShiftOpeningFloatInvalid},
		{OpenShiftRequest{RegisterID: 999, OpeningFloat: 0}, ErrRegisterNotFound},
		{OpenShiftRequest{RegisterID: 103, OpeningFloat: 0}, ErrRegisterNotFound},
	}
	for _, testCase := range cases {
		if _, err := fixture.shiftService.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("request %+v: got %v, want %v", testCase.request, err, testCase.expected)
		}
	}
}

func TestOpenShiftRejectsSecondOpenShift(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	_, err := fixture.shiftService.Store(OpenShiftRequest{RegisterID: 102, OpeningFloat: 0})
	if !errors.Is(err, ErrShiftAlreadyOpen) {
		t.Fatalf("got %v", err)
	}
}

func TestStatusTheFirstTime(t *testing.T) {
	status := openShifts(t, fakeTotals{}).status(t)
	if status.Shift != nil || status.LastClosing != nil {
		t.Fatalf("got %+v", status)
	}
	if status.NextShiftID != 1 || status.SuggestedOpeningFloat != defaultOpeningFloat {
		t.Fatalf("got %+v", status)
	}
}

func TestStatusShowsOpenShiftTotalsAndRefunds(t *testing.T) {
	totals := fakeTotals{
		sales:   SalesTotals{Tickets: 2, Sales: 50000, Cash: 30000, Card: 20000},
		refunds: RefundTotals{Cash: 5000},
	}
	fixture := openShifts(t, totals)
	fixture.open(t, 0)
	status := fixture.status(t)
	if status.Shift.Totals != (ShiftTotalsResource{Tickets: 2, Sales: 50000, Cash: 30000, Card: 20000}) {
		t.Fatalf("got totals %+v", status.Shift.Totals)
	}
	if status.Shift.Refunds != (ShiftRefundsResource{Cash: 5000}) {
		t.Fatalf("got refunds %+v", status.Shift.Refunds)
	}
}

func balancedTotals() fakeTotals {
	return fakeTotals{
		sales:         SalesTotals{Tickets: 3, Sales: 400000, Cash: 300000, Card: 70000, Transfer: 30000},
		cashMovements: CashMovementTotals{In: 50000, Out: 45000},
		refunds:       RefundTotals{Cash: 5000, Card: 10000},
	}
}

func (fixture shiftsFixture) close(t *testing.T, request CloseShiftRequest) ClosingAuditResource {
	t.Helper()
	audit, err := fixture.shiftService.Update(request)
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	return audit
}

func TestCloseShiftWithExactCount(t *testing.T) {
	fixture := openShifts(t, balancedTotals())
	openedShift := fixture.open(t, 200000)
	audit := fixture.close(t, CloseShiftRequest{QuantityByDenomination: map[int64]int64{100000: 5}, NextFloat: 200000})
	if audit.CashExpected != 500000 || audit.CashCounted != 500000 || audit.CashDifference != 0 {
		t.Fatalf("got %+v", audit)
	}
	if audit.CardTotal != 60000 || audit.TransferTotal != 30000 || audit.CashIn != 50000 || audit.CashOut != 45000 {
		t.Fatalf("got %+v", audit)
	}
	if audit.CashToDeliver != 300000 || audit.ShiftID != openedShift.ID || audit.ClosedAt == "" {
		t.Fatalf("got %+v", audit)
	}
	var savedLines int
	if err := fixture.database.QueryRow(countCashCountLinesByShiftID, openedShift.ID).Scan(&savedLines); err != nil || savedLines != len(denominations) {
		t.Fatalf("saved %d cash count lines, %v", savedLines, err)
	}
}

func TestCloseShiftWithShortage(t *testing.T) {
	fixture := openShifts(t, balancedTotals())
	fixture.open(t, 200000)
	audit := fixture.close(t, CloseShiftRequest{QuantityByDenomination: map[int64]int64{100000: 4, 20000: 4}, CoinsCounted: 10000})
	if audit.CashCounted != 490000 || audit.CashDifference != -10000 {
		t.Fatalf("got %+v", audit)
	}
}

func TestCashToDeliverIsNeverNegative(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	audit := fixture.close(t, CloseShiftRequest{QuantityByDenomination: map[int64]int64{100000: 1}, NextFloat: 200000})
	if audit.CashToDeliver != 0 {
		t.Fatalf("got %d", audit.CashToDeliver)
	}
}

func TestCloseShiftWhenAlreadyClosed(t *testing.T) {
	_, err := openShifts(t, fakeTotals{}).shiftService.Update(CloseShiftRequest{})
	if !errors.Is(err, ErrShiftAlreadyClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestCloseShiftRejectsInvalidCountAndKeepsShiftOpen(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	invalidRequests := []CloseShiftRequest{
		{QuantityByDenomination: map[int64]int64{100000: -1}},
		{QuantityByDenomination: map[int64]int64{3000: 1}},
		{CoinsCounted: -1},
		{NextFloat: -1},
	}
	for _, request := range invalidRequests {
		if _, err := fixture.shiftService.Update(request); !errors.Is(err, ErrShiftCashCountInvalid) {
			t.Errorf("request %+v: got %v", request, err)
		}
	}
	if fixture.status(t).Shift == nil {
		t.Fatal("the shift was closed by an invalid request")
	}
}

func TestStatusAfterClosing(t *testing.T) {
	fixture := openShifts(t, balancedTotals())
	openedShift := fixture.open(t, 200000)
	fixture.close(t, CloseShiftRequest{QuantityByDenomination: map[int64]int64{100000: 5}, NextFloat: 150000})
	status := fixture.status(t)
	if status.Shift != nil || status.LastClosing == nil || status.SuggestedOpeningFloat != 150000 {
		t.Fatalf("got %+v", status)
	}
	if status.LastClosing.ShiftID != openedShift.ID || status.LastClosing.CashDifference != 0 || status.NextShiftID != openedShift.ID+1 {
		t.Fatalf("got %+v / next %d", status.LastClosing, status.NextShiftID)
	}
}

func TestOpenShiftWithoutSessionIsRejected(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.actingUsers.err = errSessionRequired
	if _, err := fixture.shiftService.Store(OpenShiftRequest{RegisterID: 101, OpeningFloat: 0}); !errors.Is(err, errSessionRequired) {
		t.Fatalf("got %v", err)
	}
	var shiftCount int
	if err := fixture.database.QueryRow(countShifts).Scan(&shiftCount); err != nil || shiftCount != 0 {
		t.Fatalf("opened %d shifts without a session (%v)", shiftCount, err)
	}
}

func TestCloseShiftWithoutSessionKeepsItOpen(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	fixture.actingUsers.err = errSessionRequired
	if _, err := fixture.shiftService.Update(CloseShiftRequest{}); !errors.Is(err, errSessionRequired) {
		t.Fatalf("got %v", err)
	}
	if fixture.status(t).Shift == nil {
		t.Fatal("the shift was closed without a session")
	}
}

func TestStatusShowsWhoOpenedTheShiftAfterAnotherUserSignsIn(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	fixture.actingUsers.userID = 102
	if cashier := fixture.status(t).Shift.Cashier; cashier.Name != "Juan Pérez Gómez" || cashier.Initials != "JP" {
		t.Fatalf("got %+v", cashier)
	}
}

func TestAnotherUserClosesTheShift(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	openedShift := fixture.open(t, 0)
	fixture.actingUsers.userID = 102
	fixture.close(t, CloseShiftRequest{})
	var openedByUserID, closedByUserID domain.UserID
	if err := fixture.database.QueryRow(selectShiftUsersByID, openedShift.ID).Scan(&openedByUserID, &closedByUserID); err != nil {
		t.Fatalf("read shift users: %v", err)
	}
	if openedByUserID != 101 || closedByUserID != 102 {
		t.Fatalf("opened by %d, closed by %d", openedByUserID, closedByUserID)
	}
}

func TestOpenShiftWithoutPermissionIsRejected(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.actingUsers.deniedPermission = domain.PermissionShiftOpen
	if _, err := fixture.shiftService.Store(OpenShiftRequest{RegisterID: 101, OpeningFloat: 0}); !errors.Is(err, errPermissionDenied) {
		t.Fatalf("got %v, want errPermissionDenied", err)
	}
	var shiftCount int
	if err := fixture.database.QueryRow(countShifts).Scan(&shiftCount); err != nil || shiftCount != 0 {
		t.Fatalf("saved %d shifts (%v)", shiftCount, err)
	}
}

func TestCloseShiftWithoutPermissionKeepsItOpen(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	fixture.actingUsers.deniedPermission = domain.PermissionShiftClose
	if _, err := fixture.shiftService.Update(CloseShiftRequest{}); !errors.Is(err, errPermissionDenied) {
		t.Fatalf("got %v, want errPermissionDenied", err)
	}
	if fixture.status(t).Shift == nil {
		t.Fatal("the shift was closed without permission")
	}
}

func TestOpenShiftRejectsOutOfRangeFloatAndLongNote(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	cases := []struct {
		request  OpenShiftRequest
		expected error
	}{
		{OpenShiftRequest{RegisterID: 101, OpeningFloat: 9223372036854775807}, ErrShiftOpeningFloatInvalid},
		{OpenShiftRequest{RegisterID: 101, OpeningFloat: domain.MaxMoneyAmount + 1}, ErrShiftOpeningFloatInvalid},
		{OpenShiftRequest{RegisterID: 101, OpeningNote: strings.Repeat("ñ", maxNoteLength+1)}, ErrShiftOpeningNoteTooLong},
	}
	for _, testCase := range cases {
		if _, err := fixture.shiftService.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("request %+v: got %v, want %v", testCase.request.OpeningFloat, err, testCase.expected)
		}
	}
	if status := fixture.status(t); status.Shift != nil {
		t.Fatalf("a shift was opened: %+v", status.Shift)
	}
}

func TestCloseShiftRejectsOutOfRangeCountAndKeepsShiftOpen(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	invalidRequests := []CloseShiftRequest{
		{QuantityByDenomination: map[int64]int64{100000: 10000}},
		{CoinsCounted: domain.MaxMoneyAmount + 1},
		{NextFloat: 9223372036854775807},
	}
	for _, request := range invalidRequests {
		if _, err := fixture.shiftService.Update(request); !errors.Is(err, ErrShiftCashCountInvalid) {
			t.Errorf("request %+v: got %v", request, err)
		}
	}
	if fixture.status(t).Shift == nil {
		t.Fatal("the shift was closed by an out-of-range count")
	}
}

func TestSimultaneousOpeningsOnDifferentRegistersOpenOnlyOne(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	var waitGroup sync.WaitGroup
	errs := make([]error, 2)
	for position, registerID := range []RegisterID{101, 102} {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			_, errs[position] = fixture.shiftService.Store(OpenShiftRequest{RegisterID: registerID})
		}()
	}
	waitGroup.Wait()
	rejectedOpenings := 0
	for _, err := range errs {
		if errors.Is(err, ErrShiftAlreadyOpen) {
			rejectedOpenings++
		}
	}
	var shiftCount int
	if err := fixture.database.QueryRow(countShifts).Scan(&shiftCount); err != nil || shiftCount != 1 || rejectedOpenings != 1 {
		t.Fatalf("shifts = %d, rejected = %d (%v, %v)", shiftCount, rejectedOpenings, errs, err)
	}
}

func TestInsertOpenShiftRejectsASecondOpenShift(t *testing.T) {
	fixture := openShifts(t, fakeTotals{})
	fixture.open(t, 0)
	shift := Shift{RegisterID: 102, OpenedBy: User{ID: 101}, OpenedAt: domain.CurrentTimestamp()}
	if err := fixture.store.InsertOpenShift(context.Background(), shift); !errors.Is(err, ErrShiftAlreadyOpen) {
		t.Fatalf("got %v, want ErrShiftAlreadyOpen", err)
	}
}

func TestLastClosingKeepsTheStoredAudit(t *testing.T) {
	totals := balancedTotals()
	fixture := openShifts(t, totals)
	fixture.open(t, 200000)
	audit := fixture.close(t, CloseShiftRequest{QuantityByDenomination: map[int64]int64{100000: 5}, NextFloat: 200000})
	changedTotals := totals
	changedTotals.refunds = RefundTotals{Cash: 99000, Card: 99000}
	changedTotals.sales.Cash = 1
	fixture.statusService.totals = TotalsFinders{Sales: changedTotals, CashMovements: changedTotals, Refunds: changedTotals}
	lastClosing := fixture.status(t).LastClosing
	if lastClosing == nil || *lastClosing != audit {
		t.Fatalf("last closing changed:\n got  %+v\n want %+v", lastClosing, audit)
	}
	if audit.CashExpected != 500000 || audit.CashSales != 300000 || audit.CashRefunds != 5000 || audit.CardTotal != 60000 {
		t.Fatalf("got %+v", audit)
	}
}
