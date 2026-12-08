package cashmovements

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"pos/internal/database"
	"pos/internal/database/databasetest"
	"pos/internal/domain"
	"pos/internal/shifts"
)

const cashMovementFixtures = `
	INSERT INTO register (id, name) VALUES (101, 'Caja prueba');
	INSERT INTO role (id, name) VALUES (101, 'Rol prueba');
	INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES (101, 101, '101', 'Usuario prueba', 'hash'), (102, 101, '102', 'Beto prueba', 'hash');
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal, closed_at,
		coins_counted, cash_counted, cash_expected, cash_difference, next_float)
		VALUES (101, 101, 101, 'closed', '2026-01-01T08:00:00.000Z', 0, 0, '2026-01-01T18:00:00.000Z', 0, 0, 0, 0, 0);
	INSERT INTO cash_movement_category (id, type, name, deleted_at) VALUES
		(101, 'in', 'Ingreso prueba', NULL),
		(102, 'out', 'Pago prueba', NULL),
		(103, 'out', 'Eliminada prueba', '2026-01-01T00:00:00.000Z');
	INSERT INTO cash_movement (shift_id, category_id, amount) VALUES (101, 102, 9000);`

const openShiftFixture = `
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal)
	VALUES (102, 101, 101, 'open', '2026-01-02T08:00:00.000Z', 250000, 0);`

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

const (
	selectCashMovementUserIDByID = `SELECT user_id FROM cash_movement WHERE id = ?`
	countCashMovements           = `SELECT COUNT(*) FROM cash_movement`
)

type zeroSalesAndRefunds struct{}

func (totals zeroSalesAndRefunds) FindSalesTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID shifts.ShiftID) (shifts.SalesTotals, error) {
	return shifts.SalesTotals{}, nil
}

func (totals zeroSalesAndRefunds) FindRefundTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID shifts.ShiftID) (shifts.RefundTotals, error) {
	return shifts.RefundTotals{}, nil
}

type cashMovementsFixture struct {
	database    *sql.DB
	store       *Store
	service     *CashMovementService
	actingUsers *fakeActingUsers
	totals      shifts.TotalsFinders
}

func openCashMovements(t *testing.T, isShiftOpen bool) cashMovementsFixture {
	t.Helper()
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, cashMovementFixtures)
	if isShiftOpen {
		databasetest.Exec(t, testDatabase, openShiftFixture)
	}
	store := NewStore(testDatabase)
	actingUsers := &fakeActingUsers{userID: 102}
	shiftStore := shifts.NewStore(testDatabase)
	totals := shifts.TotalsFinders{Sales: zeroSalesAndRefunds{}, CashMovements: NewShiftTotalsReader(store), Refunds: zeroSalesAndRefunds{}}
	service := NewCashMovementService(store, shifts.NewOpenShiftReader(shiftStore), shifts.NewExpectedCashReader(shiftStore, totals), actingUsers)
	service.SetContext(context.Background())
	return cashMovementsFixture{database: testDatabase, store: store, service: service, actingUsers: actingUsers, totals: totals}
}

func TestSchemaRejectsZeroAmount(t *testing.T) {
	fixture := openCashMovements(t, true)
	databasetest.ExecExpectingFailure(t, fixture.database, `INSERT INTO cash_movement (shift_id, category_id, amount) VALUES (102, 101, 0)`)
}

func TestCategoryIndexListsActiveCategories(t *testing.T) {
	service := NewCashMovementCategoryService(openCashMovements(t, false).store)
	service.SetContext(context.Background())
	categories, err := service.Index()
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	categoryByID := map[CategoryID]CategoryResource{}
	for _, category := range categories {
		categoryByID[category.ID] = category
	}
	if _, isListed := categoryByID[103]; isListed || categoryByID[102].Type != movementTypeOut || categoryByID[101].Type != movementTypeIn {
		t.Fatalf("got %+v", categories)
	}
}

func TestIndexIsEmptyWhenRegisterIsClosed(t *testing.T) {
	cashMovements, err := openCashMovements(t, false).service.Index()
	if err != nil || cashMovements == nil || len(cashMovements) != 0 {
		t.Fatalf("got %+v, %v", cashMovements, err)
	}
}

func TestIndexOnlyListsTheOpenShift(t *testing.T) {
	fixture := openCashMovements(t, true)
	cashMovements, err := fixture.service.Index()
	if err != nil || len(cashMovements) != 0 {
		t.Fatalf("got %+v, %v", cashMovements, err)
	}
}

func TestStoreOutflowTrimsNoteAndTakesTypeFromCategory(t *testing.T) {
	fixture := openCashMovements(t, true)
	stored, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 102, Amount: 45000, Note: " Fact #1042 "})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	if stored.Type != movementTypeOut || stored.CategoryName != "Pago prueba" || stored.Amount != 45000 || stored.Note != "Fact #1042" || stored.ID == 0 {
		t.Fatalf("got %+v", stored)
	}
	listed, err := fixture.service.Index()
	if err != nil || len(listed) != 1 || listed[0] != stored {
		t.Fatalf("got %+v, %v", listed, err)
	}
}

func TestStoreRejectsInvalidRequests(t *testing.T) {
	fixture := openCashMovements(t, true)
	cases := []struct {
		request  StoreCashMovementRequest
		expected error
	}{
		{StoreCashMovementRequest{CategoryID: 101, Amount: 0}, ErrCashMovementAmountInvalid},
		{StoreCashMovementRequest{CategoryID: 101, Amount: -5}, ErrCashMovementAmountInvalid},
		{StoreCashMovementRequest{CategoryID: 999, Amount: 1000}, ErrCashMovementCategoryNotFound},
		{StoreCashMovementRequest{CategoryID: 103, Amount: 1000}, ErrCashMovementCategoryNotFound},
	}
	for _, testCase := range cases {
		if _, err := fixture.service.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("request %+v: got %v, want %v", testCase.request, err, testCase.expected)
		}
	}
}

func TestStoreRejectsWhenRegisterIsClosed(t *testing.T) {
	_, err := openCashMovements(t, false).service.Store(StoreCashMovementRequest{CategoryID: 101, Amount: 1000})
	if !errors.Is(err, shifts.ErrRegisterClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestShiftTotalsSplitInflowsAndOutflows(t *testing.T) {
	fixture := openCashMovements(t, true)
	for _, request := range []StoreCashMovementRequest{{CategoryID: 101, Amount: 50000}, {CategoryID: 102, Amount: 45000}, {CategoryID: 102, Amount: 5000}} {
		if _, err := fixture.service.Store(request); err != nil {
			t.Fatalf("store: %v", err)
		}
	}
	totals, err := NewShiftTotalsReader(fixture.store).FindCashMovementTotalsByShiftID(context.Background(), fixture.database, 102)
	if err != nil || totals != (shifts.CashMovementTotals{In: 50000, Out: 50000}) {
		t.Fatalf("got %+v, %v", totals, err)
	}
}

func TestCashMovementIsRecordedUnderTheActingUser(t *testing.T) {
	fixture := openCashMovements(t, true)
	stored, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 101, Amount: 1000})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	var savedUserID domain.UserID
	if err := fixture.database.QueryRow(selectCashMovementUserIDByID, stored.ID).Scan(&savedUserID); err != nil || savedUserID != 102 {
		t.Fatalf("user_id = %d (%v), want 102", savedUserID, err)
	}
}

func TestCashMovementWithoutSessionIsRejectedAndSavesNothing(t *testing.T) {
	fixture := openCashMovements(t, true)
	fixture.actingUsers.err = errSessionRequired
	if _, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 101, Amount: 1000}); !errors.Is(err, errSessionRequired) {
		t.Fatalf("got %v", err)
	}
	var cashMovementCount int
	if err := fixture.database.QueryRow(countCashMovements).Scan(&cashMovementCount); err != nil || cashMovementCount != 1 {
		t.Fatalf("cash movements = %d (%v), want only the fixture", cashMovementCount, err)
	}
}

func TestCashMovementWithoutPermissionIsRejectedAndSavesNothing(t *testing.T) {
	fixture := openCashMovements(t, true)
	fixture.actingUsers.deniedPermission = domain.PermissionCashMovementManage
	if _, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 101, Amount: 1000}); !errors.Is(err, errPermissionDenied) {
		t.Fatalf("got %v, want errPermissionDenied", err)
	}
	var cashMovementCount int
	if err := fixture.database.QueryRow(countCashMovements).Scan(&cashMovementCount); err != nil || cashMovementCount != 1 {
		t.Fatalf("cash movements = %d (%v), want only the fixture", cashMovementCount, err)
	}
}

func (fixture cashMovementsFixture) expectCashMovementCount(t *testing.T, expected int) {
	t.Helper()
	var cashMovementCount int
	if err := fixture.database.QueryRow(countCashMovements).Scan(&cashMovementCount); err != nil || cashMovementCount != expected {
		t.Fatalf("cash movements = %d (%v), want %d", cashMovementCount, err, expected)
	}
}

func TestStoreRejectsOutOfRangeAmountAndLongNote(t *testing.T) {
	fixture := openCashMovements(t, true)
	cases := []struct {
		request  StoreCashMovementRequest
		expected error
	}{
		{StoreCashMovementRequest{CategoryID: 101, Amount: 9223372036854775807}, domain.ErrAmountOutOfRange},
		{StoreCashMovementRequest{CategoryID: 101, Amount: domain.MaxMoneyAmount + 1}, domain.ErrAmountOutOfRange},
		{StoreCashMovementRequest{CategoryID: 101, Amount: 1000, Note: strings.Repeat("ñ", maxNoteLength+1)}, ErrCashMovementNoteTooLong},
	}
	for _, testCase := range cases {
		if _, err := fixture.service.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("amount %d: got %v, want %v", testCase.request.Amount, err, testCase.expected)
		}
	}
	fixture.expectCashMovementCount(t, 1)
	statusService := shifts.NewRegisterStatusService(shifts.NewStore(fixture.database), fixture.totals)
	statusService.SetContext(context.Background())
	if status, err := statusService.Show(); err != nil || status.Shift == nil {
		t.Fatalf("status after rejected amount: %+v, %v", status, err)
	}
}

func TestOutflowCannotExceedTheCashInTheRegister(t *testing.T) {
	fixture := openCashMovements(t, true)
	if _, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 102, Amount: 300000}); !errors.Is(err, ErrCashMovementExceedsCash) {
		t.Fatalf("300000 over 250000: got %v, want ErrCashMovementExceedsCash", err)
	}
	fixture.expectCashMovementCount(t, 1)
	if _, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 102, Amount: 250000}); err != nil {
		t.Fatalf("250000 over 250000: %v", err)
	}
	if _, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 102, Amount: 1}); !errors.Is(err, ErrCashMovementExceedsCash) {
		t.Fatalf("1 over an empty register: got %v", err)
	}
}

func TestInflowIsAcceptedWithAnEmptyRegister(t *testing.T) {
	fixture := openCashMovements(t, true)
	databasetest.Exec(t, fixture.database, `UPDATE shift SET opening_float = 0 WHERE id = 102`)
	if _, err := fixture.service.Store(StoreCashMovementRequest{CategoryID: 101, Amount: 50000}); err != nil {
		t.Fatalf("inflow over an empty register: %v", err)
	}
}

func TestInsertRejectsAShiftClosedAfterValidation(t *testing.T) {
	fixture := openCashMovements(t, true)
	transaction, err := fixture.store.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer transaction.Rollback()
	cashMovement := CashMovement{ShiftID: 101, UserID: 102, CreatedAt: domain.CurrentTimestamp(), Category: Category{ID: 101}, Amount: 1000}
	if _, err := fixture.store.Insert(context.Background(), transaction, cashMovement); !errors.Is(err, shifts.ErrRegisterClosed) {
		t.Fatalf("insert into closed shift: got %v, want ErrRegisterClosed", err)
	}
}
