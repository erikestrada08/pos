package sales

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/internal/database"
	"pos/internal/shifts"
)

const (
	saleItemColumnCount = 5

	selectNextSaleSequence = `
		SELECT COALESCE(MAX(id), 0) + 1
		FROM sale`

	insertSaleIntoOpenShift = `
		INSERT INTO sale (id, invoice_number, shift_id, user_id, created_at, payment_method, total, cash_amount, card_amount,
			transfer_amount, change_given, transfer_platform, payment_reference, customer_name)
		SELECT ?, ?, shift.id, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?
		FROM shift
		WHERE shift.id = ? AND shift.status = 'open'`

	insertSaleItems = `
		INSERT INTO sale_item (sale_id, product_id, product_name, unit_price, quantity)
		VALUES %s`

	selectSalesTotalsByShiftID = `
		SELECT COUNT(*), COALESCE(SUM(total), 0), COALESCE(SUM(cash_amount), 0),
			COALESCE(SUM(card_amount), 0), COALESCE(SUM(transfer_amount), 0)
		FROM sale
		WHERE shift_id = ?`

	selectSaleColumns = `
		SELECT id, invoice_number, shift_id, created_at, payment_method, total, cash_amount, card_amount,
			transfer_amount, change_given, COALESCE(transfer_platform, ''), COALESCE(payment_reference, ''), customer_name
		FROM sale`

	selectRecentSales = selectSaleColumns + `
		ORDER BY id DESC
		LIMIT ?`

	selectSaleByInvoiceNumber = selectSaleColumns + `
		WHERE invoice_number = ?`

	selectSaleItemColumns = `
		SELECT sale_item.id, sale_item.sale_id, sale.invoice_number, sale.created_at, sale_item.product_id, sale_item.product_name,
			sale_item.unit_price, sale_item.quantity
		FROM sale_item
		JOIN sale ON sale.id = sale_item.sale_id`

	selectSaleItemsBySaleID = selectSaleItemColumns + `
		WHERE sale_item.sale_id = ?
		ORDER BY sale_item.id`

	selectInvoiceNumbersBySaleIDs = `
		SELECT id, invoice_number
		FROM sale
		WHERE id IN (%s)`

	selectSaleItemsByIDs = selectSaleItemColumns + `
		WHERE sale_item.id IN (%s)
		ORDER BY sale_item.id`
)

type Store struct {
	database *sql.DB
}

type rowScanner interface {
	Scan(dest ...any) error
}

func NewStore(database *sql.DB) *Store {
	return &Store{database: database}
}

func (store *Store) FindNextInvoiceNumber(ctx context.Context) (string, error) {
	var nextSequence int64
	if err := store.database.QueryRowContext(ctx, selectNextSaleSequence).Scan(&nextSequence); err != nil {
		return "", fmt.Errorf("find next invoice number: %w", err)
	}
	return FormatInvoiceNumber(nextSequence), nil
}

func (store *Store) InsertSale(ctx context.Context, sale Sale) (Sale, error) {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return Sale{}, fmt.Errorf("begin insert sale: %w", err)
	}
	defer transaction.Rollback()
	storedSale, err := insertSaleWithin(ctx, transaction, sale)
	if err != nil {
		return Sale{}, err
	}
	return storedSale, wrapError("commit sale", transaction.Commit())
}

func insertSaleWithin(ctx context.Context, transaction *sql.Tx, sale Sale) (Sale, error) {
	var nextSequence int64
	if err := transaction.QueryRowContext(ctx, selectNextSaleSequence).Scan(&nextSequence); err != nil {
		return Sale{}, fmt.Errorf("find next sale sequence: %w", err)
	}
	sale.ID = SaleID(nextSequence)
	sale.InvoiceNumber = FormatInvoiceNumber(nextSequence)
	if err := insertSaleHeader(ctx, transaction, sale); err != nil {
		return Sale{}, err
	}
	return sale, insertSaleItemsOf(ctx, transaction, sale)
}

func insertSaleHeader(ctx context.Context, transaction *sql.Tx, sale Sale) error {
	result, err := transaction.ExecContext(ctx, insertSaleIntoOpenShift,
		sale.ID, sale.InvoiceNumber, sale.UserID, sale.CreatedAt, sale.PaymentMethod, sale.Total,
		sale.Payments.Cash, sale.Payments.Card, sale.Payments.Transfer, sale.ChangeGiven,
		sale.TransferPlatform, sale.PaymentReference, sale.CustomerName, sale.ShiftID)
	if err != nil {
		return fmt.Errorf("insert sale: %w", err)
	}
	return ensureShiftWasOpen(result)
}

func ensureShiftWasOpen(result sql.Result) error {
	insertedSales, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count inserted sales: %w", err)
	}
	if insertedSales == 0 {
		return shifts.ErrRegisterClosed
	}
	return nil
}

func insertSaleItemsOf(ctx context.Context, transaction *sql.Tx, sale Sale) error {
	query := fmt.Sprintf(insertSaleItems, database.ValueGroups(len(sale.Items), saleItemColumnCount))
	_, err := transaction.ExecContext(ctx, query, saleItemArguments(sale)...)
	return wrapError("insert sale items", err)
}

func saleItemArguments(sale Sale) []any {
	arguments := make([]any, 0, len(sale.Items)*saleItemColumnCount)
	for _, item := range sale.Items {
		arguments = append(arguments, sale.ID, item.ProductID, item.ProductName, item.UnitPrice, item.Quantity)
	}
	return arguments
}

func (store *Store) FindSalesTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID shifts.ShiftID) (shifts.SalesTotals, error) {
	var totals shifts.SalesTotals
	err := querier.QueryRowContext(ctx, selectSalesTotalsByShiftID, shiftID).
		Scan(&totals.Tickets, &totals.Sales, &totals.Cash, &totals.Card, &totals.Transfer)
	return totals, wrapError("find sales totals", err)
}

func (store *Store) FindRecentSales(ctx context.Context, limit int) ([]Sale, error) {
	rows, err := store.database.QueryContext(ctx, selectRecentSales, limit)
	if err != nil {
		return nil, fmt.Errorf("find recent sales: %w", err)
	}
	defer rows.Close()
	return scanSales(rows)
}

func (store *Store) FindSaleByInvoiceNumber(ctx context.Context, invoiceNumber string) (*Sale, error) {
	row := store.database.QueryRowContext(ctx, selectSaleByInvoiceNumber, invoiceNumber)
	sale, err := scanSale(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &sale, wrapError("find sale by invoice number", err)
}

func (store *Store) FindSaleItemsBySaleID(ctx context.Context, saleID SaleID) ([]SaleItem, error) {
	rows, err := store.database.QueryContext(ctx, selectSaleItemsBySaleID, saleID)
	if err != nil {
		return nil, fmt.Errorf("find sale items: %w", err)
	}
	defer rows.Close()
	return scanSaleItems(rows)
}

func (store *Store) FindSaleItemsByIDs(ctx context.Context, saleItemIDs []SaleItemID) ([]SaleItem, error) {
	if len(saleItemIDs) == 0 {
		return []SaleItem{}, nil
	}
	query := fmt.Sprintf(selectSaleItemsByIDs, database.Placeholders(len(saleItemIDs)))
	rows, err := store.database.QueryContext(ctx, query, database.Arguments(saleItemIDs)...)
	if err != nil {
		return nil, fmt.Errorf("find sale items by ids: %w", err)
	}
	defer rows.Close()
	return scanSaleItems(rows)
}

func scanSale(row rowScanner) (Sale, error) {
	var sale Sale
	err := row.Scan(
		&sale.ID, &sale.InvoiceNumber, &sale.ShiftID, &sale.CreatedAt, &sale.PaymentMethod, &sale.Total,
		&sale.Payments.Cash, &sale.Payments.Card, &sale.Payments.Transfer, &sale.ChangeGiven,
		&sale.TransferPlatform, &sale.PaymentReference, &sale.CustomerName,
	)
	return sale, err
}

func scanSales(rows *sql.Rows) ([]Sale, error) {
	sales := []Sale{}
	for rows.Next() {
		sale, err := scanSale(rows)
		if err != nil {
			return nil, fmt.Errorf("scan sale: %w", err)
		}
		sales = append(sales, sale)
	}
	return sales, rows.Err()
}

func (store *Store) FindInvoiceNumbersBySaleIDs(ctx context.Context, saleIDs []SaleID) (map[SaleID]string, error) {
	if len(saleIDs) == 0 {
		return map[SaleID]string{}, nil
	}
	query := fmt.Sprintf(selectInvoiceNumbersBySaleIDs, database.Placeholders(len(saleIDs)))
	rows, err := store.database.QueryContext(ctx, query, database.Arguments(saleIDs)...)
	if err != nil {
		return nil, fmt.Errorf("find invoice numbers: %w", err)
	}
	defer rows.Close()
	return scanInvoiceNumbers(rows)
}

func scanInvoiceNumbers(rows *sql.Rows) (map[SaleID]string, error) {
	invoiceNumberBySaleID := map[SaleID]string{}
	for rows.Next() {
		var saleID SaleID
		var invoiceNumber string
		if err := rows.Scan(&saleID, &invoiceNumber); err != nil {
			return nil, fmt.Errorf("scan invoice number: %w", err)
		}
		invoiceNumberBySaleID[saleID] = invoiceNumber
	}
	return invoiceNumberBySaleID, rows.Err()
}

func scanSaleItems(rows *sql.Rows) ([]SaleItem, error) {
	items := []SaleItem{}
	for rows.Next() {
		var item SaleItem
		err := rows.Scan(&item.ID, &item.SaleID, &item.InvoiceNumber, &item.SaleCreatedAt, &item.ProductID, &item.ProductName, &item.UnitPrice, &item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("scan sale item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func wrapError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", action, err)
}
