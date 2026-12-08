package cashmovements

import "pos/internal/domain"

var (
	ErrCashMovementAmountInvalid = domain.DomainError{
		Code:    "CASH_MOVEMENT_AMOUNT_INVALID",
		Message: "El monto debe ser mayor a cero",
	}
	ErrCashMovementNoteTooLong = domain.DomainError{
		Code:    "CASH_MOVEMENT_NOTE_TOO_LONG",
		Message: "La nota no puede pasar de 280 caracteres",
	}
	ErrCashMovementExceedsCash = domain.DomainError{
		Code:    "CASH_MOVEMENT_EXCEEDS_CASH",
		Message: "El egreso supera el efectivo en caja",
	}
	ErrCashMovementCategoryNotFound = domain.DomainError{
		Code:    "CASH_MOVEMENT_CATEGORY_NOT_FOUND",
		Message: "Categoría desconocida",
	}
)
