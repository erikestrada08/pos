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
	ErrSaleReturnWindowExpired = domain.DomainError{
		Code:    "SALE_RETURN_WINDOW_EXPIRED",
		Message: "La factura superó el plazo de devolución de 30 días",
	}
	ErrSaleReturnTotalInvalid = domain.DomainError{
		Code:    "SALE_RETURN_TOTAL_INVALID",
		Message: "El total de la devolución debe ser mayor a cero",
	}
	ErrSaleReturnExceedsCash = domain.DomainError{
		Code:    "SALE_RETURN_EXCEEDS_CASH",
		Message: "El reembolso supera el efectivo en caja",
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
