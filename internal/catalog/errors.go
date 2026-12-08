package catalog

import "pos/internal/domain"

var ErrProductSuggestionCartInvalid = domain.DomainError{
	Code:    "PRODUCT_SUGGESTION_CART_INVALID",
	Message: "El carrito tiene productos inválidos",
}
