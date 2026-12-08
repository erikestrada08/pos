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
	ErrDocumentInvalidFormat = domain.DomainError{
		Code:    "AUTH_DOCUMENT_INVALID_FORMAT",
		Message: "La cédula debe tener entre 5 y 15 dígitos",
	}
	ErrTooManyAttempts = domain.DomainError{
		Code:    "AUTH_TOO_MANY_ATTEMPTS",
		Message: "Demasiados intentos, espera 5 minutos",
	}
	ErrDocumentRequired = domain.DomainError{
		Code:    "AUTH_DOCUMENT_REQUIRED",
		Message: "La cédula es obligatoria",
	}
	ErrPermissionDenied = domain.DomainError{
		Code:    "AUTH_PERMISSION_DENIED",
		Message: "No tienes permiso para esta operación",
	}
	ErrSessionRequired = domain.DomainError{
		Code:    "AUTH_SESSION_REQUIRED",
		Message: "La sesión expiró, inicia sesión",
	}
)
