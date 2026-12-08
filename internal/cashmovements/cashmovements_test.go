package cashmovements

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"pos/internal/database/databasetest"
	"pos/internal/domain"
	"pos/internal/shifts"
)

const cashMovementFixtures = `
	INSERT INTO register (id, name) VALUES (101, 'Caja prueba');
	INSERT INTO role (id, name) VALUES (101, 'Rol prueba');
	INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES (101, 101, '101', 'Usuario prueba', 'hash'), (102, 101, '102', 'Beto prueba', 'hash');
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal, closed_at)
		VALUES (101, 101, 101, 'closed', '2026-01-01T08:00:00.000Z', 0, 0, '2026-01-01T18:00:00.000Z');
	INSERT INTO cash_movement_category (id, type, name, deleted_at) VALUES
		(101, 'in', 'Ingreso prueba', NULL),
		(102, 'out', 'Pago prueba', NULL),
		(103, 'out', 'Eliminada prueba', '2026-01-01T00:00:00.000Z');
	INSERT INTO cash_movement (shift_id, category_id, amount) VALUES (101, 102, 9000);`

const openShiftFixture = `
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal)
	VALUES (102, 101, 101, 'open', '2026-01-02T08:00:00.000Z', 0, 0);`

var errSessionRequired = domain.DomainError{Code: "AUTH_SESSION_REQUIRED", Message: "La sesión expiró, inicia sesión"}

type fakeActingUsers struct {
	userID domain.UserID
	err    error
}

func (actingUsers *fakeActingUsers) FindActingUserID(ctx context.Context) (domain.UserID, error) {
	return actingUsers.userID, actingUsers.err
}

const (
	selectCashMovementUserIDByID = `SELECT user_id FROM cash_movement WHERE id = ?`
	countCashMovements           = `SELECT COUNT(*) FROM cash_movement`
)

type cashMovementsFixture struct {
	database    *sql.DB
	store       *Store
	service     *CashMovementService
	actingUsers *fakeActingUsers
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
	service := NewCashMovementService(store, shifts.NewOpenShiftReader(shifts.NewStore(testDatabase)), actingUsers)
	service.SetContext(context.Background())
	return cashMovementsFixture{database: testDatabase, store: store, service: service, actingUsers: actingUsers}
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
	totals, err := NewShiftTotalsReader(fixture.store).FindCashMovementTotalsByShiftID(context.Background(), 102)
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
