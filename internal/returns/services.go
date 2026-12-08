package returns

import (
	"context"
	"errors"
	"slices"

	"pos/internal/domain"
	"pos/internal/sales"
	"pos/internal/shifts"
)

type SaleFinder interface {
	FindRecent(ctx context.Context, limit int) ([]sales.Sale, error)
	FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*sales.Sale, error)
	FindItemsByIDs(ctx context.Context, saleItemIDs []sales.SaleItemID) ([]sales.SaleItem, error)
	FindInvoiceNumbersBySaleItemIDs(ctx context.Context, saleItemIDs []sales.SaleItemID) (map[sales.SaleItemID]string, error)
}

type OpenShiftFinder interface {
	FindOpenShift(ctx context.Context) (shifts.Shift, error)
}

type ActingUserFinder interface {
	FindActingUserID(ctx context.Context) (domain.UserID, error)
}

type ReturnReasonService struct{}

func NewReturnReasonService() *ReturnReasonService {
	return &ReturnReasonService{}
}

func (service *ReturnReasonService) Index() []string {
	return slices.Clone(returnReasons)
}

type InvoiceService struct {
	ctx   context.Context
	store *Store
	sales SaleFinder
}

func NewInvoiceService(store *Store, sales SaleFinder) *InvoiceService {
	return &InvoiceService{store: store, sales: sales}
}

func (service *InvoiceService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *InvoiceService) Index(limit int) ([]RecentInvoiceResource, error) {
	recentSales, err := service.sales.FindRecent(service.ctx, recentInvoiceLimitFrom(limit))
	if err != nil {
		return nil, err
	}
	return toRecentInvoiceResources(recentSales), nil
}

func recentInvoiceLimitFrom(limit int) int {
	if limit <= 0 {
		return defaultRecentInvoices
	}
	return limit
}

func (service *InvoiceService) Show(searchText string) (*InvoiceResource, error) {
	sale, err := service.sales.FindByInvoiceNumber(service.ctx, normalizeInvoiceNumber(searchText))
	if err != nil || sale == nil {
		return nil, err
	}
	return service.withReturnedQuantities(service.ctx, *sale)
}

func (service *InvoiceService) withReturnedQuantities(ctx context.Context, sale sales.Sale) (*InvoiceResource, error) {
	returnedQuantityBySaleItemID, err := service.store.FindReturnedQuantitiesBySaleItemIDs(ctx, saleItemIDsOf(sale.Items))
	if err != nil {
		return nil, err
	}
	invoice := toInvoiceResource(sale, returnedQuantityBySaleItemID)
	return &invoice, nil
}

func saleItemIDsOf(items []sales.SaleItem) []sales.SaleItemID {
	saleItemIDs := make([]sales.SaleItemID, 0, len(items))
	for _, item := range items {
		saleItemIDs = append(saleItemIDs, item.ID)
	}
	return saleItemIDs
}

type SaleReturnService struct {
	ctx         context.Context
	store       *Store
	sales       SaleFinder
	openShifts  OpenShiftFinder
	actingUsers ActingUserFinder
}

func NewSaleReturnService(store *Store, sales SaleFinder, openShifts OpenShiftFinder, actingUsers ActingUserFinder) *SaleReturnService {
	return &SaleReturnService{store: store, sales: sales, openShifts: openShifts, actingUsers: actingUsers}
}

func (service *SaleReturnService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *SaleReturnService) Index() ([]SaleReturnResource, error) {
	openShift, err := service.openShifts.FindOpenShift(service.ctx)
	if errors.Is(err, shifts.ErrRegisterClosed) {
		return []SaleReturnResource{}, nil
	}
	if err != nil {
		return nil, err
	}
	return service.listSaleReturnsOf(service.ctx, openShift.ID)
}

func (service *SaleReturnService) listSaleReturnsOf(ctx context.Context, shiftID shifts.ShiftID) ([]SaleReturnResource, error) {
	saleReturns, err := service.store.FindByShiftID(ctx, shiftID)
	if err != nil {
		return nil, err
	}
	invoiceNumberBySaleItemID, err := service.sales.FindInvoiceNumbersBySaleItemIDs(ctx, firstSaleItemIDsOf(saleReturns))
	if err != nil {
		return nil, err
	}
	return toSaleReturnResources(withInvoiceNumbers(saleReturns, invoiceNumberBySaleItemID)), nil
}

func firstSaleItemIDsOf(saleReturns []SaleReturn) []sales.SaleItemID {
	saleItemIDs := make([]sales.SaleItemID, 0, len(saleReturns))
	for _, saleReturn := range saleReturns {
		saleItemIDs = append(saleItemIDs, saleReturn.firstSaleItemID)
	}
	return saleItemIDs
}

func withInvoiceNumbers(saleReturns []SaleReturn, invoiceNumberBySaleItemID map[sales.SaleItemID]string) []SaleReturn {
	for position, saleReturn := range saleReturns {
		saleReturns[position].InvoiceNumber = invoiceNumberBySaleItemID[saleReturn.firstSaleItemID]
	}
	return saleReturns
}

func (service *SaleReturnService) Store(request StoreSaleReturnRequest) (SaleReturnResource, error) {
	if err := request.validate(); err != nil {
		return SaleReturnResource{}, err
	}
	saleReturn, err := service.buildSaleReturn(service.ctx, request)
	if err != nil {
		return SaleReturnResource{}, err
	}
	return service.recordSaleReturn(service.ctx, saleReturn)
}

func (service *SaleReturnService) buildSaleReturn(ctx context.Context, request StoreSaleReturnRequest) (SaleReturn, error) {
	attribution, err := service.findAttribution(ctx)
	if err != nil {
		return SaleReturn{}, err
	}
	merged := request.mergedItems()
	returnable, err := service.findReturnableItems(ctx, merged.saleItemIDs)
	if err != nil {
		return SaleReturn{}, err
	}
	return buildSaleReturnFrom(request, attribution, merged, returnable)
}

func (service *SaleReturnService) findAttribution(ctx context.Context) (saleReturnAttribution, error) {
	actingUserID, err := service.actingUsers.FindActingUserID(ctx)
	if err != nil {
		return saleReturnAttribution{}, err
	}
	openShift, err := service.openShifts.FindOpenShift(ctx)
	return saleReturnAttribution{shiftID: openShift.ID, userID: actingUserID}, err
}

func (service *SaleReturnService) findReturnableItems(ctx context.Context, saleItemIDs []sales.SaleItemID) (returnableItems, error) {
	soldItems, err := service.sales.FindItemsByIDs(ctx, saleItemIDs)
	if err != nil {
		return returnableItems{}, err
	}
	returnedQuantityBySaleItemID, err := service.store.FindReturnedQuantitiesBySaleItemIDs(ctx, saleItemIDs)
	return returnableItems{soldItemByID: groupSoldItemsByID(soldItems), returnedQuantityBySaleItemID: returnedQuantityBySaleItemID}, err
}

func groupSoldItemsByID(soldItems []sales.SaleItem) map[sales.SaleItemID]sales.SaleItem {
	soldItemByID := map[sales.SaleItemID]sales.SaleItem{}
	for _, soldItem := range soldItems {
		soldItemByID[soldItem.ID] = soldItem
	}
	return soldItemByID
}

func buildSaleReturnFrom(request StoreSaleReturnRequest, attribution saleReturnAttribution, merged mergedReturnItems, returnable returnableItems) (SaleReturn, error) {
	items, err := returnable.buildItems(merged)
	if err != nil {
		return SaleReturn{}, err
	}
	invoiceNumber, err := returnable.singleInvoiceNumber(merged.saleItemIDs)
	return SaleReturn{
		ShiftID:       attribution.shiftID,
		UserID:        attribution.userID,
		CreatedAt:     domain.CurrentTimestamp(),
		InvoiceNumber: invoiceNumber,
		Reason:        request.Reason,
		ItemCondition: request.ItemCondition,
		RefundMethod:  request.RefundMethod,
		Total:         totalOf(items),
		Items:         items,
	}, err
}

func (service *SaleReturnService) recordSaleReturn(ctx context.Context, saleReturn SaleReturn) (SaleReturnResource, error) {
	storedSaleReturn, err := service.store.Insert(ctx, saleReturn)
	if err != nil {
		return SaleReturnResource{}, err
	}
	return toSaleReturnResource(storedSaleReturn), nil
}
