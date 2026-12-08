package catalog

import "context"

type ProductReader struct {
	store *Store
}

func NewProductReader(store *Store) *ProductReader {
	return &ProductReader{store: store}
}

func (reader *ProductReader) FindByIDs(ctx context.Context, productIDs []ProductID) ([]Product, error) {
	return reader.store.FindActiveProductsByIDs(ctx, productIDs)
}
