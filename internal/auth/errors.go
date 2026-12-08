package auth

import "pos/internal/domain"

var (
	ErrInvalidCredentials = domain.DomainError{
		Code:    "AUTH_INVALID_CREDENTIALS",
		Message: "Cédula o PIN incorrectos",
	}
	ErrPinInvalidFormat = domain.DomainError{
		Code:    "AUTH_PIN_INVALID_FORMAT",
		Message: "El PIN debe tener 4 dígitos",
	}
	ErrDocumentRequired = domain.DomainError{
		Code:    "AUTH_DOCUMENT_REQUIRED",
		Message: "La cédula es obligatoria",
	}
	ErrSessionRequired = domain.DomainError{
		Code:    "AUTH_SESSION_REQUIRED",
		Message: "La sesión expiró, inicia sesión",
	}
)
