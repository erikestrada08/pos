package cashmovements

import "pos/internal/domain"

var (
	ErrCashMovementAmountInvalid = domain.DomainError{
		Code:    "CASH_MOVEMENT_AMOUNT_INVALID",
		Message: "El monto debe ser mayor a cero",
	}
	ErrCashMovementCategoryNotFound = domain.DomainError{
		Code:    "CASH_MOVEMENT_CATEGORY_NOT_FOUND",
		Message: "Categoría desconocida",
	}
)
