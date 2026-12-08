package returns

import "pos/internal/domain"

var (
	ErrSaleReturnEmpty = domain.DomainError{
		Code:    "SALE_RETURN_EMPTY",
		Message: "No hay productos seleccionados",
	}
	ErrSaleReturnQuantityInvalid = domain.DomainError{
		Code:    "SALE_RETURN_QUANTITY_INVALID",
		Message: "Cantidad a devolver inválida",
	}
	ErrSaleReturnMixedInvoices = domain.DomainError{
		Code:    "SALE_RETURN_MIXED_INVOICES",
		Message: "Todos los productos deben ser de la misma factura",
	}
	ErrSaleReturnReasonInvalid = domain.DomainError{
		Code:    "SALE_RETURN_REASON_INVALID",
		Message: "Motivo de devolución inválido",
	}
	ErrSaleReturnItemConditionInvalid = domain.DomainError{
		Code:    "SALE_RETURN_ITEM_CONDITION_INVALID",
		Message: "Estado del producto inválido",
	}
	ErrSaleReturnRefundMethodInvalid = domain.DomainError{
		Code:    "SALE_RETURN_REFUND_METHOD_INVALID",
		Message: "Medio de reembolso inválido",
	}
)
