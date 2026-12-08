package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"pos/internal/auth"
	"pos/internal/cashmovements"
	"pos/internal/catalog"
	"pos/internal/database"
	"pos/internal/domain"
	"pos/internal/returns"
	"pos/internal/sales"
	"pos/internal/shifts"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	windowTitle     = "POS"
	windowWidth     = 1280
	windowHeight    = 800
	windowMinWidth  = 1024
	windowMinHeight = 680
	failureExitCode = 1
)

type contextAwareService interface {
	SetContext(ctx context.Context)
}

type moduleStores struct {
	auth          *auth.Store
	catalog       *catalog.Store
	shifts        *shifts.Store
	sales         *sales.Store
	cashMovements *cashmovements.Store
	returns       *returns.Store
}

type moduleReaders struct {
	activeSession *auth.ActiveSession
	actingUsers   *auth.ActingUserReader
	products      *catalog.ProductReader
	openShifts    *shifts.OpenShiftReader
	sales         *sales.SaleReader
	shiftTotals   shifts.TotalsFinders
	expectedCash  *shifts.ExpectedCashReader
}

type errorLogger interface {
	LogError(ctx context.Context, message string)
}

type wailsErrorLogger struct{}

type backendErrorFormatter struct {
	ctx    context.Context
	logger errorLogger
}

type boundServices struct {
	contextAware   []contextAwareService
	stateless      []interface{}
	suspendWatcher *auth.SuspendWatcher
	errorFormatter *backendErrorFormatter
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(failureExitCode)
	}
}

func run() error {
	sqliteDatabase, err := openMigratedDatabase()
	if err != nil {
		return err
	}
	defer closeDatabase(sqliteDatabase)
	stores := newModuleStores(sqliteDatabase)
	return startWindow(buildServices(stores, newModuleReaders(stores)))
}

func openMigratedDatabase() (*sql.DB, error) {
	databasePath, err := database.DefaultPath()
	if err != nil {
		return nil, err
	}
	sqliteDatabase, err := database.Open(databasePath)
	if err != nil {
		return nil, err
	}
	return migrateOrClose(sqliteDatabase)
}

func migrateOrClose(sqliteDatabase *sql.DB) (*sql.DB, error) {
	if err := database.Migrate(context.Background(), sqliteDatabase); err != nil {
		closeDatabase(sqliteDatabase)
		return nil, err
	}
	return sqliteDatabase, nil
}

func closeDatabase(sqliteDatabase *sql.DB) {
	if err := sqliteDatabase.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "Error closing database:", err)
	}
}

func newModuleStores(sqliteDatabase *sql.DB) moduleStores {
	return moduleStores{
		auth:          auth.NewStore(sqliteDatabase),
		catalog:       catalog.NewStore(sqliteDatabase),
		shifts:        shifts.NewStore(sqliteDatabase),
		sales:         sales.NewStore(sqliteDatabase),
		cashMovements: cashmovements.NewStore(sqliteDatabase),
		returns:       returns.NewStore(sqliteDatabase),
	}
}

func newModuleReaders(stores moduleStores) moduleReaders {
	products := catalog.NewProductReader(stores.catalog)
	activeSession := auth.NewActiveSession(auth.WallClock{})
	shiftTotals := newShiftTotals(stores)
	return moduleReaders{
		activeSession: activeSession,
		actingUsers:   auth.NewActingUserReader(activeSession),
		products:      products,
		openShifts:    shifts.NewOpenShiftReader(stores.shifts),
		sales:         sales.NewSaleReader(stores.sales, products),
		shiftTotals:   shiftTotals,
		expectedCash:  shifts.NewExpectedCashReader(stores.shifts, shiftTotals),
	}
}

func newShiftTotals(stores moduleStores) shifts.TotalsFinders {
	return shifts.TotalsFinders{
		Sales:         sales.NewShiftTotalsReader(stores.sales),
		CashMovements: cashmovements.NewShiftTotalsReader(stores.cashMovements),
		Refunds:       returns.NewShiftTotalsReader(stores.returns),
	}
}

func buildServices(stores moduleStores, readers moduleReaders) boundServices {
	return boundServices{
		contextAware: []contextAwareService{
			auth.NewSessionService(stores.auth, readers.activeSession, auth.NewLoginThrottle(auth.WallClock{})),
			catalog.NewCategoryService(stores.catalog),
			catalog.NewProductService(stores.catalog),
			catalog.NewProductSuggestionService(stores.catalog),
			shifts.NewRegisterService(stores.shifts),
			shifts.NewShiftService(stores.shifts, readers.shiftTotals, readers.actingUsers),
			shifts.NewRegisterStatusService(stores.shifts, readers.shiftTotals),
			sales.NewInvoiceNumberService(stores.sales),
			sales.NewSaleService(stores.sales, readers.products, readers.openShifts, readers.actingUsers),
			cashmovements.NewCashMovementCategoryService(stores.cashMovements),
			cashmovements.NewCashMovementService(stores.cashMovements, readers.openShifts, readers.expectedCash, readers.actingUsers),
			returns.NewInvoiceService(stores.returns, readers.sales),
			returns.NewSaleReturnService(stores.returns, readers.sales, readers.openShifts, readers.expectedCash, readers.actingUsers),
		},
		stateless: []interface{}{
			shifts.NewDenominationService(),
			sales.NewTransferPlatformService(),
			returns.NewReturnReasonService(),
			returns.NewReturnPolicyService(),
		},
		suspendWatcher: auth.NewSuspendWatcher(readers.activeSession, auth.WallClock{}, auth.RuntimeLockNotifier{}),
		errorFormatter: &backendErrorFormatter{logger: wailsErrorLogger{}},
	}
}

func (services boundServices) startup(ctx context.Context) {
	services.setContext(ctx)
	services.suspendWatcher.Start(ctx)
}

func (services boundServices) setContext(ctx context.Context) {
	services.errorFormatter.SetContext(ctx)
	for _, service := range services.contextAware {
		service.SetContext(ctx)
	}
}

func (services boundServices) bindings() []interface{} {
	bindings := make([]interface{}, 0, len(services.contextAware)+len(services.stateless))
	for _, service := range services.contextAware {
		bindings = append(bindings, service)
	}
	return append(bindings, services.stateless...)
}

func startWindow(services boundServices) error {
	return wails.Run(&options.App{
		Title:            windowTitle,
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         windowMinWidth,
		MinHeight:        windowMinHeight,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 250, G: 250, B: 250, A: 1},
		OnStartup:        services.startup,
		Bind:             services.bindings(),
		ErrorFormatter:   services.errorFormatter.Format,
	})
}

func (logger wailsErrorLogger) LogError(ctx context.Context, message string) {
	runtime.LogError(ctx, message)
}

func (formatter *backendErrorFormatter) SetContext(ctx context.Context) {
	formatter.ctx = ctx
}

func (formatter *backendErrorFormatter) Format(err error) any {
	var domainError domain.DomainError
	if errors.As(err, &domainError) {
		return domainError.Error()
	}
	formatter.logger.LogError(formatter.ctx, err.Error())
	return domain.ErrInternal.Error()
}
