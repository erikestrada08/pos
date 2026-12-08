package sales

import (
	"context"

	"pos/internal/catalog"
	"pos/internal/shifts"
)

type ShiftTotalsReader struct {
	store *Store
}

func NewShiftTotalsReader(store *Store) *ShiftTotalsReader {
	return &ShiftTotalsReader{store: store}
}

func (reader *ShiftTotalsReader) FindSalesTotalsByShiftID(ctx context.Context, shiftID shifts.ShiftID) (shifts.SalesTotals, error) {
	return reader.store.FindSalesTotalsByShiftID(ctx, shiftID)
}

type SaleReader struct {
	store    *Store
	products ProductFinder
}

func NewSaleReader(store *Store, products ProductFinder) *SaleReader {
	return &SaleReader{store: store, products: products}
}

func (reader *SaleReader) FindRecent(ctx context.Context, limit int) ([]Sale, error) {
	return reader.store.FindRecentSales(ctx, limit)
}

func (reader *SaleReader) FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*Sale, error) {
	sale, err := reader.store.FindSaleByInvoiceNumber(ctx, invoiceNumber)
	if err != nil || sale == nil {
		return nil, err
	}
	return reader.withItems(ctx, *sale)
}

func (reader *SaleReader) withItems(ctx context.Context, sale Sale) (*Sale, error) {
	items, err := reader.store.FindSaleItemsBySaleID(ctx, sale.ID)
	if err != nil {
		return nil, err
	}
	sale.Items, err = reader.withProductLooks(ctx, items)
	return &sale, err
}

func (reader *SaleReader) withProductLooks(ctx context.Context, items []SaleItem) ([]SaleItem, error) {
	products, err := reader.products.FindByIDs(ctx, productIDsOf(items))
	if err != nil {
		return nil, err
	}
	productByID := groupProductsByID(products)
	for position, item := range items {
		items[position].Icon = productByID[item.ProductID].Icon
		items[position].Tone = productByID[item.ProductID].Tone
	}
	return items, nil
}

func productIDsOf(items []SaleItem) []catalog.ProductID {
	productIDs := make([]catalog.ProductID, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
	}
	return productIDs
}

func (reader *SaleReader) FindItemsByIDs(ctx context.Context, saleItemIDs []SaleItemID) ([]SaleItem, error) {
	return reader.store.FindSaleItemsByIDs(ctx, saleItemIDs)
}

func (reader *SaleReader) FindInvoiceNumbersBySaleItemIDs(ctx context.Context, saleItemIDs []SaleItemID) (map[SaleItemID]string, error) {
	items, err := reader.store.FindSaleItemsByIDs(ctx, saleItemIDs)
	if err != nil {
		return nil, err
	}
	invoiceNumberBySaleItemID := map[SaleItemID]string{}
	for _, item := range items {
		invoiceNumberBySaleItemID[item.ID] = item.InvoiceNumber
	}
	return invoiceNumberBySaleItemID, nil
}
