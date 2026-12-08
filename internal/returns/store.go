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
	selectReturnedQuantitiesBySaleItemIDs = `
		SELECT sale_item_id, SUM(quantity)
		FROM sale_return_item
		WHERE sale_item_id IN (%s)
		GROUP BY sale_item_id`

	selectSaleReturnsByShiftID = `
		SELECT id, shift_id, sale_id, created_at, reason, item_condition, refund_method, total
		FROM sale_return
		WHERE shift_id = ?
		ORDER BY created_at, id`

	insertSaleReturnIntoOpenShift = `
		INSERT INTO sale_return (shift_id, sale_id, user_id, created_at, reason, item_condition, refund_method, total)
		SELECT shift.id, ?, ?, ?, ?, ?, ?, ?
		FROM shift
		WHERE shift.id = ? AND shift.status = 'open'`

	insertSaleReturnItemWithinSoldQuantity = `
		INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price)
		SELECT ?, sale_item.id, ?, ?
		FROM sale_item
		WHERE sale_item.id = ?
			AND sale_item.quantity - COALESCE(
				(SELECT SUM(sale_return_item.quantity) FROM sale_return_item WHERE sale_return_item.sale_item_id = sale_item.id), 0
			) >= ?`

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

func (store *Store) Begin(ctx context.Context) (*sql.Tx, error) {
	transaction, err := store.database.BeginTx(ctx, nil)
	return transaction, wrapError("begin sale return", err)
}

func (store *Store) Insert(ctx context.Context, transaction *sql.Tx, saleReturn SaleReturn) (SaleReturn, error) {
	result, err := transaction.ExecContext(ctx, insertSaleReturnIntoOpenShift, saleReturn.SaleID, saleReturn.UserID, saleReturn.CreatedAt,
		saleReturn.Reason, saleReturn.ItemCondition, saleReturn.RefundMethod, saleReturn.Total, saleReturn.ShiftID)
	if err != nil {
		return SaleReturn{}, fmt.Errorf("insert sale return: %w", err)
	}
	saleReturn.ID, err = insertedSaleReturnID(result)
	if err != nil {
		return SaleReturn{}, err
	}
	return saleReturn, insertSaleReturnItemsOf(ctx, transaction, saleReturn)
}

func insertedSaleReturnID(result sql.Result) (SaleReturnID, error) {
	insertedSaleReturns, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count inserted sale returns: %w", err)
	}
	if insertedSaleReturns == 0 {
		return 0, shifts.ErrRegisterClosed
	}
	insertedID, err := result.LastInsertId()
	return SaleReturnID(insertedID), wrapError("read inserted sale return id", err)
}

func insertSaleReturnItemsOf(ctx context.Context, transaction *sql.Tx, saleReturn SaleReturn) error {
	for _, item := range saleReturn.Items {
		if err := insertSaleReturnItem(ctx, transaction, saleReturn.ID, item); err != nil {
			return err
		}
	}
	return nil
}

func insertSaleReturnItem(ctx context.Context, transaction *sql.Tx, saleReturnID SaleReturnID, item SaleReturnItem) error {
	result, err := transaction.ExecContext(ctx, insertSaleReturnItemWithinSoldQuantity,
		saleReturnID, item.Quantity, item.UnitPrice, item.SaleItemID, item.Quantity)
	if err != nil {
		return fmt.Errorf("insert sale return item: %w", err)
	}
	return ensureItemWasInserted(result)
}

func ensureItemWasInserted(result sql.Result) error {
	insertedItems, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count inserted sale return items: %w", err)
	}
	if insertedItems == 0 {
		return ErrSaleReturnQuantityInvalid
	}
	return nil
}

func (store *Store) FindRefundTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID shifts.ShiftID) (shifts.RefundTotals, error) {
	var totals shifts.RefundTotals
	err := querier.QueryRowContext(ctx, selectRefundTotalsByShiftID, refundMethodCash, refundMethodCard, refundMethodTransfer, shiftID).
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
		err := rows.Scan(&saleReturn.ID, &saleReturn.ShiftID, &saleReturn.SaleID, &saleReturn.CreatedAt, &saleReturn.Reason,
			&saleReturn.ItemCondition, &saleReturn.RefundMethod, &saleReturn.Total)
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
