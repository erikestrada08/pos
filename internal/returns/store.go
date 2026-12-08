package returns

import (
	"context"
	"database/sql"
	"fmt"

	"pos/internal/database"
	"pos/internal/sales"
	"pos/internal/shifts"
)

const (
	saleReturnItemColumnCount = 4

	selectReturnedQuantitiesBySaleItemIDs = `
		SELECT sale_item_id, SUM(quantity)
		FROM sale_return_item
		WHERE sale_item_id IN (%s)
		GROUP BY sale_item_id`

	selectSaleReturnsByShiftID = `
		SELECT sale_return.id, sale_return.shift_id, sale_return.created_at, sale_return.reason,
			sale_return.item_condition, sale_return.refund_method, sale_return.total, MIN(sale_return_item.sale_item_id)
		FROM sale_return
		JOIN sale_return_item ON sale_return_item.sale_return_id = sale_return.id
		WHERE sale_return.shift_id = ?
		GROUP BY sale_return.id
		ORDER BY sale_return.created_at, sale_return.id`

	insertSaleReturn = `
		INSERT INTO sale_return (shift_id, user_id, created_at, reason, item_condition, refund_method, total)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	insertSaleReturnItems = `
		INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price)
		VALUES %s`

	selectRefundTotalsByShiftID = `
		SELECT
			COALESCE(SUM(CASE WHEN refund_method = ? THEN total END), 0),
			COALESCE(SUM(CASE WHEN refund_method = ? THEN total END), 0),
			COALESCE(SUM(CASE WHEN refund_method = ? THEN total END), 0)
		FROM sale_return
		WHERE shift_id = ?`
)

type Store struct {
	database *sql.DB
}

func NewStore(database *sql.DB) *Store {
	return &Store{database: database}
}

func (store *Store) FindReturnedQuantitiesBySaleItemIDs(ctx context.Context, saleItemIDs []sales.SaleItemID) (map[sales.SaleItemID]int64, error) {
	if len(saleItemIDs) == 0 {
		return map[sales.SaleItemID]int64{}, nil
	}
	query := fmt.Sprintf(selectReturnedQuantitiesBySaleItemIDs, database.Placeholders(len(saleItemIDs)))
	rows, err := store.database.QueryContext(ctx, query, database.Arguments(saleItemIDs)...)
	if err != nil {
		return nil, fmt.Errorf("find returned quantities: %w", err)
	}
	defer rows.Close()
	return scanReturnedQuantities(rows)
}

func (store *Store) FindByShiftID(ctx context.Context, shiftID shifts.ShiftID) ([]SaleReturn, error) {
	rows, err := store.database.QueryContext(ctx, selectSaleReturnsByShiftID, shiftID)
	if err != nil {
		return nil, fmt.Errorf("find sale returns: %w", err)
	}
	defer rows.Close()
	return scanSaleReturns(rows)
}

func (store *Store) Insert(ctx context.Context, saleReturn SaleReturn) (SaleReturn, error) {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return SaleReturn{}, fmt.Errorf("begin insert sale return: %w", err)
	}
	defer transaction.Rollback()
	storedSaleReturn, err := insertSaleReturnWithin(ctx, transaction, saleReturn)
	if err != nil {
		return SaleReturn{}, err
	}
	return storedSaleReturn, wrapError("commit sale return", transaction.Commit())
}

func insertSaleReturnWithin(ctx context.Context, transaction *sql.Tx, saleReturn SaleReturn) (SaleReturn, error) {
	result, err := transaction.ExecContext(ctx, insertSaleReturn, saleReturn.ShiftID, saleReturn.UserID, saleReturn.CreatedAt,
		saleReturn.Reason, saleReturn.ItemCondition, saleReturn.RefundMethod, saleReturn.Total)
	if err != nil {
		return SaleReturn{}, fmt.Errorf("insert sale return: %w", err)
	}
	insertedID, err := result.LastInsertId()
	if err != nil {
		return SaleReturn{}, fmt.Errorf("read inserted sale return id: %w", err)
	}
	saleReturn.ID = SaleReturnID(insertedID)
	return saleReturn, insertSaleReturnItemsOf(ctx, transaction, saleReturn)
}

func insertSaleReturnItemsOf(ctx context.Context, transaction *sql.Tx, saleReturn SaleReturn) error {
	query := fmt.Sprintf(insertSaleReturnItems, database.ValueGroups(len(saleReturn.Items), saleReturnItemColumnCount))
	_, err := transaction.ExecContext(ctx, query, saleReturnItemArguments(saleReturn)...)
	return wrapError("insert sale return items", err)
}

func saleReturnItemArguments(saleReturn SaleReturn) []any {
	arguments := make([]any, 0, len(saleReturn.Items)*saleReturnItemColumnCount)
	for _, item := range saleReturn.Items {
		arguments = append(arguments, saleReturn.ID, item.SaleItemID, item.Quantity, item.UnitPrice)
	}
	return arguments
}

func (store *Store) FindRefundTotalsByShiftID(ctx context.Context, shiftID shifts.ShiftID) (shifts.RefundTotals, error) {
	var totals shifts.RefundTotals
	err := store.database.QueryRowContext(ctx, selectRefundTotalsByShiftID, refundMethodCash, refundMethodCard, refundMethodTransfer, shiftID).
		Scan(&totals.Cash, &totals.Card, &totals.Transfer)
	return totals, wrapError("find refund totals", err)
}

func scanReturnedQuantities(rows *sql.Rows) (map[sales.SaleItemID]int64, error) {
	returnedQuantityBySaleItemID := map[sales.SaleItemID]int64{}
	for rows.Next() {
		var saleItemID sales.SaleItemID
		var returnedQuantity int64
		if err := rows.Scan(&saleItemID, &returnedQuantity); err != nil {
			return nil, fmt.Errorf("scan returned quantity: %w", err)
		}
		returnedQuantityBySaleItemID[saleItemID] = returnedQuantity
	}
	return returnedQuantityBySaleItemID, rows.Err()
}

func scanSaleReturns(rows *sql.Rows) ([]SaleReturn, error) {
	saleReturns := []SaleReturn{}
	for rows.Next() {
		var saleReturn SaleReturn
		err := rows.Scan(&saleReturn.ID, &saleReturn.ShiftID, &saleReturn.CreatedAt, &saleReturn.Reason,
			&saleReturn.ItemCondition, &saleReturn.RefundMethod, &saleReturn.Total, &saleReturn.firstSaleItemID)
		if err != nil {
			return nil, fmt.Errorf("scan sale return: %w", err)
		}
		saleReturns = append(saleReturns, saleReturn)
	}
	return saleReturns, rows.Err()
}

func wrapError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", action, err)
}
