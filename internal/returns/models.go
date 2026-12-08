package returns

import (
	"fmt"
	"time"

	"pos/internal/domain"
	"pos/internal/sales"
	"pos/internal/shifts"
)

var (
	returnReasons  = []string{"Producto defectuoso", "Producto vencido", "Error en la venta", "Cliente insatisfecho", "Otro"}
	itemConditions = []string{itemConditionRestock, itemConditionWaste}
	refundMethods  = []string{refundMethodCash, refundMethodCard, refundMethodTransfer, refundMethodExchange}
)

const (
	itemConditionRestock   = "restock"
	itemConditionWaste     = "waste"
	refundMethodCash       = "cash"
	refundMethodCard       = "card"
	refundMethodTransfer   = "transfer"
	refundMethodExchange   = "exchange"
	defaultRecentInvoices  = 5
	maxRecentInvoices      = 50
	returnWindowDays       = 30
	returnWindow           = returnWindowDays * 24 * time.Hour
	timestampLayout        = "2006-01-02T15:04:05.000Z07:00"
	invoiceNumberPrefix    = "FAC"
	invoiceNumberSeparator = "-"
)

type SaleReturnID int64

type SaleReturn struct {
	ID            SaleReturnID
	ShiftID       shifts.ShiftID
	SaleID        sales.SaleID
	UserID        domain.UserID
	CreatedAt     string
	InvoiceNumber string
	Reason        string
	ItemCondition string
	RefundMethod  string
	Total         int64
	Items         []SaleReturnItem
}

type SaleReturnItem struct {
	SaleItemID sales.SaleItemID
	Quantity   int64
	UnitPrice  int64
}

type returnableItems struct {
	soldItemByID                 map[sales.SaleItemID]sales.SaleItem
	returnedQuantityBySaleItemID map[sales.SaleItemID]int64
}

func totalOf(items []SaleReturnItem) (int64, error) {
	total := int64(0)
	for _, item := range items {
		var err error
		if total, err = addSubtotalOf(item, total); err != nil {
			return 0, err
		}
	}
	return ensureTotalIsPositive(total)
}

func addSubtotalOf(item SaleReturnItem, total int64) (int64, error) {
	subtotal, err := domain.MultiplyMoney(item.UnitPrice, item.Quantity)
	if err != nil {
		return 0, err
	}
	return domain.AddMoney(total, subtotal)
}

func ensureTotalIsPositive(total int64) (int64, error) {
	if total <= 0 {
		return 0, ErrSaleReturnTotalInvalid
	}
	return total, nil
}

func (saleReturn SaleReturn) exceedsCash(expectedCash int64) bool {
	return saleReturn.RefundMethod == refundMethodCash && saleReturn.Total > expectedCash
}

func returnDeadlineOf(saleCreatedAt string) (time.Time, error) {
	createdAt, err := time.Parse(timestampLayout, saleCreatedAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse sale date %q: %w", saleCreatedAt, err)
	}
	return createdAt.Add(returnWindow), nil
}

func ensureIsWithinReturnWindow(saleCreatedAt string) error {
	returnDeadline, err := returnDeadlineOf(saleCreatedAt)
	if err != nil {
		return err
	}
	if time.Now().After(returnDeadline) {
		return ErrSaleReturnWindowExpired
	}
	return nil
}

func (returnable returnableItems) buildItems(merged mergedReturnItems) ([]SaleReturnItem, error) {
	items := make([]SaleReturnItem, 0, len(merged.saleItemIDs))
	for _, saleItemID := range merged.saleItemIDs {
		item, err := returnable.buildItem(saleItemID, merged.quantityBySaleItemID[saleItemID])
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (returnable returnableItems) buildItem(saleItemID sales.SaleItemID, quantity int64) (SaleReturnItem, error) {
	soldItem, isFound := returnable.soldItemByID[saleItemID]
	if !isFound || quantity > soldItem.Quantity-returnable.returnedQuantityBySaleItemID[saleItemID] {
		return SaleReturnItem{}, ErrSaleReturnQuantityInvalid
	}
	return SaleReturnItem{SaleItemID: saleItemID, Quantity: quantity, UnitPrice: soldItem.UnitPrice}, nil
}

func (returnable returnableItems) findSingleSale(saleItemIDs []sales.SaleItemID) (sales.SaleItem, error) {
	firstSoldItem := returnable.soldItemByID[saleItemIDs[0]]
	for _, saleItemID := range saleItemIDs {
		if returnable.soldItemByID[saleItemID].SaleID != firstSoldItem.SaleID {
			return sales.SaleItem{}, ErrSaleReturnMixedInvoices
		}
	}
	return firstSoldItem, ensureIsWithinReturnWindow(firstSoldItem.SaleCreatedAt)
}
