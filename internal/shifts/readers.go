package shifts

import "context"

type OpenShiftReader struct {
	store *Store
}

func NewOpenShiftReader(store *Store) *OpenShiftReader {
	return &OpenShiftReader{store: store}
}

func (reader *OpenShiftReader) FindOpenShift(ctx context.Context) (Shift, error) {
	openShift, err := reader.store.FindOpenShift(ctx)
	if err != nil {
		return Shift{}, err
	}
	if openShift == nil {
		return Shift{}, ErrRegisterClosed
	}
	return *openShift, nil
}
