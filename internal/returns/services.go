package returns

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"pos/internal/database"
	"pos/internal/domain"
	"pos/internal/sales"
	"pos/internal/shifts"
)

type SaleFinder interface {
	FindRecent(ctx context.Context, limit int) ([]sales.Sale, error)
	FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*sales.Sale, error)
	FindItemsByIDs(ctx context.Context, saleItemIDs []sales.SaleItemID) ([]sales.SaleItem, error)
	FindInvoiceNumbersBySaleIDs(ctx context.Context, saleIDs []sales.SaleID) (map[sales.SaleID]string, error)
}

type OpenShiftFinder interface {
	FindOpenShift(ctx context.Context) (shifts.Shift, error)
}

type ExpectedCashFinder interface {
	FindOpenShiftWithExpectedCash(ctx context.Context, querier database.Querier) (shifts.Shift, int64, error)
}

type ActingUserFinder interface {
	FindActingUserWith(ctx context.Context, permission domain.PermissionCode) (domain.UserID, error)
}

type ReturnReasonService struct{}

type ReturnPolicyService struct{}

type InvoiceService struct {
	ctx   context.Context
	store *Store
	sales SaleFinder
}

type SaleReturnService struct {
	ctx          context.Context
	store        *Store
	sales        SaleFinder
	openShifts   OpenShiftFinder
	expectedCash ExpectedCashFinder
	actingUsers  ActingUserFinder
}

func NewReturnReasonService() *ReturnReasonService {
	return &ReturnReasonService{}
}

func (service *ReturnReasonService) Index() []string {
	return slices.Clone(returnReasons)
}

func NewReturnPolicyService() *ReturnPolicyService {
	return &ReturnPolicyService{}
}

func (service *ReturnPolicyService) Show() ReturnPolicyResource {
	return ReturnPolicyResource{WindowDays: returnWindowDays}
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
	return min(limit, maxRecentInvoices)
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
	returnDeadline, err := returnDeadlineOf(sale.CreatedAt)
	if err != nil {
		return nil, err
	}
	invoice := toInvoiceResource(sale, returnedQuantityBySaleItemID, returnDeadline)
	return &invoice, nil
}

func saleItemIDsOf(items []sales.SaleItem) []sales.SaleItemID {
	saleItemIDs := make([]sales.SaleItemID, 0, len(items))
	for _, item := range items {
		saleItemIDs = append(saleItemIDs, item.ID)
	}
	return saleItemIDs
}

func NewSaleReturnService(store *Store, sales SaleFinder, openShifts OpenShiftFinder, expectedCash ExpectedCashFinder, actingUsers ActingUserFinder) *SaleReturnService {
	return &SaleReturnService{store: store, sales: sales, openShifts: openShifts, expectedCash: expectedCash, actingUsers: actingUsers}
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
	invoiceNumberBySaleID, err := service.sales.FindInvoiceNumbersBySaleIDs(ctx, saleIDsOf(saleReturns))
	if err != nil {
		return nil, err
	}
	return toSaleReturnResources(withInvoiceNumbers(saleReturns, invoiceNumberBySaleID)), nil
}

func saleIDsOf(saleReturns []SaleReturn) []sales.SaleID {
	saleIDs := make([]sales.SaleID, 0, len(saleReturns))
	for _, saleReturn := range saleReturns {
		saleIDs = append(saleIDs, saleReturn.SaleID)
	}
	return saleIDs
}

func withInvoiceNumbers(saleReturns []SaleReturn, invoiceNumberBySaleID map[sales.SaleID]string) []SaleReturn {
	for position, saleReturn := range saleReturns {
		saleReturns[position].InvoiceNumber = invoiceNumberBySaleID[saleReturn.SaleID]
	}
	return saleReturns
}

func (service *SaleReturnService) Store(request StoreSaleReturnRequest) (SaleReturnResource, error) {
	saleReturn, err := service.buildSaleReturn(service.ctx, request)
	if err != nil {
		return SaleReturnResource{}, err
	}
	storedSaleReturn, err := service.recordWithinCashLimit(service.ctx, saleReturn)
	if err != nil {
		return SaleReturnResource{}, err
	}
	return toSaleReturnResource(storedSaleReturn), nil
}

func (service *SaleReturnService) buildSaleReturn(ctx context.Context, request StoreSaleReturnRequest) (SaleReturn, error) {
	actingUserID, err := service.findSaleReturnAuthor(ctx, request)
	if err != nil {
		return SaleReturn{}, err
	}
	merged := request.mergedItems()
	returnable, err := service.findReturnableItems(ctx, merged.saleItemIDs)
	if err != nil {
		return SaleReturn{}, err
	}
	return buildSaleReturnFrom(request, actingUserID, merged, returnable)
}

func (service *SaleReturnService) findSaleReturnAuthor(ctx context.Context, request StoreSaleReturnRequest) (domain.UserID, error) {
	actingUserID, err := service.actingUsers.FindActingUserWith(ctx, domain.PermissionSaleReturnManage)
	if err != nil {
		return 0, err
	}
	return actingUserID, request.validate()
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

func buildSaleReturnFrom(request StoreSaleReturnRequest, actingUserID domain.UserID, merged mergedReturnItems, returnable returnableItems) (SaleReturn, error) {
	items, err := returnable.buildItems(merged)
	if err != nil {
		return SaleReturn{}, err
	}
	soldItem, err := returnable.findSingleSale(merged.saleItemIDs)
	if err != nil {
		return SaleReturn{}, err
	}
	total, err := totalOf(items)
	return SaleReturn{
		SaleID:        soldItem.SaleID,
		UserID:        actingUserID,
		CreatedAt:     domain.CurrentTimestamp(),
		InvoiceNumber: soldItem.InvoiceNumber,
		Reason:        request.Reason,
		ItemCondition: request.ItemCondition,
		RefundMethod:  request.RefundMethod,
		Total:         total,
		Items:         items,
	}, err
}

func (service *SaleReturnService) recordWithinCashLimit(ctx context.Context, saleReturn SaleReturn) (SaleReturn, error) {
	transaction, err := service.store.Begin(ctx)
	if err != nil {
		return SaleReturn{}, err
	}
	defer transaction.Rollback()
	storedSaleReturn, err := service.insertWithinCashLimit(ctx, transaction, saleReturn)
	if err != nil {
		return SaleReturn{}, err
	}
	return storedSaleReturn, transaction.Commit()
}

func (service *SaleReturnService) insertWithinCashLimit(ctx context.Context, transaction *sql.Tx, saleReturn SaleReturn) (SaleReturn, error) {
	openShift, expectedCash, err := service.expectedCash.FindOpenShiftWithExpectedCash(ctx, transaction)
	if err != nil {
		return SaleReturn{}, err
	}
	if saleReturn.exceedsCash(expectedCash) {
		return SaleReturn{}, ErrSaleReturnExceedsCash
	}
	saleReturn.ShiftID = openShift.ID
	return service.store.Insert(ctx, transaction, saleReturn)
}
