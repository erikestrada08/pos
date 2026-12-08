package returns

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/internal/cashmovements"
	"pos/internal/catalog"
	"pos/internal/database/databasetest"
	"pos/internal/domain"
	"pos/internal/sales"
	"pos/internal/shifts"
)

const returnFixtures = `
	INSERT INTO category (id, name) VALUES (101, 'Categoría prueba');
	INSERT INTO product (id, category_id, barcode, name, short_name, price, icon, tone) VALUES
		(101, 101, 'T101', 'Salsa prueba', 'Salsa', 12000, 'bottle', 'amber'),
		(102, 101, 'T102', 'Envase prueba', 'Envase', 18000, 'box', 'sky');
	INSERT INTO register (id, name) VALUES (101, 'Caja prueba');
	INSERT INTO role (id, name) VALUES (101, 'Rol prueba');
	INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES (101, 101, '101', 'Usuario prueba', 'hash'), (102, 101, '102', 'Beto prueba', 'hash');
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal, closed_at)
		VALUES (101, 101, 101, 'closed', '2026-01-01T08:00:00.000Z', 0, 0, '2026-01-01T18:00:00.000Z');
	INSERT INTO sale (id, invoice_number, shift_id, created_at, payment_method, total, cash_amount)
		VALUES (984, 'FAC-00984', 101, strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-10 days'), 'cash', 72000, 72000);
	INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity) VALUES
		(9841, 984, 101, 'Salsa prueba', 12000, 3),
		(9842, 984, 102, 'Envase prueba', 18000, 2);`

const openShiftWithSaleFixture = `
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal)
		VALUES (102, 101, 101, 'open', '2026-01-02T08:00:00.000Z', 200000, 0);
	INSERT INTO sale (id, invoice_number, shift_id, created_at, payment_method, total, card_amount)
		VALUES (985, 'FAC-00985', 102, strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-1 hours'), 'card', 12000, 12000);
	INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity)
		VALUES (9851, 985, 101, 'Salsa prueba', 12000, 1);`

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
	selectSaleReturnUserIDByID = `SELECT user_id FROM sale_return WHERE id = ?`
	countSaleReturns           = `SELECT COUNT(*) FROM sale_return`
)

type returnsFixture struct {
	database       *sql.DB
	store          *Store
	invoiceService *InvoiceService
	returnService  *SaleReturnService
	actingUsers    *fakeActingUsers
	expectedCash   *shifts.ExpectedCashReader
}

func openReturns(t *testing.T, isShiftOpen bool) returnsFixture {
	t.Helper()
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, returnFixtures)
	if isShiftOpen {
		databasetest.Exec(t, testDatabase, openShiftWithSaleFixture)
	}
	store := NewStore(testDatabase)
	saleReader := sales.NewSaleReader(sales.NewStore(testDatabase), catalog.NewProductReader(catalog.NewStore(testDatabase)))
	invoiceService := NewInvoiceService(store, saleReader)
	invoiceService.SetContext(context.Background())
	actingUsers := &fakeActingUsers{userID: 102}
	shiftStore := shifts.NewStore(testDatabase)
	totals := shifts.TotalsFinders{
		Sales:         sales.NewShiftTotalsReader(sales.NewStore(testDatabase)),
		CashMovements: cashmovements.NewShiftTotalsReader(cashmovements.NewStore(testDatabase)),
		Refunds:       NewShiftTotalsReader(store),
	}
	expectedCash := shifts.NewExpectedCashReader(shiftStore, totals)
	returnService := NewSaleReturnService(store, saleReader, shifts.NewOpenShiftReader(shiftStore), expectedCash, actingUsers)
	returnService.SetContext(context.Background())
	return returnsFixture{
		database: testDatabase, store: store, invoiceService: invoiceService, returnService: returnService,
		actingUsers: actingUsers, expectedCash: expectedCash,
	}
}

func returnOf(saleItemID sales.SaleItemID, quantity int64) StoreSaleReturnRequest {
	return StoreSaleReturnRequest{
		Items:         []SaleReturnItemRequest{{SaleItemID: saleItemID, Quantity: quantity}},
		Reason:        "Producto defectuoso",
		ItemCondition: itemConditionRestock,
		RefundMethod:  refundMethodCash,
	}
}

func (fixture returnsFixture) storeReturn(t *testing.T, request StoreSaleReturnRequest) SaleReturnResource {
	t.Helper()
	stored, err := fixture.returnService.Store(request)
	if err != nil {
		t.Fatalf("store return: %v", err)
	}
	return stored
}

func TestSchemaRejectsSameSaleItemTwiceInOneReturn(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `INSERT INTO sale_return (id, shift_id, sale_id, reason, item_condition, refund_method, total) VALUES (1, 102, 984, 'Otro', 'waste', 'cash', 1)`)
	insertItem := `INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price) VALUES (1, 9841, 1, 12000)`
	databasetest.Exec(t, fixture.database, insertItem)
	databasetest.ExecExpectingFailure(t, fixture.database, insertItem)
}

func TestReturnReasonIndex(t *testing.T) {
	reasons := NewReturnReasonService().Index()
	if len(reasons) != 5 || reasons[0] != "Producto defectuoso" || reasons[4] != "Otro" {
		t.Fatalf("got %v", reasons)
	}
}

func TestRecentInvoicesRespectLimitAndOrder(t *testing.T) {
	invoices, err := openReturns(t, true).invoiceService.Index(1)
	if err != nil || len(invoices) != 1 || invoices[0].InvoiceNumber != "FAC-00985" || invoices[0].CreatedAt == "" {
		t.Fatalf("got %+v, %v", invoices, err)
	}
}

func TestFindInvoiceAcceptsEquivalentFormats(t *testing.T) {
	fixture := openReturns(t, true)
	for _, searchText := range []string{"FAC-00984", "fac-984", " 984 "} {
		invoice, err := fixture.invoiceService.Show(searchText)
		if err != nil || invoice == nil || invoice.InvoiceNumber != "FAC-00984" {
			t.Fatalf("search %q: got %+v, %v", searchText, invoice, err)
		}
		if len(invoice.Items) != 2 || invoice.Items[0].Icon != "bottle" || invoice.Total != 72000 {
			t.Fatalf("search %q: got %+v", searchText, invoice)
		}
	}
}

func TestFindMissingInvoiceReturnsNull(t *testing.T) {
	invoice, err := openReturns(t, true).invoiceService.Show("FAC-07777")
	if err != nil || invoice != nil {
		t.Fatalf("got %+v, %v", invoice, err)
	}
}

func TestFindInvoiceShowsReturnedQuantity(t *testing.T) {
	fixture := openReturns(t, true)
	fixture.storeReturn(t, returnOf(9841, 1))
	invoice, err := fixture.invoiceService.Show("984")
	if err != nil || invoice.Items[0].Quantity != 3 || invoice.Items[0].ReturnedQuantity != 1 || invoice.Items[1].ReturnedQuantity != 0 {
		t.Fatalf("got %+v, %v", invoice, err)
	}
}

func TestPartialReturnOfAPreviousShiftSaleCountsInCurrentShift(t *testing.T) {
	fixture := openReturns(t, true)
	stored := fixture.storeReturn(t, returnOf(9841, 1))
	if stored.Total != 12000 || stored.InvoiceNumber != "FAC-00984" || stored.RefundMethod != refundMethodCash || stored.ItemCondition != itemConditionRestock {
		t.Fatalf("got %+v", stored)
	}
	totals, err := NewShiftTotalsReader(fixture.store).FindRefundTotalsByShiftID(context.Background(), fixture.database, 102)
	if err != nil || totals != (shifts.RefundTotals{Cash: 12000}) {
		t.Fatalf("got %+v, %v", totals, err)
	}
	listed, err := fixture.returnService.Index()
	if err != nil || len(listed) != 1 || listed[0] != stored {
		t.Fatalf("got %+v, %v", listed, err)
	}
}

func TestReturnRejectsQuantityAboveAvailable(t *testing.T) {
	fixture := openReturns(t, true)
	fixture.storeReturn(t, returnOf(9841, 2))
	if _, err := fixture.returnService.Store(returnOf(9841, 2)); !errors.Is(err, ErrSaleReturnQuantityInvalid) {
		t.Fatalf("got %v", err)
	}
}

func TestReturnRejectsInvalidRequests(t *testing.T) {
	fixture := openReturns(t, true)
	mixedInvoices := returnOf(9841, 1)
	mixedInvoices.Items = append(mixedInvoices.Items, SaleReturnItemRequest{SaleItemID: 9851, Quantity: 1})
	unknownReason := returnOf(9841, 1)
	unknownReason.Reason = "Capricho"
	unknownCondition := returnOf(9841, 1)
	unknownCondition.ItemCondition = "broken"
	unknownRefund := returnOf(9841, 1)
	unknownRefund.RefundMethod = "mixed"
	cases := []struct {
		name     string
		request  StoreSaleReturnRequest
		expected error
	}{
		{"empty", StoreSaleReturnRequest{Reason: "Otro", ItemCondition: itemConditionWaste, RefundMethod: refundMethodCash}, ErrSaleReturnEmpty},
		{"unknown sale item", returnOf(99999, 1), ErrSaleReturnQuantityInvalid},
		{"zero quantity", returnOf(9841, 0), ErrSaleReturnQuantityInvalid},
		{"mixed invoices", mixedInvoices, ErrSaleReturnMixedInvoices},
		{"unknown reason", unknownReason, ErrSaleReturnReasonInvalid},
		{"unknown condition", unknownCondition, ErrSaleReturnItemConditionInvalid},
		{"unknown refund method", unknownRefund, ErrSaleReturnRefundMethodInvalid},
	}
	for _, testCase := range cases {
		if _, err := fixture.returnService.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("%s: got %v, want %v", testCase.name, err, testCase.expected)
		}
	}
}

func TestReturnRejectsWhenRegisterIsClosed(t *testing.T) {
	if _, err := openReturns(t, false).returnService.Store(returnOf(9841, 1)); !errors.Is(err, shifts.ErrRegisterClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestIndexIsEmptyForNewOrClosedShift(t *testing.T) {
	for _, isShiftOpen := range []bool{true, false} {
		listed, err := openReturns(t, isShiftOpen).returnService.Index()
		if err != nil || listed == nil || len(listed) != 0 {
			t.Fatalf("open=%v: got %+v, %v", isShiftOpen, listed, err)
		}
	}
}

func TestSaleReturnIsRecordedUnderTheActingUser(t *testing.T) {
	fixture := openReturns(t, true)
	stored := fixture.storeReturn(t, returnOf(9841, 1))
	var savedUserID domain.UserID
	if err := fixture.database.QueryRow(selectSaleReturnUserIDByID, stored.ID).Scan(&savedUserID); err != nil || savedUserID != 102 {
		t.Fatalf("user_id = %d (%v), want 102", savedUserID, err)
	}
}

func TestSaleReturnWithoutSessionIsRejectedAndSavesNothing(t *testing.T) {
	fixture := openReturns(t, true)
	fixture.actingUsers.err = errSessionRequired
	if _, err := fixture.returnService.Store(returnOf(9841, 1)); !errors.Is(err, errSessionRequired) {
		t.Fatalf("got %v", err)
	}
	var saleReturnCount int
	if err := fixture.database.QueryRow(countSaleReturns).Scan(&saleReturnCount); err != nil || saleReturnCount != 0 {
		t.Fatalf("saved %d sale returns (%v)", saleReturnCount, err)
	}
}

func TestSaleReturnWithoutPermissionIsRejectedAndSavesNothing(t *testing.T) {
	fixture := openReturns(t, true)
	fixture.actingUsers.deniedPermission = domain.PermissionSaleReturnManage
	if _, err := fixture.returnService.Store(returnOf(9841, 1)); !errors.Is(err, errPermissionDenied) {
		t.Fatalf("got %v, want errPermissionDenied", err)
	}
	var saleReturnCount int
	if err := fixture.database.QueryRow(countSaleReturns).Scan(&saleReturnCount); err != nil || saleReturnCount != 0 {
		t.Fatalf("saved %d sale returns (%v)", saleReturnCount, err)
	}
}

func (fixture returnsFixture) expectSaleReturnCount(t *testing.T, expected int) {
	t.Helper()
	var saleReturnCount int
	if err := fixture.database.QueryRow(countSaleReturns).Scan(&saleReturnCount); err != nil || saleReturnCount != expected {
		t.Fatalf("sale returns = %d (%v), want %d", saleReturnCount, err, expected)
	}
}

func (fixture returnsFixture) expectedCashNow(t *testing.T) int64 {
	t.Helper()
	_, expectedCash, err := fixture.expectedCash.FindOpenShiftWithExpectedCash(context.Background(), fixture.database)
	if err != nil {
		t.Fatalf("expected cash: %v", err)
	}
	return expectedCash
}

func TestRecentInvoicesAreCappedAtFifty(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `
		WITH RECURSIVE sequence(number) AS (SELECT 1 UNION ALL SELECT number + 1 FROM sequence WHERE number < 80)
		INSERT INTO sale (id, invoice_number, shift_id, payment_method, total, cash_amount)
		SELECT 2000 + number, 'FAC-0' || (2000 + number), 102, 'cash', 0, 0 FROM sequence`)
	invoices, err := fixture.invoiceService.Index(100000000)
	if err != nil || len(invoices) != maxRecentInvoices {
		t.Fatalf("got %d invoices, %v", len(invoices), err)
	}
}

func TestReturnWindowAcceptsTwentyNineDaysAndRejectsThirtyOne(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `UPDATE sale SET created_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-29 days') WHERE id = 984`)
	fixture.storeReturn(t, returnOf(9841, 1))
	databasetest.Exec(t, fixture.database, `UPDATE sale SET created_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-31 days') WHERE id = 984`)
	_, err := fixture.returnService.Store(returnOf(9841, 1))
	if !errors.Is(err, ErrSaleReturnWindowExpired) || !strings.Contains(err.Error(), "La factura superó el plazo de devolución de 30 días") {
		t.Fatalf("31 days: got %v, want ErrSaleReturnWindowExpired", err)
	}
	fixture.expectSaleReturnCount(t, 1)
}

func TestReturnRejectsATotalOfZero(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `
		INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity) VALUES (9843, 984, 101, 'Salsa regalo', 0, 1)`)
	if _, err := fixture.returnService.Store(returnOf(9843, 1)); !errors.Is(err, ErrSaleReturnTotalInvalid) {
		t.Fatalf("got %v, want ErrSaleReturnTotalInvalid", err)
	}
	fixture.expectSaleReturnCount(t, 0)
}

func TestCardSaleRefundedInCashLowersTheExpectedCash(t *testing.T) {
	fixture := openReturns(t, true)
	if expectedCash := fixture.expectedCashNow(t); expectedCash != 200000 {
		t.Fatalf("expected cash before = %d, want 200000", expectedCash)
	}
	fixture.storeReturn(t, returnOf(9851, 1))
	if expectedCash := fixture.expectedCashNow(t); expectedCash != 188000 {
		t.Fatalf("expected cash after = %d, want 188000", expectedCash)
	}
}

func TestCashRefundCannotExceedTheCashInTheRegister(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `UPDATE shift SET opening_float = 5000 WHERE id = 102`)
	_, err := fixture.returnService.Store(returnOf(9841, 1))
	if !errors.Is(err, ErrSaleReturnExceedsCash) || !strings.Contains(err.Error(), "El reembolso supera el efectivo en caja") {
		t.Fatalf("got %v, want ErrSaleReturnExceedsCash", err)
	}
	fixture.expectSaleReturnCount(t, 0)
	cardRefund := returnOf(9841, 1)
	cardRefund.RefundMethod = refundMethodCard
	fixture.storeReturn(t, cardRefund)
}

func TestSimultaneousReturnsOfTheSameUnitAcceptOnlyOne(t *testing.T) {
	fixture := openReturns(t, true)
	var waitGroup sync.WaitGroup
	errs := make([]error, 2)
	for attempt := range errs {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			_, errs[attempt] = fixture.returnService.Store(returnOf(9851, 1))
		}()
	}
	waitGroup.Wait()
	acceptedReturns := 0
	for _, err := range errs {
		if err == nil {
			acceptedReturns++
			continue
		}
		if !errors.Is(err, ErrSaleReturnQuantityInvalid) {
			t.Fatalf("rejected with %v, want ErrSaleReturnQuantityInvalid", err)
		}
	}
	if acceptedReturns != 1 {
		t.Fatalf("accepted %d returns, want 1", acceptedReturns)
	}
	invoice, err := fixture.invoiceService.Show("985")
	if err != nil || invoice.Items[0].ReturnedQuantity != 1 {
		t.Fatalf("got %+v, %v", invoice, err)
	}
}

func TestStoreRejectsAQuantityReturnedAfterValidation(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `
		INSERT INTO sale_return (id, shift_id, sale_id, reason, item_condition, refund_method, total) VALUES (1, 102, 985, 'Otro', 'waste', 'card', 12000);
		INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price) VALUES (1, 9851, 1, 12000);`)
	transaction, err := fixture.store.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer transaction.Rollback()
	saleReturn := SaleReturn{
		ShiftID: 102, SaleID: 985, UserID: 102, CreatedAt: domain.CurrentTimestamp(), Reason: "Otro",
		ItemCondition: itemConditionWaste, RefundMethod: refundMethodCard, Total: 12000,
		Items: []SaleReturnItem{{SaleItemID: 9851, Quantity: 1, UnitPrice: 12000}},
	}
	if _, err := fixture.store.Insert(context.Background(), transaction, saleReturn); !errors.Is(err, ErrSaleReturnQuantityInvalid) {
		t.Fatalf("got %v, want ErrSaleReturnQuantityInvalid", err)
	}
}

func TestExchangeDoesNotChangeRefundsOrExpectedCash(t *testing.T) {
	fixture := openReturns(t, true)
	exchange := returnOf(9841, 1)
	exchange.RefundMethod = refundMethodExchange
	stored := fixture.storeReturn(t, exchange)
	if stored.RefundMethod != refundMethodExchange || stored.Total != 12000 {
		t.Fatalf("got %+v", stored)
	}
	totals, err := NewShiftTotalsReader(fixture.store).FindRefundTotalsByShiftID(context.Background(), fixture.database, 102)
	if err != nil || totals != (shifts.RefundTotals{}) {
		t.Fatalf("refund totals = %+v, %v", totals, err)
	}
	if expectedCash := fixture.expectedCashNow(t); expectedCash != 200000 {
		t.Fatalf("expected cash = %d, want 200000", expectedCash)
	}
	invoice, err := fixture.invoiceService.Show("984")
	if err != nil || invoice.Items[0].ReturnedQuantity != 1 {
		t.Fatalf("got %+v, %v", invoice, err)
	}
	listed, err := fixture.returnService.Index()
	if err != nil || len(listed) != 1 || listed[0].RefundMethod != refundMethodExchange || listed[0].InvoiceNumber != "FAC-00984" {
		t.Fatalf("got %+v, %v", listed, err)
	}
}

func TestReturnPolicyShowsTheWindowDays(t *testing.T) {
	if policy := NewReturnPolicyService().Show(); policy.WindowDays != 30 {
		t.Fatalf("got %+v", policy)
	}
}

func TestInvoiceShowsTheReturnDeadline(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `UPDATE sale SET created_at = '2026-12-01T15:00:00.000Z' WHERE id = 984`)
	invoice, err := fixture.invoiceService.Show("984")
	if err != nil || invoice.ReturnDeadline != "2026-12-31T15:00:00.000Z" {
		t.Fatalf("got %+v, %v", invoice, err)
	}
	isStillOpen := !time.Now().After(time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC))
	if invoice.IsReturnable != isStillOpen {
		t.Fatalf("isReturnable = %v, want %v", invoice.IsReturnable, isStillOpen)
	}
}

func TestInvoiceOlderThanThirtyOneDaysIsNotReturnable(t *testing.T) {
	fixture := openReturns(t, true)
	databasetest.Exec(t, fixture.database, `UPDATE sale SET created_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-31 days') WHERE id = 984`)
	invoice, err := fixture.invoiceService.Show("984")
	if err != nil || invoice.IsReturnable {
		t.Fatalf("got %+v, %v", invoice, err)
	}
}
