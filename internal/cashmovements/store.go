package cashmovements

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/internal/shifts"
)

const (
	selectActiveCategories = `
		SELECT id, type, name
		FROM cash_movement_category
		WHERE deleted_at IS NULL
		ORDER BY id`

	selectActiveCategoryByID = `
		SELECT id, type, name
		FROM cash_movement_category
		WHERE id = ? AND deleted_at IS NULL`

	selectCashMovementsByShiftID = `
		SELECT cash_movement.id, cash_movement.shift_id, cash_movement.created_at,
			cash_movement_category.id, cash_movement_category.type, cash_movement_category.name,
			cash_movement.amount, COALESCE(cash_movement.note, '')
		FROM cash_movement
		JOIN cash_movement_category ON cash_movement_category.id = cash_movement.category_id
		WHERE cash_movement.shift_id = ?
		ORDER BY cash_movement.created_at, cash_movement.id`

	insertCashMovement = `
		INSERT INTO cash_movement (shift_id, user_id, category_id, created_at, amount, note)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''))`

	selectCashMovementTotalsByShiftID = `
		SELECT
			COALESCE(SUM(CASE WHEN cash_movement_category.type = ? THEN cash_movement.amount END), 0),
			COALESCE(SUM(CASE WHEN cash_movement_category.type = ? THEN cash_movement.amount END), 0)
		FROM cash_movement
		JOIN cash_movement_category ON cash_movement_category.id = cash_movement.category_id
		WHERE cash_movement.shift_id = ?`
)

type Store struct {
	database *sql.DB
}

func NewStore(database *sql.DB) *Store {
	return &Store{database: database}
}

func (store *Store) FindActiveCategories(ctx context.Context) ([]Category, error) {
	rows, err := store.database.QueryContext(ctx, selectActiveCategories)
	if err != nil {
		return nil, fmt.Errorf("find cash movement categories: %w", err)
	}
	defer rows.Close()
	return scanCategories(rows)
}

func (store *Store) FindActiveCategoryByID(ctx context.Context, categoryID CategoryID) (Category, error) {
	var category Category
	err := store.database.QueryRowContext(ctx, selectActiveCategoryByID, categoryID).Scan(&category.ID, &category.Type, &category.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrCashMovementCategoryNotFound
	}
	return category, wrapError("find cash movement category", err)
}

func (store *Store) FindByShiftID(ctx context.Context, shiftID shifts.ShiftID) ([]CashMovement, error) {
	rows, err := store.database.QueryContext(ctx, selectCashMovementsByShiftID, shiftID)
	if err != nil {
		return nil, fmt.Errorf("find cash movements: %w", err)
	}
	defer rows.Close()
	return scanCashMovements(rows)
}

func (store *Store) Insert(ctx context.Context, cashMovement CashMovement) (CashMovement, error) {
	result, err := store.database.ExecContext(ctx, insertCashMovement,
		cashMovement.ShiftID, cashMovement.UserID, cashMovement.Category.ID, cashMovement.CreatedAt, cashMovement.Amount, cashMovement.Note)
	if err != nil {
		return CashMovement{}, fmt.Errorf("insert cash movement: %w", err)
	}
	insertedID, err := result.LastInsertId()
	cashMovement.ID = CashMovementID(insertedID)
	return cashMovement, wrapError("read inserted cash movement id", err)
}

func (store *Store) FindCashMovementTotalsByShiftID(ctx context.Context, shiftID shifts.ShiftID) (shifts.CashMovementTotals, error) {
	var totals shifts.CashMovementTotals
	err := store.database.QueryRowContext(ctx, selectCashMovementTotalsByShiftID, movementTypeIn, movementTypeOut, shiftID).
		Scan(&totals.In, &totals.Out)
	return totals, wrapError("find cash movement totals", err)
}

func scanCategories(rows *sql.Rows) ([]Category, error) {
	categories := []Category{}
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Type, &category.Name); err != nil {
			return nil, fmt.Errorf("scan cash movement category: %w", err)
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func scanCashMovements(rows *sql.Rows) ([]CashMovement, error) {
	cashMovements := []CashMovement{}
	for rows.Next() {
		var cashMovement CashMovement
		err := rows.Scan(&cashMovement.ID, &cashMovement.ShiftID, &cashMovement.CreatedAt,
			&cashMovement.Category.ID, &cashMovement.Category.Type, &cashMovement.Category.Name,
			&cashMovement.Amount, &cashMovement.Note)
		if err != nil {
			return nil, fmt.Errorf("scan cash movement: %w", err)
		}
		cashMovements = append(cashMovements, cashMovement)
	}
	return cashMovements, rows.Err()
}

func wrapError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", action, err)
}
