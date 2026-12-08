package sales

import (
	"slices"
	"strings"
	"unicode/utf8"

	"pos/internal/catalog"
	"pos/internal/domain"
)

const (
	maxSaleLines       = 200
	maxReferenceLength = 64
)

type SaleItemRequest struct {
	ProductID catalog.ProductID `json:"productId"`
	Quantity  int64             `json:"quantity"`
}

type PaymentsRequest struct {
	Cash     int64 `json:"cash"`
	Card     int64 `json:"card"`
	Transfer int64 `json:"transfer"`
}

type StoreSaleRequest struct {
	Items            []SaleItemRequest `json:"items"`
	PaymentMethod    string            `json:"paymentMethod"`
	Payments         PaymentsRequest   `json:"payments"`
	CashReceived     int64             `json:"cashReceived"`
	PaymentReference string            `json:"paymentReference"`
	TransferPlatform string            `json:"transferPlatform"`
}

type mergedSaleItems struct {
	productIDs          []catalog.ProductID
	quantityByProductID map[catalog.ProductID]int64
}

func (request StoreSaleRequest) validate() error {
	if err := request.validateItems(); err != nil {
		return err
	}
	if err := request.validatePaymentMethod(); err != nil {
		return err
	}
	return request.validateAmounts()
}

func (request StoreSaleRequest) validateItems() error {
	if err := request.validateLineCount(); err != nil {
		return err
	}
	for _, item := range request.Items {
		if item.ProductID <= 0 || !domain.IsValidQuantity(item.Quantity) {
			return ErrSaleItemInvalid
		}
	}
	return request.mergedItems().validateQuantities()
}

func (request StoreSaleRequest) validateLineCount() error {
	if len(request.Items) == 0 {
		return ErrSaleEmpty
	}
	if len(request.Items) > maxSaleLines {
		return ErrSaleItemInvalid
	}
	return nil
}

func (merged mergedSaleItems) validateQuantities() error {
	for _, quantity := range merged.quantityByProductID {
		if !domain.IsValidQuantity(quantity) {
			return ErrSaleItemInvalid
		}
	}
	return nil
}

func (request StoreSaleRequest) validatePaymentMethod() error {
	if !slices.Contains(paymentMethods, request.PaymentMethod) {
		return ErrSalePaymentMethodInvalid
	}
	if request.requiresTransferPlatform() && !slices.Contains(transferPlatforms, request.TransferPlatform) {
		return ErrSaleTransferPlatformInvalid
	}
	return nil
}

func (request StoreSaleRequest) requiresTransferPlatform() bool {
	return request.PaymentMethod == paymentMethodTransfer || request.Payments.Transfer > 0
}

func (request StoreSaleRequest) validateAmounts() error {
	if request.payments().hasNegativeAmount() || request.CashReceived < 0 {
		return ErrSalePaymentInvalid
	}
	if !request.payments().isWithinLimits() || !domain.IsValidMoneyAmount(request.CashReceived) {
		return domain.ErrAmountOutOfRange
	}
	return request.validatePaymentDetails()
}

func (request StoreSaleRequest) validatePaymentDetails() error {
	if !request.usesOnlyItsPaymentMethod() || !request.receivesCashOnlyWhenAllowed() {
		return ErrSalePaymentInvalid
	}
	if utf8.RuneCountInString(request.trimmedReference()) > maxReferenceLength {
		return ErrSalePaymentReferenceTooLong
	}
	return nil
}

func (request StoreSaleRequest) usesOnlyItsPaymentMethod() bool {
	if request.PaymentMethod == paymentMethodMixed {
		return true
	}
	for method, amount := range request.payments().amountByMethod() {
		if amount > 0 && method != request.PaymentMethod {
			return false
		}
	}
	return true
}

func (request StoreSaleRequest) receivesCashOnlyWhenAllowed() bool {
	if !slices.Contains(paymentMethodsThatGiveChange, request.PaymentMethod) {
		return request.CashReceived == 0
	}
	return request.CashReceived >= request.Payments.Cash
}

func (request StoreSaleRequest) changeGiven() int64 {
	return request.CashReceived - request.Payments.Cash
}

func (request StoreSaleRequest) payments() Payments {
	return Payments(request.Payments)
}

func (request StoreSaleRequest) trimmedReference() string {
	return strings.TrimSpace(request.PaymentReference)
}

func (request StoreSaleRequest) transferPlatformForPayments() string {
	if !request.requiresTransferPlatform() {
		return ""
	}
	return request.TransferPlatform
}

func (request StoreSaleRequest) mergedItems() mergedSaleItems {
	merged := mergedSaleItems{quantityByProductID: map[catalog.ProductID]int64{}}
	for _, item := range request.Items {
		if _, isListed := merged.quantityByProductID[item.ProductID]; !isListed {
			merged.productIDs = append(merged.productIDs, item.ProductID)
		}
		merged.quantityByProductID[item.ProductID] += item.Quantity
	}
	return merged
}
