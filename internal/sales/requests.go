package sales

import (
	"slices"
	"strings"

	"pos/internal/catalog"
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
	ChangeGiven      int64             `json:"changeGiven"`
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
	if len(request.Items) == 0 {
		return ErrSaleEmpty
	}
	for _, item := range request.Items {
		if item.ProductID <= 0 || item.Quantity <= 0 {
			return ErrSaleItemInvalid
		}
	}
	return nil
}

func (request StoreSaleRequest) validatePaymentMethod() error {
	if !slices.Contains(paymentMethods, request.PaymentMethod) {
		return ErrSalePaymentMethodInvalid
	}
	if request.PaymentMethod == paymentMethodTransfer && !slices.Contains(transferPlatforms, request.TransferPlatform) {
		return ErrSaleTransferPlatformInvalid
	}
	return nil
}

func (request StoreSaleRequest) validateAmounts() error {
	if request.payments().hasNegativeAmount() || request.ChangeGiven < 0 {
		return ErrSalePaymentInvalid
	}
	if !request.usesOnlyItsPaymentMethod() || !request.givesChangeOnlyWithCash() {
		return ErrSalePaymentInvalid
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

func (request StoreSaleRequest) givesChangeOnlyWithCash() bool {
	return request.ChangeGiven == 0 || slices.Contains(paymentMethodsThatGiveChange, request.PaymentMethod)
}

func (request StoreSaleRequest) payments() Payments {
	return Payments(request.Payments)
}

func (request StoreSaleRequest) trimmedReference() string {
	return strings.TrimSpace(request.PaymentReference)
}

func (request StoreSaleRequest) transferPlatformForMethod() string {
	if request.PaymentMethod != paymentMethodTransfer {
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
