package returns

import (
	"time"

	"pos/internal/catalog"
	"pos/internal/sales"
)

type ReturnPolicyResource struct {
	WindowDays int `json:"windowDays"`
}

type RecentInvoiceResource struct {
	InvoiceNumber string `json:"invoiceNumber"`
	CreatedAt     string `json:"createdAt"`
}

type InvoiceItemResource struct {
	ID               sales.SaleItemID  `json:"id"`
	ProductID        catalog.ProductID `json:"productId"`
	ProductName      string            `json:"productName"`
	Icon             string            `json:"icon"`
	Tone             string            `json:"tone"`
	UnitPrice        int64             `json:"unitPrice"`
	Quantity         int64             `json:"quantity"`
	ReturnedQuantity int64             `json:"returnedQuantity"`
}

type InvoiceResource struct {
	ID               sales.SaleID          `json:"id"`
	InvoiceNumber    string                `json:"invoiceNumber"`
	CreatedAt        string                `json:"createdAt"`
	PaymentMethod    string                `json:"paymentMethod"`
	CustomerName     string                `json:"customerName"`
	PaymentReference string                `json:"paymentReference"`
	TransferPlatform string                `json:"transferPlatform"`
	Items            []InvoiceItemResource `json:"items"`
	Total            int64                 `json:"total"`
	ReturnDeadline   string                `json:"returnDeadline"`
	IsReturnable     bool                  `json:"isReturnable"`
}

type SaleReturnResource struct {
	ID            SaleReturnID `json:"id"`
	CreatedAt     string       `json:"createdAt"`
	InvoiceNumber string       `json:"invoiceNumber"`
	Total         int64        `json:"total"`
	Reason        string       `json:"reason"`
	ItemCondition string       `json:"itemCondition"`
	RefundMethod  string       `json:"refundMethod"`
}

func toRecentInvoiceResources(recentSales []sales.Sale) []RecentInvoiceResource {
	resources := make([]RecentInvoiceResource, 0, len(recentSales))
	for _, sale := range recentSales {
		resources = append(resources, RecentInvoiceResource{InvoiceNumber: sale.InvoiceNumber, CreatedAt: sale.CreatedAt})
	}
	return resources
}

func toInvoiceResource(sale sales.Sale, returnedQuantityBySaleItemID map[sales.SaleItemID]int64, returnDeadline time.Time) InvoiceResource {
	return InvoiceResource{
		ID:               sale.ID,
		InvoiceNumber:    sale.InvoiceNumber,
		CreatedAt:        sale.CreatedAt,
		PaymentMethod:    sale.PaymentMethod,
		CustomerName:     sale.CustomerName,
		PaymentReference: sale.PaymentReference,
		TransferPlatform: sale.TransferPlatform,
		Items:            toInvoiceItemResources(sale.Items, returnedQuantityBySaleItemID),
		Total:            sale.Total,
		ReturnDeadline:   returnDeadline.UTC().Format(timestampLayout),
		IsReturnable:     !time.Now().After(returnDeadline),
	}
}

func toInvoiceItemResources(items []sales.SaleItem, returnedQuantityBySaleItemID map[sales.SaleItemID]int64) []InvoiceItemResource {
	resources := make([]InvoiceItemResource, 0, len(items))
	for _, item := range items {
		resources = append(resources, InvoiceItemResource{
			ID:               item.ID,
			ProductID:        item.ProductID,
			ProductName:      item.ProductName,
			Icon:             item.Icon,
			Tone:             item.Tone,
			UnitPrice:        item.UnitPrice,
			Quantity:         item.Quantity,
			ReturnedQuantity: returnedQuantityBySaleItemID[item.ID],
		})
	}
	return resources
}

func toSaleReturnResource(saleReturn SaleReturn) SaleReturnResource {
	return SaleReturnResource{
		ID:            saleReturn.ID,
		CreatedAt:     saleReturn.CreatedAt,
		InvoiceNumber: saleReturn.InvoiceNumber,
		Total:         saleReturn.Total,
		Reason:        saleReturn.Reason,
		ItemCondition: saleReturn.ItemCondition,
		RefundMethod:  saleReturn.RefundMethod,
	}
}

func toSaleReturnResources(saleReturns []SaleReturn) []SaleReturnResource {
	resources := make([]SaleReturnResource, 0, len(saleReturns))
	for _, saleReturn := range saleReturns {
		resources = append(resources, toSaleReturnResource(saleReturn))
	}
	return resources
}
