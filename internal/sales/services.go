package sales

import (
	"context"
	"slices"

	"pos/internal/catalog"
	"pos/internal/domain"
	"pos/internal/shifts"
)

type ProductFinder interface {
	FindByIDs(ctx context.Context, productIDs []catalog.ProductID) ([]catalog.Product, error)
}

type OpenShiftFinder interface {
	FindOpenShift(ctx context.Context) (shifts.Shift, error)
}

type ActingUserFinder interface {
	FindActingUserWith(ctx context.Context, permission domain.PermissionCode) (domain.UserID, error)
}

type InvoiceNumberService struct {
	ctx   context.Context
	store *Store
}

type TransferPlatformService struct{}

type SaleService struct {
	ctx         context.Context
	store       *Store
	products    ProductFinder
	openShifts  OpenShiftFinder
	actingUsers ActingUserFinder
}

func NewInvoiceNumberService(store *Store) *InvoiceNumberService {
	return &InvoiceNumberService{store: store}
}

func (service *InvoiceNumberService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *InvoiceNumberService) Show() (string, error) {
	return service.store.FindNextInvoiceNumber(service.ctx)
}

func NewTransferPlatformService() *TransferPlatformService {
	return &TransferPlatformService{}
}

func (service *TransferPlatformService) Index() []string {
	return slices.Clone(transferPlatforms)
}

func NewSaleService(store *Store, products ProductFinder, openShifts OpenShiftFinder, actingUsers ActingUserFinder) *SaleService {
	return &SaleService{store: store, products: products, openShifts: openShifts, actingUsers: actingUsers}
}

func (service *SaleService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *SaleService) Store(request StoreSaleRequest) (StoredSaleResource, error) {
	if err := request.validate(); err != nil {
		return StoredSaleResource{}, err
	}
	sale, err := service.buildSale(service.ctx, request)
	if err != nil {
		return StoredSaleResource{}, err
	}
	return service.recordSale(service.ctx, sale)
}

func (service *SaleService) buildSale(ctx context.Context, request StoreSaleRequest) (Sale, error) {
	attribution, err := service.findAttribution(ctx)
	if err != nil {
		return Sale{}, err
	}
	items, err := service.priceItems(ctx, request.mergedItems())
	if err != nil {
		return Sale{}, err
	}
	return buildSaleFrom(request, attribution, items)
}

func (service *SaleService) findAttribution(ctx context.Context) (saleAttribution, error) {
	actingUserID, err := service.actingUsers.FindActingUserWith(ctx, domain.PermissionSaleCreate)
	if err != nil {
		return saleAttribution{}, err
	}
	openShift, err := service.openShifts.FindOpenShift(ctx)
	return saleAttribution{shiftID: openShift.ID, userID: actingUserID}, err
}

func (service *SaleService) priceItems(ctx context.Context, merged mergedSaleItems) ([]SaleItem, error) {
	products, err := service.products.FindByIDs(ctx, merged.productIDs)
	if err != nil {
		return nil, err
	}
	return buildSaleItems(merged, products)
}

func buildSaleItems(merged mergedSaleItems, products []catalog.Product) ([]SaleItem, error) {
	productByID := groupProductsByID(products)
	items := make([]SaleItem, 0, len(merged.productIDs))
	for _, productID := range merged.productIDs {
		product, isFound := productByID[productID]
		if !isFound {
			return nil, ErrSaleProductNotFound
		}
		items = append(items, buildSaleItemFrom(product, merged.quantityByProductID[productID]))
	}
	return items, nil
}

func groupProductsByID(products []catalog.Product) map[catalog.ProductID]catalog.Product {
	productByID := map[catalog.ProductID]catalog.Product{}
	for _, product := range products {
		productByID[product.ID] = product
	}
	return productByID
}

func buildSaleItemFrom(product catalog.Product, quantity int64) SaleItem {
	return SaleItem{
		ProductID:   product.ID,
		ProductName: product.Name,
		UnitPrice:   product.Price,
		Quantity:    quantity,
	}
}

func buildSaleFrom(request StoreSaleRequest, attribution saleAttribution, items []SaleItem) (Sale, error) {
	total, err := totalOf(items)
	if err != nil {
		return Sale{}, err
	}
	if request.payments().total() != total {
		return Sale{}, ErrSalePaymentsMismatch
	}
	return Sale{
		ShiftID:          attribution.shiftID,
		UserID:           attribution.userID,
		CreatedAt:        domain.CurrentTimestamp(),
		PaymentMethod:    request.PaymentMethod,
		Total:            total,
		Payments:         request.payments(),
		ChangeGiven:      request.changeGiven(),
		TransferPlatform: request.transferPlatformForPayments(),
		PaymentReference: request.trimmedReference(),
		CustomerName:     defaultCustomerName,
		Items:            items,
	}, nil
}

func (service *SaleService) recordSale(ctx context.Context, sale Sale) (StoredSaleResource, error) {
	storedSale, err := service.store.InsertSale(ctx, sale)
	if err != nil {
		return StoredSaleResource{}, err
	}
	return toStoredSaleResource(storedSale, FormatInvoiceNumber(int64(storedSale.ID)+1)), nil
}
