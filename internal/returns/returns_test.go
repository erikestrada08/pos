package returns

import (
	"context"
	"database/sql"
	"errors"
	"testing"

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
		VALUES (984, 'FAC-00984', 101, '2026-01-01T11:20:00.000Z', 'cash', 72000, 72000);
	INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity) VALUES
		(9841, 984, 101, 'Salsa prueba', 12000, 3),
		(9842, 984, 102, 'Envase prueba', 18000, 2);`

const openShiftWithSaleFixture = `
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal)
		VALUES (102, 101, 101, 'open', '2026-01-02T08:00:00.000Z', 0, 0);
	INSERT INTO sale (id, invoice_number, shift_id, created_at, payment_method, total, card_amount)
		VALUES (985, 'FAC-00985', 102, '2026-01-02T09:00:00.000Z', 'card', 12000, 12000);
	INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity)
		VALUES (9851, 985, 101, 'Salsa prueba', 12000, 1);`

var errSessionRequired = domain.DomainError{Code: "AUTH_SESSION_REQUIRED", Message: "La sesión expiró, inicia sesión"}

type fakeActingUsers struct {
	userID domain.UserID
	err    error
}

func (actingUsers *fakeActingUsers) FindActingUserID(ctx context.Context) (domain.UserID, error) {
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
	returnService := NewSaleReturnService(store, saleReader, shifts.NewOpenShiftReader(shifts.NewStore(testDatabase)), actingUsers)
	returnService.SetContext(context.Background())
	return returnsFixture{database: testDatabase, store: store, invoiceService: invoiceService, returnService: returnService, actingUsers: actingUsers}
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
	databasetest.Exec(t, fixture.database, `INSERT INTO sale_return (id, shift_id, reason, item_condition, refund_method, total) VALUES (1, 102, 'Otro', 'waste', 'cash', 1)`)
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
	totals, err := NewShiftTotalsReader(fixture.store).FindRefundTotalsByShiftID(context.Background(), 102)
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
