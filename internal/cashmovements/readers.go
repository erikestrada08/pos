package cashmovements

import (
	"context"

	"pos/internal/database"
	"pos/internal/shifts"
)

type ShiftTotalsReader struct {
	store *Store
}

func NewShiftTotalsReader(store *Store) *ShiftTotalsReader {
	return &ShiftTotalsReader{store: store}
}

func (reader *ShiftTotalsReader) FindCashMovementTotalsByShiftID(ctx context.Context, querier database.Querier, shiftID shifts.ShiftID) (shifts.CashMovementTotals, error) {
	return reader.store.FindCashMovementTotalsByShiftID(ctx, querier, shiftID)
}
