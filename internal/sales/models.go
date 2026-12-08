package sales

import (
	"fmt"

	"pos/internal/catalog"
	"pos/internal/domain"
	"pos/internal/shifts"
)

var (
	paymentMethods               = []string{paymentMethodCash, paymentMethodCard, paymentMethodTransfer, paymentMethodMixed}
	paymentMethodsThatGiveChange = []string{paymentMethodCash, paymentMethodMixed}
	transferPlatforms            = []string{"Nequi", "Daviplata", "Bancolombia", "Otra"}
)

const (
	paymentMethodCash     = "cash"
	paymentMethodCard     = "card"
	paymentMethodTransfer = "transfer"
	paymentMethodMixed    = "mixed"
	defaultCustomerName   = "Consumidor final"
	invoiceNumberLayout   = "FAC-%05d"
)

type SaleID int64

type SaleItemID int64

type Payments struct {
	Cash     int64
	Card     int64
	Transfer int64
}

type Sale struct {
	ID               SaleID
	InvoiceNumber    string
	ShiftID          shifts.ShiftID
	UserID           domain.UserID
	CreatedAt        string
	PaymentMethod    string
	Total            int64
	Payments         Payments
	ChangeGiven      int64
	TransferPlatform string
	PaymentReference string
	CustomerName     string
	Items            []SaleItem
}

type saleAttribution struct {
	shiftID shifts.ShiftID
	userID  domain.UserID
}

type SaleItem struct {
	ID            SaleItemID
	SaleID        SaleID
	InvoiceNumber string
	ProductID     catalog.ProductID
	ProductName   string
	Icon          string
	Tone          string
	UnitPrice     int64
	Quantity      int64
}

func (payments Payments) total() int64 {
	return payments.Cash + payments.Card + payments.Transfer
}

func (payments Payments) amountByMethod() map[string]int64 {
	return map[string]int64{
		paymentMethodCash:     payments.Cash,
		paymentMethodCard:     payments.Card,
		paymentMethodTransfer: payments.Transfer,
	}
}

func (payments Payments) hasNegativeAmount() bool {
	return payments.Cash < 0 || payments.Card < 0 || payments.Transfer < 0
}

func FormatInvoiceNumber(sequence int64) string {
	return fmt.Sprintf(invoiceNumberLayout, sequence)
}

func totalOf(items []SaleItem) int64 {
	total := int64(0)
	for _, item := range items {
		total += item.UnitPrice * item.Quantity
	}
	return total
}
