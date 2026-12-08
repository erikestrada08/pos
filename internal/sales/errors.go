package sales

import "pos/internal/domain"

var (
	ErrSaleEmpty = domain.DomainError{
		Code:    "SALE_EMPTY",
		Message: "La venta no tiene productos",
	}
	ErrSaleItemInvalid = domain.DomainError{
		Code:    "SALE_ITEM_INVALID",
		Message: "Producto o cantidad inválidos",
	}
	ErrSaleProductNotFound = domain.DomainError{
		Code:    "SALE_PRODUCT_NOT_FOUND",
		Message: "Producto desconocido",
	}
	ErrSalePaymentMethodInvalid = domain.DomainError{
		Code:    "SALE_PAYMENT_METHOD_INVALID",
		Message: "Medio de pago inválido",
	}
	ErrSaleTransferPlatformInvalid = domain.DomainError{
		Code:    "SALE_TRANSFER_PLATFORM_INVALID",
		Message: "Plataforma de transferencia inválida",
	}
	ErrSalePaymentInvalid = domain.DomainError{
		Code:    "SALE_PAYMENT_INVALID",
		Message: "Los montos del pago no son válidos para el medio elegido",
	}
	ErrSalePaymentReferenceTooLong = domain.DomainError{
		Code:    "SALE_PAYMENT_REFERENCE_TOO_LONG",
		Message: "La referencia de pago es demasiado larga",
	}
	ErrSalePaymentsMismatch = domain.DomainError{
		Code:    "SALE_PAYMENTS_MISMATCH",
		Message: "Los pagos no cuadran con el total",
	}
)
