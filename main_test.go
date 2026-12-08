package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"pos/internal/auth"
	"pos/internal/cashmovements"
	"pos/internal/catalog"
	"pos/internal/database"
	"pos/internal/domain"
	"pos/internal/returns"
	"pos/internal/sales"
	"pos/internal/shifts"
)

const (
	integrationDatabaseFileName = "integration.db"
	testDocumentNumber          = "1000000001"
	testPin                     = "1234"
	closingRaceAttempts         = 20

	insertTestUser = `
		INSERT OR IGNORE INTO role (id, name) VALUES (1, 'Cajero jefe');
		INSERT OR IGNORE INTO role_permission (role_id, permission_id) SELECT 1, id FROM permission;
		INSERT OR IGNORE INTO user (id, role_id, document_number, full_name, pin_hash)
			VALUES (1, 1, '1000000001', 'Juan Pérez Gómez', ?);`
)

type application struct {
	session       *auth.SessionService
	categories    *catalog.CategoryService
	products      *catalog.ProductService
	suggestions   *catalog.ProductSuggestionService
	registers     *shifts.RegisterService
	shifts        *shifts.ShiftService
	status        *shifts.RegisterStatusService
	invoiceNumber *sales.InvoiceNumberService
	sales         *sales.SaleService
	movements     *cashmovements.CashMovementService
	invoices      *returns.InvoiceService
	saleReturns   *returns.SaleReturnService
}

func openApplication(t *testing.T, databasePath string) application {
	t.Helper()
	sqliteDatabase, err := database.Open(databasePath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { closeDatabase(sqliteDatabase) })
	if _, err := migrateOrClose(sqliteDatabase); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	seedTestUser(t, sqliteDatabase)
	stores := newModuleStores(sqliteDatabase)
	services := buildServices(stores, newModuleReaders(stores))
	services.setContext(context.Background())
	return applicationFrom(t, services)
}

func seedTestUser(t *testing.T, sqliteDatabase *sql.DB) {
	t.Helper()
	pinHash, err := bcrypt.GenerateFromPassword([]byte(testPin), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash pin: %v", err)
	}
	if _, err := sqliteDatabase.Exec(insertTestUser, string(pinHash)); err != nil {
		t.Fatalf("seed user: %v", err)
	}
}

func applicationFrom(t *testing.T, services boundServices) application {
	t.Helper()
	var app application
	for _, service := range services.contextAware {
		assignService(&app, service)
	}
	return app
}

func assignService(app *application, service contextAwareService) {
	switch bound := service.(type) {
	case *auth.SessionService:
		app.session = bound
	case *catalog.CategoryService:
		app.categories = bound
	case *catalog.ProductService:
		app.products = bound
	case *catalog.ProductSuggestionService:
		app.suggestions = bound
	case *shifts.RegisterService:
		app.registers = bound
	case *shifts.ShiftService:
		app.shifts = bound
	case *shifts.RegisterStatusService:
		app.status = bound
	case *sales.InvoiceNumberService:
		app.invoiceNumber = bound
	case *sales.SaleService:
		app.sales = bound
	case *cashmovements.CashMovementService:
		app.movements = bound
	case *returns.InvoiceService:
		app.invoices = bound
	case *returns.SaleReturnService:
		app.saleReturns = bound
	}
}

func must[Value any](value Value, err error) Value {
	if err != nil {
		panic(err)
	}
	return value
}

func expectJSONKeys(t *testing.T, name string, value any, expectedKeys ...string) {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("%s: marshal: %v", name, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatalf("%s: not a JSON object: %s", name, payload)
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	slices.Sort(expectedKeys)
	if !slices.Equal(keys, expectedKeys) {
		t.Errorf("%s: keys %v, want %v", name, keys, expectedKeys)
	}
}

func TestFullShiftJourneyMatchesTheFrontendContract(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), integrationDatabaseFileName)
	app := openApplication(t, databasePath)

	if _, err := app.sales.Store(sales.StoreSaleRequest{}); err == nil {
		t.Fatal("a sale was accepted without a session")
	}
	session := must(app.session.Store(auth.StoreSessionRequest{DocumentNumber: testDocumentNumber, Pin: testPin}))
	expectJSONKeys(t, "session", session, "user", "permissions", "idleTimeoutMinutes", "lockOnSuspend")
	expectJSONKeys(t, "session user", session.User, "id", "fullName", "initials", "roleName")
	if session.User.Initials != "JP" || len(session.Permissions) != 6 || session.IdleTimeoutMinutes != 5 {
		t.Fatalf("session: %+v", session)
	}

	products := must(app.products.Index())
	categories := must(app.categories.Index())
	if len(products) != 12 || len(categories) != 4 || categories[0].Name != "Salsas" {
		t.Fatalf("seed catalog: %d products, %+v", len(products), categories)
	}
	expectJSONKeys(t, "product", products[0], "id", "categoryId", "barcode", "name", "shortName", "price", "icon", "tone", "imagePath")
	suggested := must(app.suggestions.Index(catalog.SuggestProductsRequest{ProductIDsInCart: []catalog.ProductID{10, 9}}))
	if len(suggested) != 3 || suggested[0].ID != 6 || suggested[1].ID != 7 || suggested[2].ID != 11 {
		t.Fatalf("suggestions: %+v", suggested)
	}

	firstStatus := must(app.status.Show())
	expectJSONKeys(t, "status", firstStatus, "shift", "lastClosing", "nextShiftId", "suggestedOpeningFloat")
	if firstStatus.Shift != nil || firstStatus.NextShiftID != 1 || firstStatus.SuggestedOpeningFloat != 200000 {
		t.Fatalf("first status: %+v", firstStatus)
	}
	registers := must(app.registers.Index())
	openedShift := must(app.shifts.Store(shifts.OpenShiftRequest{RegisterID: registers[0].ID, OpeningFloat: 200000}))
	expectJSONKeys(t, "shift", openedShift, "id", "registerId", "registerName", "cashier", "openedAt", "openingFloat", "salesGoal", "openingNote", "totals", "refunds")
	if openedShift.Cashier.Name != "Juan Pérez Gómez" || openedShift.Cashier.Initials != "JP" {
		t.Fatalf("shift cashier: %+v", openedShift.Cashier)
	}
	if must(app.invoiceNumber.Show()) != "FAC-00001" {
		t.Fatal("first invoice number is not FAC-00001")
	}

	cashSale := must(app.sales.Store(sales.StoreSaleRequest{
		Items:         []sales.SaleItemRequest{{ProductID: 1, Quantity: 2}},
		PaymentMethod: "cash", Payments: sales.PaymentsRequest{Cash: 24000}, CashReceived: 50000,
	}))
	expectJSONKeys(t, "stored sale", cashSale, "invoiceNumber", "total", "changeGiven", "nextInvoiceNumber")
	must(app.sales.Store(sales.StoreSaleRequest{
		Items:         []sales.SaleItemRequest{{ProductID: 10, Quantity: 1}},
		PaymentMethod: "card", Payments: sales.PaymentsRequest{Card: 32000}, PaymentReference: "APR-1",
	}))
	must(app.sales.Store(sales.StoreSaleRequest{
		Items:         []sales.SaleItemRequest{{ProductID: 9, Quantity: 3}},
		PaymentMethod: "transfer", Payments: sales.PaymentsRequest{Transfer: 12000}, TransferPlatform: "Nequi",
	}))
	mixedSale := must(app.sales.Store(sales.StoreSaleRequest{
		Items:         []sales.SaleItemRequest{{ProductID: 4, Quantity: 2}},
		PaymentMethod: "mixed", Payments: sales.PaymentsRequest{Cash: 6000, Card: 20000, Transfer: 10000}, CashReceived: 10000, TransferPlatform: "Nequi",
	}))
	if mixedSale.InvoiceNumber != "FAC-00004" || mixedSale.NextInvoiceNumber != "FAC-00005" {
		t.Fatalf("mixed sale: %+v", mixedSale)
	}

	inflow := must(app.movements.Store(cashmovements.StoreCashMovementRequest{CategoryID: 1, Amount: 50000, Note: "Sencillo"}))
	expectJSONKeys(t, "cash movement", inflow, "id", "createdAt", "type", "categoryId", "categoryName", "amount", "note")
	must(app.movements.Store(cashmovements.StoreCashMovementRequest{CategoryID: 5, Amount: 45000}))

	invoice := must(app.invoices.Show("1"))
	expectJSONKeys(t, "invoice", *invoice, "id", "invoiceNumber", "createdAt", "paymentMethod", "customerName", "paymentReference", "transferPlatform", "items", "total", "returnDeadline", "isReturnable")
	expectJSONKeys(t, "invoice item", invoice.Items[0], "id", "productId", "productName", "icon", "tone", "unitPrice", "quantity", "returnedQuantity")
	expectJSONKeys(t, "recent invoice", must(app.invoices.Index(5))[0], "invoiceNumber", "createdAt")
	saleReturn := must(app.saleReturns.Store(returns.StoreSaleReturnRequest{
		Items:  []returns.SaleReturnItemRequest{{SaleItemID: invoice.Items[0].ID, Quantity: 1}},
		Reason: "Producto defectuoso", ItemCondition: "restock", RefundMethod: "cash",
	}))
	expectJSONKeys(t, "sale return", saleReturn, "id", "createdAt", "invoiceNumber", "total", "reason", "itemCondition", "refundMethod")

	openStatus := must(app.status.Show())
	expectedTotals := shifts.ShiftTotalsResource{Tickets: 4, Sales: 104000, Cash: 30000, Card: 52000, Transfer: 22000}
	if openStatus.Shift.Totals != expectedTotals || openStatus.Shift.Refunds.Cash != 12000 {
		t.Fatalf("open shift totals: %+v / refunds %+v", openStatus.Shift.Totals, openStatus.Shift.Refunds)
	}

	expectedCash := int64(200000 + 30000 + 50000 - 45000 - 12000)
	audit := must(app.shifts.Update(shifts.CloseShiftRequest{QuantityByDenomination: map[int64]int64{100000: 2, 20000: 1}, CoinsCounted: 3000, NextFloat: 200000}))
	expectJSONKeys(t, "audit", audit, "shiftId", "registerName", "closedAt", "cashExpected", "cashCounted", "cashDifference",
		"openingFloat", "cashSales", "cashIn", "cashOut", "cashRefunds", "cardTotal", "transferTotal", "nextFloat", "cashToDeliver")
	if audit.CashExpected != expectedCash || audit.CashCounted != 223000 || audit.CashDifference != 0 || audit.CardTotal != 52000 {
		t.Fatalf("audit: %+v", audit)
	}

	reopened := openApplication(t, databasePath)
	persistedStatus := must(reopened.status.Show())
	if persistedStatus.Shift != nil || persistedStatus.LastClosing == nil || persistedStatus.LastClosing.CashExpected != expectedCash || persistedStatus.NextShiftID != 2 {
		t.Fatalf("status after restart: %+v", persistedStatus)
	}
	if must(reopened.invoiceNumber.Show()) != "FAC-00005" {
		t.Fatal("invoice sequence was not persisted")
	}
}

func TestCashMovementDuringClosingIsCountedOrRejected(t *testing.T) {
	app := openApplication(t, filepath.Join(t.TempDir(), integrationDatabaseFileName))
	must(app.session.Store(auth.StoreSessionRequest{DocumentNumber: testDocumentNumber, Pin: testPin}))
	registerID := must(app.registers.Index())[0].ID
	for attempt := 0; attempt < closingRaceAttempts; attempt++ {
		must(app.shifts.Store(shifts.OpenShiftRequest{RegisterID: registerID, OpeningFloat: 200000}))
		inflowErr, audit, closeErr := raceInflowAgainstClosing(app)
		if closeErr != nil {
			t.Fatalf("attempt %d: close: %v", attempt, closeErr)
		}
		expectInflowCountedOrRejected(t, attempt, inflowErr, audit)
	}
}

func raceInflowAgainstClosing(app application) (error, shifts.ClosingAuditResource, error) {
	var waitGroup sync.WaitGroup
	var inflowErr, closeErr error
	var audit shifts.ClosingAuditResource
	waitGroup.Add(2)
	go func() {
		defer waitGroup.Done()
		_, inflowErr = app.movements.Store(cashmovements.StoreCashMovementRequest{CategoryID: 1, Amount: 50000})
	}()
	go func() {
		defer waitGroup.Done()
		audit, closeErr = app.shifts.Update(shifts.CloseShiftRequest{NextFloat: 200000})
	}()
	waitGroup.Wait()
	return inflowErr, audit, closeErr
}

func expectInflowCountedOrRejected(t *testing.T, attempt int, inflowErr error, audit shifts.ClosingAuditResource) {
	t.Helper()
	if inflowErr == nil && (audit.CashIn != 50000 || audit.CashExpected != 250000) {
		t.Fatalf("attempt %d: the inflow was saved but not counted: %+v", attempt, audit)
	}
	if inflowErr != nil && (!errors.Is(inflowErr, shifts.ErrRegisterClosed) || audit.CashExpected != 200000) {
		t.Fatalf("attempt %d: inflow %v with audit %+v", attempt, inflowErr, audit)
	}
}

type recordingErrorLogger struct {
	messages []string
}

func (logger *recordingErrorLogger) LogError(ctx context.Context, message string) {
	logger.messages = append(logger.messages, message)
}

func TestErrorFormatterKeepsDomainErrorsAndHidesInternalOnes(t *testing.T) {
	logger := &recordingErrorLogger{}
	formatter := &backendErrorFormatter{ctx: context.Background(), logger: logger}
	wrapped := fmt.Errorf("insert sale: %w", shifts.ErrRegisterClosed)
	if formatted := formatter.Format(wrapped); formatted != shifts.ErrRegisterClosed.Error() {
		t.Fatalf("wrapped domain error: got %v", formatted)
	}
	databasePath := filepath.Join(t.TempDir(), integrationDatabaseFileName)
	sqliteDatabase, err := database.Open(databasePath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer closeDatabase(sqliteDatabase)
	_, sqliteErr := sqliteDatabase.Exec(`SELECT * FROM missing_table`)
	formatted, isText := formatter.Format(fmt.Errorf("open %s: %w", databasePath, sqliteErr)).(string)
	if !isText || formatted != domain.ErrInternal.Error() || strings.Contains(formatted, databasePath) {
		t.Fatalf("sqlite error: got %v", formatted)
	}
	if len(logger.messages) != 1 || !strings.Contains(logger.messages[0], "missing_table") {
		t.Fatalf("logged %v", logger.messages)
	}
}
