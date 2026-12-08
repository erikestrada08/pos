package sales

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"pos/internal/catalog"
	"pos/internal/database/databasetest"
	"pos/internal/domain"
	"pos/internal/shifts"
)

const salesFixtures = `
	INSERT INTO category (id, name) VALUES (101, 'Categoría prueba');
	INSERT INTO product (id, category_id, barcode, name, short_name, price, icon, tone) VALUES
		(101, 101, 'T101', 'Salsa prueba', 'Salsa', 12000, 'bottle', 'amber'),
		(102, 101, 'T102', 'Envase prueba', 'Envase', 18000, 'box', 'sky');
	INSERT INTO register (id, name) VALUES (101, 'Caja prueba');
	INSERT INTO role (id, name) VALUES (101, 'Rol prueba');
	INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES (101, 101, '101', 'Usuario prueba', 'hash'), (102, 101, '102', 'Beto prueba', 'hash');`

const (
	openShiftFixture = `
		INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal)
		VALUES (101, 101, 101, 'open', '2026-01-01T08:00:00.000Z', 0, 0);`
	countSaleItems                  = `SELECT COUNT(*), COALESCE(SUM(quantity), 0) FROM sale_item`
	countSales                      = `SELECT COUNT(*) FROM sale`
	selectSaleUserIDByInvoiceNumber = `SELECT user_id FROM sale WHERE invoice_number = ?`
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

type salesFixture struct {
	database    *sql.DB
	store       *Store
	saleService *SaleService
	saleReader  *SaleReader
	actingUsers *fakeActingUsers
}

func openSales(t *testing.T, isShiftOpen bool) salesFixture {
	t.Helper()
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, salesFixtures)
	if isShiftOpen {
		databasetest.Exec(t, testDatabase, openShiftFixture)
	}
	store := NewStore(testDatabase)
	products := catalog.NewProductReader(catalog.NewStore(testDatabase))
	actingUsers := &fakeActingUsers{userID: 102}
	saleService := NewSaleService(store, products, shifts.NewOpenShiftReader(shifts.NewStore(testDatabase)), actingUsers)
	saleService.SetContext(context.Background())
	return salesFixture{database: testDatabase, store: store, saleService: saleService, saleReader: NewSaleReader(store, products), actingUsers: actingUsers}
}

func cashSaleOf(productID catalog.ProductID, quantity int64, total int64) StoreSaleRequest {
	return StoreSaleRequest{
		Items:         []SaleItemRequest{{ProductID: productID, Quantity: quantity}},
		PaymentMethod: paymentMethodCash,
		Payments:      PaymentsRequest{Cash: total},
		CashReceived:  total,
	}
}

func (fixture salesFixture) sell(t *testing.T, request StoreSaleRequest) StoredSaleResource {
	t.Helper()
	storedSale, err := fixture.saleService.Store(request)
	if err != nil {
		t.Fatalf("store sale: %v", err)
	}
	return storedSale
}

func TestSchemaRejectsUnknownPaymentMethod(t *testing.T) {
	fixture := openSales(t, true)
	databasetest.ExecExpectingFailure(t, fixture.database,
		`INSERT INTO sale (invoice_number, shift_id, payment_method, total) VALUES ('FAC-09999', 101, 'cheque', 0)`)
}

func TestNextInvoiceNumber(t *testing.T) {
	fixture := openSales(t, true)
	service := NewInvoiceNumberService(fixture.store)
	service.SetContext(context.Background())
	if invoiceNumber, err := service.Show(); err != nil || invoiceNumber != "FAC-00001" {
		t.Fatalf("got %q, %v", invoiceNumber, err)
	}
	databasetest.Exec(t, fixture.database,
		`INSERT INTO sale (id, invoice_number, shift_id, payment_method, total) VALUES (7, 'FAC-00007', 101, 'cash', 0)`)
	if invoiceNumber, err := service.Show(); err != nil || invoiceNumber != "FAC-00008" {
		t.Fatalf("got %q, %v", invoiceNumber, err)
	}
}

func TestTransferPlatformIndex(t *testing.T) {
	platforms := NewTransferPlatformService().Index()
	if len(platforms) != 4 || platforms[0] != "Nequi" || platforms[3] != "Otra" {
		t.Fatalf("got %v", platforms)
	}
}

func TestSaleUsesCatalogPriceNotFrontendPrice(t *testing.T) {
	fixture := openSales(t, true)
	var request StoreSaleRequest
	payload := `{"items":[{"productId":101,"quantity":2,"unitPrice":1}],"paymentMethod":"cash","payments":{"cash":24000,"card":0,"transfer":0},"cashReceived":24000}`
	if err := json.Unmarshal([]byte(payload), &request); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if storedSale := fixture.sell(t, request); storedSale.Total != 24000 {
		t.Fatalf("got total %d", storedSale.Total)
	}
}

func TestSaleResponseAndShiftTotals(t *testing.T) {
	fixture := openSales(t, true)
	storedSale := fixture.sell(t, cashSaleOf(101, 2, 24000))
	if storedSale.InvoiceNumber != "FAC-00001" || storedSale.NextInvoiceNumber != "FAC-00002" || storedSale.Total != 24000 {
		t.Fatalf("got %+v", storedSale)
	}
	totals, err := NewShiftTotalsReader(fixture.store).FindSalesTotalsByShiftID(context.Background(), fixture.database, 101)
	if err != nil || totals != (shifts.SalesTotals{Tickets: 1, Sales: 24000, Cash: 24000}) {
		t.Fatalf("got %+v, %v", totals, err)
	}
}

func TestSaleMergesRepeatedProducts(t *testing.T) {
	fixture := openSales(t, true)
	request := cashSaleOf(101, 1, 24000)
	request.Items = append(request.Items, SaleItemRequest{ProductID: 101, Quantity: 1})
	fixture.sell(t, request)
	var itemCount, quantity int
	if err := fixture.database.QueryRow(countSaleItems).Scan(&itemCount, &quantity); err != nil || itemCount != 1 || quantity != 2 {
		t.Fatalf("got %d items with %d units, %v", itemCount, quantity, err)
	}
}

func TestSaleRejectsWhenRegisterIsClosed(t *testing.T) {
	_, err := openSales(t, false).saleService.Store(cashSaleOf(101, 1, 12000))
	if !errors.Is(err, shifts.ErrRegisterClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestSaleRejectsInvalidRequestsAndSavesNothing(t *testing.T) {
	fixture := openSales(t, true)
	cardWithChange := StoreSaleRequest{
		Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: paymentMethodCard,
		Payments: PaymentsRequest{Card: 12000}, CashReceived: 1000,
	}
	cases := []struct {
		name     string
		request  StoreSaleRequest
		expected error
	}{
		{"empty", StoreSaleRequest{PaymentMethod: paymentMethodCash}, ErrSaleEmpty},
		{"zero quantity", cashSaleOf(101, 0, 0), ErrSaleItemInvalid},
		{"unknown product", cashSaleOf(999, 1, 12000), ErrSaleProductNotFound},
		{"payments mismatch", cashSaleOf(101, 2, 20000), ErrSalePaymentsMismatch},
		{"unknown method", StoreSaleRequest{Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: "cheque"}, ErrSalePaymentMethodInvalid},
		{"transfer without platform", StoreSaleRequest{
			Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: paymentMethodTransfer,
			Payments: PaymentsRequest{Transfer: 12000}, TransferPlatform: "Paypal",
		}, ErrSaleTransferPlatformInvalid},
		{"card with cash", StoreSaleRequest{
			Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: paymentMethodCard,
			Payments: PaymentsRequest{Cash: 2000, Card: 10000},
		}, ErrSalePaymentInvalid},
		{"cash received with card", cardWithChange, ErrSalePaymentInvalid},
		{"negative amount", StoreSaleRequest{
			Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: paymentMethodMixed,
			Payments: PaymentsRequest{Cash: -1000, Card: 13000},
		}, ErrSalePaymentInvalid},
	}
	for _, testCase := range cases {
		if _, err := fixture.saleService.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("%s: got %v, want %v", testCase.name, err, testCase.expected)
		}
	}
	var saleCount int
	if err := fixture.database.QueryRow(countSales).Scan(&saleCount); err != nil || saleCount != 0 {
		t.Fatalf("saved %d sales, %v", saleCount, err)
	}
}

func TestMixedSaleWithChange(t *testing.T) {
	fixture := openSales(t, true)
	request := StoreSaleRequest{
		Items:         []SaleItemRequest{{ProductID: 101, Quantity: 1}, {ProductID: 102, Quantity: 1}, {ProductID: 101, Quantity: 1}, {ProductID: 101, Quantity: 1}},
		PaymentMethod: paymentMethodMixed,
		Payments:      PaymentsRequest{Cash: 24000, Card: 30000},
		CashReceived:  34000,
	}
	storedSale := fixture.sell(t, request)
	if storedSale.Total != 54000 || storedSale.ChangeGiven != 10000 {
		t.Fatalf("got %+v", storedSale)
	}
}

func TestTransferSaleKeepsPlatformAndReference(t *testing.T) {
	fixture := openSales(t, true)
	fixture.sell(t, StoreSaleRequest{
		Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: paymentMethodTransfer,
		Payments: PaymentsRequest{Transfer: 12000}, TransferPlatform: "Nequi", PaymentReference: "  ABC123 ",
	})
	sale, err := fixture.saleReader.FindByInvoiceNumber(context.Background(), "FAC-00001")
	if err != nil || sale.TransferPlatform != "Nequi" || sale.PaymentReference != "ABC123" || sale.CustomerName != defaultCustomerName {
		t.Fatalf("got %+v, %v", sale, err)
	}
}

func TestSaleReaderFindsInvoiceWithItemLooks(t *testing.T) {
	fixture := openSales(t, true)
	fixture.sell(t, cashSaleOf(101, 3, 36000))
	fixture.sell(t, cashSaleOf(102, 1, 18000))
	sale, err := fixture.saleReader.FindByInvoiceNumber(context.Background(), "FAC-00001")
	if err != nil || len(sale.Items) != 1 || sale.Items[0].Icon != "bottle" || sale.Items[0].Tone != "amber" || sale.Items[0].Quantity != 3 {
		t.Fatalf("got %+v, %v", sale, err)
	}
	missingSale, err := fixture.saleReader.FindByInvoiceNumber(context.Background(), "FAC-09999")
	if err != nil || missingSale != nil {
		t.Fatalf("got %+v, %v", missingSale, err)
	}
	recentSales, err := fixture.saleReader.FindRecent(context.Background(), 1)
	if err != nil || len(recentSales) != 1 || recentSales[0].InvoiceNumber != "FAC-00002" {
		t.Fatalf("got %+v, %v", recentSales, err)
	}
	invoiceNumberBySaleID, err := fixture.saleReader.FindInvoiceNumbersBySaleIDs(context.Background(), []SaleID{sale.ID, recentSales[0].ID})
	if err != nil || invoiceNumberBySaleID[sale.ID] != "FAC-00001" || invoiceNumberBySaleID[recentSales[0].ID] != "FAC-00002" {
		t.Fatalf("got %v, %v", invoiceNumberBySaleID, err)
	}
	soldItems, err := fixture.saleReader.FindItemsByIDs(context.Background(), []SaleItemID{sale.Items[0].ID})
	if err != nil || len(soldItems) != 1 || soldItems[0].SaleCreatedAt != sale.CreatedAt {
		t.Fatalf("got %+v, %v", soldItems, err)
	}
}

func TestSaleIsRecordedUnderTheActingUser(t *testing.T) {
	fixture := openSales(t, true)
	storedSale := fixture.sell(t, cashSaleOf(101, 1, 12000))
	var savedUserID domain.UserID
	if err := fixture.database.QueryRow(selectSaleUserIDByInvoiceNumber, storedSale.InvoiceNumber).Scan(&savedUserID); err != nil || savedUserID != 102 {
		t.Fatalf("user_id = %d (%v), want 102", savedUserID, err)
	}
}

func TestSaleWithoutSessionIsRejectedAndSavesNothing(t *testing.T) {
	fixture := openSales(t, true)
	fixture.actingUsers.err = errSessionRequired
	if _, err := fixture.saleService.Store(cashSaleOf(101, 1, 12000)); !errors.Is(err, errSessionRequired) {
		t.Fatalf("got %v", err)
	}
	var saleCount int
	if err := fixture.database.QueryRow(countSales).Scan(&saleCount); err != nil || saleCount != 0 {
		t.Fatalf("saved %d sales (%v)", saleCount, err)
	}
}

func TestSaleWithoutPermissionIsRejectedAndSavesNothing(t *testing.T) {
	fixture := openSales(t, true)
	fixture.actingUsers.deniedPermission = domain.PermissionSaleCreate
	if _, err := fixture.saleService.Store(cashSaleOf(101, 1, 12000)); !errors.Is(err, errPermissionDenied) {
		t.Fatalf("got %v, want errPermissionDenied", err)
	}
	var saleCount int
	if err := fixture.database.QueryRow(countSales).Scan(&saleCount); err != nil || saleCount != 0 {
		t.Fatalf("saved %d sales (%v)", saleCount, err)
	}
}

func (fixture salesFixture) expectNoSales(t *testing.T) {
	t.Helper()
	var saleCount int
	if err := fixture.database.QueryRow(countSales).Scan(&saleCount); err != nil || saleCount != 0 {
		t.Fatalf("saved %d sales (%v)", saleCount, err)
	}
}

func TestSaleRejectsOutOfRangeQuantitiesAndAmounts(t *testing.T) {
	fixture := openSales(t, true)
	gigantic := cashSaleOf(101, 576460752303423489, 12000)
	splitAcrossLines := cashSaleOf(101, 6000, 144000000)
	splitAcrossLines.Items = append(splitAcrossLines.Items, SaleItemRequest{ProductID: 101, Quantity: 6000})
	tooManyLines := cashSaleOf(101, 1, 12000)
	for len(tooManyLines.Items) <= maxSaleLines {
		tooManyLines.Items = append(tooManyLines.Items, SaleItemRequest{ProductID: 102, Quantity: 1})
	}
	giganticCashReceived := cashSaleOf(101, 1, 12000)
	giganticCashReceived.CashReceived = domain.MaxMoneyAmount + 1
	cases := []struct {
		name     string
		request  StoreSaleRequest
		expected error
	}{
		{"gigantic quantity", gigantic, ErrSaleItemInvalid},
		{"quantity split across lines", splitAcrossLines, ErrSaleItemInvalid},
		{"too many lines", tooManyLines, ErrSaleItemInvalid},
		{"gigantic cash received", giganticCashReceived, domain.ErrAmountOutOfRange},
	}
	for _, testCase := range cases {
		if _, err := fixture.saleService.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("%s: got %v, want %v", testCase.name, err, testCase.expected)
		}
	}
	fixture.expectNoSales(t)
}

func TestSaleAcceptsTheQuantityLimit(t *testing.T) {
	fixture := openSales(t, true)
	databasetest.Exec(t, fixture.database, `UPDATE product SET price = 2500 WHERE id = 102`)
	if storedSale := fixture.sell(t, cashSaleOf(102, domain.MaxItemQuantity, 24997500)); storedSale.Total != 24997500 {
		t.Fatalf("got total %d", storedSale.Total)
	}
}

func TestSaleRejectsInvalidCashReceivedPlatformAndReference(t *testing.T) {
	fixture := openSales(t, true)
	insufficientCash := cashSaleOf(101, 2, 24000)
	insufficientCash.CashReceived = 20000
	mixedWithoutPlatform := StoreSaleRequest{
		Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}, {ProductID: 102, Quantity: 2}}, PaymentMethod: paymentMethodMixed,
		Payments: PaymentsRequest{Cash: 18000, Transfer: 30000}, CashReceived: 18000,
	}
	longReference := StoreSaleRequest{
		Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}}, PaymentMethod: paymentMethodCard,
		Payments: PaymentsRequest{Card: 12000}, PaymentReference: strings.Repeat("A", maxReferenceLength+1),
	}
	cases := []struct {
		name     string
		request  StoreSaleRequest
		expected error
	}{
		{"insufficient cash received", insufficientCash, ErrSalePaymentInvalid},
		{"mixed with transfer and no platform", mixedWithoutPlatform, ErrSaleTransferPlatformInvalid},
		{"reference of 65 characters", longReference, ErrSalePaymentReferenceTooLong},
	}
	for _, testCase := range cases {
		if _, err := fixture.saleService.Store(testCase.request); !errors.Is(err, testCase.expected) {
			t.Errorf("%s: got %v, want %v", testCase.name, err, testCase.expected)
		}
	}
	fixture.expectNoSales(t)
}

func TestBackendComputesTheChange(t *testing.T) {
	fixture := openSales(t, true)
	cashWithChange := cashSaleOf(101, 2, 24000)
	cashWithChange.CashReceived = 50000
	if storedSale := fixture.sell(t, cashWithChange); storedSale.ChangeGiven != 26000 {
		t.Fatalf("cash change = %d, want 26000", storedSale.ChangeGiven)
	}
	var request StoreSaleRequest
	payload := `{"items":[{"productId":101,"quantity":1}],"paymentMethod":"cash","payments":{"cash":12000},"cashReceived":12000,"changeGiven":500000}`
	if err := json.Unmarshal([]byte(payload), &request); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if storedSale := fixture.sell(t, request); storedSale.ChangeGiven != 0 {
		t.Fatalf("frontend change was used: %d", storedSale.ChangeGiven)
	}
}

func TestMixedSaleWithTransferKeepsThePlatform(t *testing.T) {
	fixture := openSales(t, true)
	fixture.sell(t, StoreSaleRequest{
		Items: []SaleItemRequest{{ProductID: 101, Quantity: 1}, {ProductID: 102, Quantity: 2}}, PaymentMethod: paymentMethodMixed,
		Payments: PaymentsRequest{Cash: 18000, Transfer: 30000}, CashReceived: 20000, TransferPlatform: "Nequi",
	})
	sale, err := fixture.saleReader.FindByInvoiceNumber(context.Background(), "FAC-00001")
	if err != nil || sale.TransferPlatform != "Nequi" || sale.ChangeGiven != 2000 {
		t.Fatalf("got %+v, %v", sale, err)
	}
}

func TestInsertSaleRejectsAShiftClosedAfterValidation(t *testing.T) {
	fixture := openSales(t, true)
	sale := Sale{
		ShiftID: 101, UserID: 102, CreatedAt: domain.CurrentTimestamp(), PaymentMethod: paymentMethodCash, Total: 12000,
		Payments: Payments{Cash: 12000}, CustomerName: defaultCustomerName,
		Items: []SaleItem{{ProductID: 101, ProductName: "Salsa prueba", UnitPrice: 12000, Quantity: 1}},
	}
	databasetest.Exec(t, fixture.database, `UPDATE shift SET status = 'closed' WHERE id = 101`)
	if _, err := fixture.store.InsertSale(context.Background(), sale); !errors.Is(err, shifts.ErrRegisterClosed) {
		t.Fatalf("got %v, want ErrRegisterClosed", err)
	}
	fixture.expectNoSales(t)
	var itemCount, quantity int
	if err := fixture.database.QueryRow(countSaleItems).Scan(&itemCount, &quantity); err != nil || itemCount != 0 {
		t.Fatalf("saved %d sale items (%v)", itemCount, err)
	}
}
