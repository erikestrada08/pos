package returns

import (
	"pos/internal/domain"
	"pos/internal/sales"
	"pos/internal/shifts"
)

type SaleReturnID int64

const (
	itemConditionRestock   = "restock"
	itemConditionWaste     = "waste"
	refundMethodCash       = "cash"
	refundMethodCard       = "card"
	refundMethodTransfer   = "transfer"
	defaultRecentInvoices  = 5
	invoiceNumberPrefix    = "FAC"
	invoiceNumberSeparator = "-"
)

var (
	returnReasons  = []string{"Producto defectuoso", "Producto vencido", "Error en la venta", "Cliente insatisfecho", "Otro"}
	itemConditions = []string{itemConditionRestock, itemConditionWaste}
	refundMethods  = []string{refundMethodCash, refundMethodCard, refundMethodTransfer}
)

type SaleReturn struct {
	ID              SaleReturnID
	ShiftID         shifts.ShiftID
	UserID          domain.UserID
	CreatedAt       string
	InvoiceNumber   string
	Reason          string
	ItemCondition   string
	RefundMethod    string
	Total           int64
	Items           []SaleReturnItem
	firstSaleItemID sales.SaleItemID
}

type saleReturnAttribution struct {
	shiftID shifts.ShiftID
	userID  domain.UserID
}

type SaleReturnItem struct {
	SaleItemID sales.SaleItemID
	Quantity   int64
	UnitPrice  int64
}

func totalOf(items []SaleReturnItem) int64 {
	total := int64(0)
	for _, item := range items {
		total += item.UnitPrice * item.Quantity
	}
	return total
}

type returnableItems struct {
	soldItemByID                 map[sales.SaleItemID]sales.SaleItem
	returnedQuantityBySaleItemID map[sales.SaleItemID]int64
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

func (returnable returnableItems) singleInvoiceNumber(saleItemIDs []sales.SaleItemID) (string, error) {
	firstInvoiceNumber := returnable.soldItemByID[saleItemIDs[0]].InvoiceNumber
	for _, saleItemID := range saleItemIDs {
		if returnable.soldItemByID[saleItemID].InvoiceNumber != firstInvoiceNumber {
			return "", ErrSaleReturnMixedInvoices
		}
	}
	return firstInvoiceNumber, nil
}
