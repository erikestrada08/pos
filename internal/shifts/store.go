package shifts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/internal/database"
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
			shift.cash_difference, shift.next_float, COALESCE(shift.closed_by_user_id, 0)` + fromShiftWithRegisterAndOpener + `
		ORDER BY shift.closed_at DESC, shift.id DESC
		LIMIT 1`

	selectLastShiftID = `
		SELECT COALESCE(MAX(id), 0)
		FROM shift`

	insertOpenShift = `
		INSERT INTO shift (register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal, opening_note)
		VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''))`

	updateShiftAsClosed = `
		UPDATE shift
		SET status = ?, closed_at = ?, coins_counted = ?, cash_counted = ?, cash_expected = ?,
			cash_difference = ?, next_float = ?, closed_by_user_id = ?, updated_at = ?
		WHERE id = ? AND status = ?`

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
	var shift Shift
	err := store.database.QueryRowContext(ctx, selectOpenShift, statusOpen).Scan(shiftDestinations(&shift)...)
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
	_, err := store.database.ExecContext(ctx, insertOpenShift,
		shift.RegisterID, shift.OpenedBy.ID, statusOpen, shift.OpenedAt, shift.OpeningFloat, shift.SalesGoal, shift.OpeningNote)
	return wrapError("insert open shift", err)
}

func (store *Store) CloseShift(ctx context.Context, shift Shift, cashCountLines []CashCountLine) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin close shift: %w", err)
	}
	defer transaction.Rollback()
	if err := closeShiftWithin(ctx, transaction, shift, cashCountLines); err != nil {
		return err
	}
	return wrapError("commit close shift", transaction.Commit())
}

func closeShiftWithin(ctx context.Context, transaction *sql.Tx, shift Shift, cashCountLines []CashCountLine) error {
	if err := markShiftAsClosed(ctx, transaction, shift); err != nil {
		return err
	}
	query := fmt.Sprintf(insertCashCountLines, database.ValueGroups(len(cashCountLines), cashCountColumnCount))
	_, err := transaction.ExecContext(ctx, query, cashCountArguments(shift.ID, cashCountLines)...)
	return wrapError("insert cash count", err)
}

func markShiftAsClosed(ctx context.Context, transaction *sql.Tx, shift Shift) error {
	result, err := transaction.ExecContext(ctx, updateShiftAsClosed,
		statusClosed, shift.ClosedAt, shift.CoinsCounted, shift.CashCounted, shift.CashExpected,
		shift.CashDifference, shift.NextFloat, shift.ClosedByUserID, shift.ClosedAt, shift.ID, statusOpen)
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
	return append(shiftDestinations(shift),
		&shift.ClosedAt, &shift.CoinsCounted, &shift.CashCounted, &shift.CashExpected, &shift.CashDifference, &shift.NextFloat,
		&shift.ClosedByUserID)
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
