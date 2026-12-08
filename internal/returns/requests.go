package returns

import (
	"slices"
	"strconv"
	"strings"

	"pos/internal/domain"
	"pos/internal/sales"
)

type SaleReturnItemRequest struct {
	SaleItemID sales.SaleItemID `json:"saleItemId"`
	Quantity   int64            `json:"quantity"`
}

type StoreSaleReturnRequest struct {
	Items         []SaleReturnItemRequest `json:"items"`
	Reason        string                  `json:"reason"`
	ItemCondition string                  `json:"itemCondition"`
	RefundMethod  string                  `json:"refundMethod"`
}

type mergedReturnItems struct {
	saleItemIDs          []sales.SaleItemID
	quantityBySaleItemID map[sales.SaleItemID]int64
}

func (request StoreSaleReturnRequest) validate() error {
	if err := request.validateItems(); err != nil {
		return err
	}
	if !slices.Contains(returnReasons, request.Reason) {
		return ErrSaleReturnReasonInvalid
	}
	return request.validateConditionAndRefund()
}

func (request StoreSaleReturnRequest) validateItems() error {
	if len(request.Items) == 0 {
		return ErrSaleReturnEmpty
	}
	for _, item := range request.Items {
		if item.SaleItemID <= 0 || !domain.IsValidQuantity(item.Quantity) {
			return ErrSaleReturnQuantityInvalid
		}
	}
	return nil
}

func (request StoreSaleReturnRequest) validateConditionAndRefund() error {
	if !slices.Contains(itemConditions, request.ItemCondition) {
		return ErrSaleReturnItemConditionInvalid
	}
	if !slices.Contains(refundMethods, request.RefundMethod) {
		return ErrSaleReturnRefundMethodInvalid
	}
	return nil
}

func (request StoreSaleReturnRequest) mergedItems() mergedReturnItems {
	merged := mergedReturnItems{quantityBySaleItemID: map[sales.SaleItemID]int64{}}
	for _, item := range request.Items {
		if _, isListed := merged.quantityBySaleItemID[item.SaleItemID]; !isListed {
			merged.saleItemIDs = append(merged.saleItemIDs, item.SaleItemID)
		}
		merged.quantityBySaleItemID[item.SaleItemID] += item.Quantity
	}
	return merged
}

func normalizeInvoiceNumber(searchText string) string {
	invoiceNumber := strings.ToUpper(strings.TrimSpace(searchText))
	digits := strings.TrimPrefix(strings.TrimPrefix(invoiceNumber, invoiceNumberPrefix), invoiceNumberSeparator)
	sequence, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || sequence <= 0 {
		return invoiceNumber
	}
	return sales.FormatInvoiceNumber(sequence)
}
