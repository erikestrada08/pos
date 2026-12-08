package returns

import (
	"context"

	"pos/internal/shifts"
)

type ShiftTotalsReader struct {
	store *Store
}

func NewShiftTotalsReader(store *Store) *ShiftTotalsReader {
	return &ShiftTotalsReader{store: store}
}

func (reader *ShiftTotalsReader) FindRefundTotalsByShiftID(ctx context.Context, shiftID shifts.ShiftID) (shifts.RefundTotals, error) {
	return reader.store.FindRefundTotalsByShiftID(ctx, shiftID)
}
