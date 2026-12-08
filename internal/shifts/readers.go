package shifts

import (
	"context"

	"pos/internal/database"
)

type OpenShiftReader struct {
	store *Store
}

type ExpectedCashReader struct {
	store  *Store
	totals TotalsFinders
}

func NewOpenShiftReader(store *Store) *OpenShiftReader {
	return &OpenShiftReader{store: store}
}

func (reader *OpenShiftReader) FindOpenShift(ctx context.Context) (Shift, error) {
	return findRequiredOpenShift(ctx, reader.store, reader.store.Querier())
}

func NewExpectedCashReader(store *Store, totals TotalsFinders) *ExpectedCashReader {
	return &ExpectedCashReader{store: store, totals: totals}
}

func (reader *ExpectedCashReader) FindOpenShiftWithExpectedCash(ctx context.Context, querier database.Querier) (Shift, int64, error) {
	openShift, err := findRequiredOpenShift(ctx, reader.store, querier)
	if err != nil {
		return Shift{}, 0, err
	}
	activity, err := reader.totals.findActivity(ctx, querier, openShift.ID)
	if err != nil {
		return Shift{}, 0, err
	}
	expectedCash, err := activity.expectedCash(openShift.OpeningFloat)
	return openShift, expectedCash, err
}

func findRequiredOpenShift(ctx context.Context, store *Store, querier database.Querier) (Shift, error) {
	openShift, err := store.FindOpenShiftWith(ctx, querier)
	if err != nil {
		return Shift{}, err
	}
	if openShift == nil {
		return Shift{}, ErrRegisterClosed
	}
	return *openShift, nil
}
