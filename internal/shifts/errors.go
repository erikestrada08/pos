package shifts

import "pos/internal/domain"

var (
	ErrRegisterClosed = domain.DomainError{
		Code:    "REGISTER_CLOSED",
		Message: "La caja está cerrada",
	}
	ErrRegisterNotFound = domain.DomainError{
		Code:    "REGISTER_NOT_FOUND",
		Message: "Caja desconocida",
	}
	ErrShiftAlreadyOpen = domain.DomainError{
		Code:    "SHIFT_ALREADY_OPEN",
		Message: "Ya hay un turno abierto",
	}
	ErrShiftAlreadyClosed = domain.DomainError{
		Code:    "SHIFT_ALREADY_CLOSED",
		Message: "La caja ya está cerrada",
	}
	ErrShiftOpeningFloatInvalid = domain.DomainError{
		Code:    "SHIFT_OPENING_FLOAT_INVALID",
		Message: "Base inválida",
	}
	ErrShiftOpeningNoteTooLong = domain.DomainError{
		Code:    "SHIFT_OPENING_NOTE_TOO_LONG",
		Message: "La nota no puede pasar de 280 caracteres",
	}
	ErrShiftCashCountInvalid = domain.DomainError{
		Code:    "SHIFT_CASH_COUNT_INVALID",
		Message: "El conteo de caja no es válido",
	}
)
