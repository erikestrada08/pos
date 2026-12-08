package shifts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/internal/database"
	"pos/internal/domain"
)

const (
	cashCountColumnCount = 3

	selectActiveRegisters = `
		SELECT id, name
		FROM register
		WHERE deleted_at IS NULL
		ORDER BY name`

	countActiveRegistersByID = `
		SELECT COUNT(*)
		FROM register
		WHERE id = ? AND deleted_at IS NULL`

	selectShiftColumns = `
		SELECT shift.id, shift.register_id, register.name, user.id, user.full_name,
			shift.opened_at, shift.opening_float, shift.sales_goal, COALESCE(shift.opening_note, '')`

	fromShiftWithRegisterAndOpener = `
		FROM shift
		JOIN register ON register.id = shift.register_id
		JOIN user ON user.id = shift.opened_by_user_id
		WHERE shift.status = ?`

	selectOpenShift = selectShiftColumns + fromShiftWithRegisterAndOpener + `
		ORDER BY shift.id
		LIMIT 1`

	selectLastClosedShift = selectShiftColumns + `,
			shift.closed_at, shift.coins_counted, shift.cash_counted, shift.cash_expected,
			shift.cash_difference, shift.next_float, COALESCE(shift.closed_by_user_id, 0),
			COALESCE(shift.sales_tickets, 0), COALESCE(shift.sales_total, 0), COALESCE(shift.cash_sales, 0),
			COALESCE(shift.card_sales, 0), COALESCE(shift.transfer_sales, 0), COALESCE(shift.cash_in, 0),
			COALESCE(shift.cash_out, 0), COALESCE(shift.cash_refunds, 0), COALESCE(shift.card_refunds, 0),
			COALESCE(shift.transfer_refunds, 0)` + fromShiftWithRegisterAndOpener + `
		ORDER BY shift.closed_at DESC, shift.id DESC
		LIMIT 1`

	selectLastShiftID = `
		SELECT COALESCE(MAX(id), 0)
		FROM shift`

	insertOpenShiftWhenNoneIsOpen = `
		INSERT INTO shift (register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal, opening_note)
		SELECT ?, ?, ?, ?, ?, ?, NULLIF(?, '')
		WHERE NOT EXISTS (SELECT 1 FROM shift WHERE status = ?)`

	updateShiftAsClosed = `
		UPDATE shift
		SET status = ?, closed_at = ?, closed_by_user_id = ?, updated_at = ?
		WHERE id = ? AND status = ?`

	updateShiftClosingAudit = `
		UPDATE shift
		SET coins_counted = ?, cash_counted = ?, cash_expected = ?, cash_difference = ?, next_float = ?,
			sales_tickets = ?, sales_total = ?, cash_sales = ?, card_sales = ?, transfer_sales = ?,
			cash_in = ?, cash_out = ?, cash_refunds = ?, card_refunds = ?, transfer_refunds = ?
		WHERE id = ?`

	insertCashCountLines = `
		INSERT INTO shift_cash_count (shift_id, denomination, quantity)
		VALUES %s`
)

type Store struct {
	database *sql.DB
}

func NewStore(database *sql.DB) *Store {
	return &Store{database: database}
}

func (store *Store) Querier() database.Querier {
	return store.database
}

func (store *Store) Begin(ctx context.Context) (*sql.Tx, error) {
	transaction, err := store.database.BeginTx(ctx, nil)
	return transaction, wrapError("begin transaction", err)
}

func (store *Store) FindActiveRegisters(ctx context.Context) ([]Register, error) {
	rows, err := store.database.QueryContext(ctx, selectActiveRegisters)
	if err != nil {
		return nil, fmt.Errorf("find active registers: %w", err)
	}
	defer rows.Close()
	return scanRegisters(rows)
}

func (store *Store) ExistsActiveRegisterByID(ctx context.Context, registerID RegisterID) (bool, error) {
	var matchingRegisters int
	err := store.database.QueryRowContext(ctx, countActiveRegistersByID, registerID).Scan(&matchingRegisters)
	if err != nil {
		return false, fmt.Errorf("count registers by id: %w", err)
	}
	return matchingRegisters > 0, nil
}

func (store *Store) FindOpenShift(ctx context.Context) (*Shift, error) {
	return store.FindOpenShiftWith(ctx, store.database)
}

func (store *Store) FindOpenShiftWith(ctx context.Context, querier database.Querier) (*Shift, error) {
	var shift Shift
	err := querier.QueryRowContext(ctx, selectOpenShift, statusOpen).Scan(shiftDestinations(&shift)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &shift, wrapError("find open shift", err)
}

func (store *Store) FindLastClosedShift(ctx context.Context) (*Shift, error) {
	var shift Shift
	err := store.database.QueryRowContext(ctx, selectLastClosedShift, statusClosed).Scan(closedShiftDestinations(&shift)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &shift, wrapError("find last closed shift", err)
}

func (store *Store) FindLastShiftID(ctx context.Context) (ShiftID, error) {
	var lastShiftID ShiftID
	err := store.database.QueryRowContext(ctx, selectLastShiftID).Scan(&lastShiftID)
	return lastShiftID, wrapError("find last shift id", err)
}

func (store *Store) InsertOpenShift(ctx context.Context, shift Shift) error {
	result, err := store.database.ExecContext(ctx, insertOpenShiftWhenNoneIsOpen,
		shift.RegisterID, shift.OpenedBy.ID, statusOpen, shift.OpenedAt, shift.OpeningFloat, shift.SalesGoal, shift.OpeningNote, statusOpen)
	if err != nil {
		return fmt.Errorf("insert open shift: %w", err)
	}
	return ensureOneShiftWasOpened(result)
}

func ensureOneShiftWasOpened(result sql.Result) error {
	openedShifts, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count opened shifts: %w", err)
	}
	if openedShifts == 0 {
		return ErrShiftAlreadyOpen
	}
	return nil
}

func (store *Store) MarkOpenShiftClosed(ctx context.Context, transaction *sql.Tx, closedByUserID domain.UserID, closedAt string) (Shift, error) {
	shiftToClose, err := store.findShiftToClose(ctx, transaction)
	if err != nil {
		return Shift{}, err
	}
	shiftToClose.ClosedAt = closedAt
	shiftToClose.ClosedByUserID = closedByUserID
	return shiftToClose, markShiftAsClosed(ctx, transaction, shiftToClose)
}

func (store *Store) findShiftToClose(ctx context.Context, querier database.Querier) (Shift, error) {
	openShift, err := store.FindOpenShiftWith(ctx, querier)
	if err != nil {
		return Shift{}, err
	}
	if openShift == nil {
		return Shift{}, ErrShiftAlreadyClosed
	}
	return *openShift, nil
}

func markShiftAsClosed(ctx context.Context, transaction *sql.Tx, shift Shift) error {
	result, err := transaction.ExecContext(ctx, updateShiftAsClosed,
		statusClosed, shift.ClosedAt, shift.ClosedByUserID, shift.ClosedAt, shift.ID, statusOpen)
	if err != nil {
		return fmt.Errorf("update shift as closed: %w", err)
	}
	return ensureOneShiftWasClosed(result)
}

func ensureOneShiftWasClosed(result sql.Result) error {
	closedShifts, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count closed shifts: %w", err)
	}
	if closedShifts != 1 {
		return ErrShiftAlreadyClosed
	}
	return nil
}

func (store *Store) SaveClosingAudit(ctx context.Context, transaction *sql.Tx, shift Shift, cashCountLines []CashCountLine) error {
	if _, err := transaction.ExecContext(ctx, updateShiftClosingAudit, closingAuditArguments(shift)...); err != nil {
		return fmt.Errorf("save closing audit: %w", err)
	}
	query := fmt.Sprintf(insertCashCountLines, database.ValueGroups(len(cashCountLines), cashCountColumnCount))
	_, err := transaction.ExecContext(ctx, query, cashCountArguments(shift.ID, cashCountLines)...)
	return wrapError("insert cash count", err)
}

func closingAuditArguments(shift Shift) []any {
	activity := shift.closingActivity
	return []any{
		shift.CoinsCounted, shift.CashCounted, shift.CashExpected, shift.CashDifference, shift.NextFloat,
		activity.sales.Tickets, activity.sales.Sales, activity.sales.Cash, activity.sales.Card, activity.sales.Transfer,
		activity.cashMovements.In, activity.cashMovements.Out, activity.refunds.Cash, activity.refunds.Card, activity.refunds.Transfer,
		shift.ID,
	}
}

func cashCountArguments(shiftID ShiftID, cashCountLines []CashCountLine) []any {
	arguments := make([]any, 0, len(cashCountLines)*cashCountColumnCount)
	for _, line := range cashCountLines {
		arguments = append(arguments, shiftID, line.Denomination, line.Quantity)
	}
	return arguments
}

func shiftDestinations(shift *Shift) []any {
	return []any{
		&shift.ID, &shift.RegisterID, &shift.RegisterName, &shift.OpenedBy.ID, &shift.OpenedBy.FullName,
		&shift.OpenedAt, &shift.OpeningFloat, &shift.SalesGoal, &shift.OpeningNote,
	}
}

func closedShiftDestinations(shift *Shift) []any {
	activity := &shift.closingActivity
	return append(shiftDestinations(shift),
		&shift.ClosedAt, &shift.CoinsCounted, &shift.CashCounted, &shift.CashExpected, &shift.CashDifference, &shift.NextFloat,
		&shift.ClosedByUserID,
		&activity.sales.Tickets, &activity.sales.Sales, &activity.sales.Cash, &activity.sales.Card, &activity.sales.Transfer,
		&activity.cashMovements.In, &activity.cashMovements.Out, &activity.refunds.Cash, &activity.refunds.Card, &activity.refunds.Transfer)
}

func scanRegisters(rows *sql.Rows) ([]Register, error) {
	registers := []Register{}
	for rows.Next() {
		var register Register
		if err := rows.Scan(&register.ID, &register.Name); err != nil {
			return nil, fmt.Errorf("scan register: %w", err)
		}
		registers = append(registers, register)
	}
	return registers, rows.Err()
}

func wrapError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", action, err)
}
