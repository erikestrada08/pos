package domain

import "encoding/json"

var ErrInternal = DomainError{
	Code:    "INTERNAL_ERROR",
	Message: "Ocurrió un error, intenta de nuevo",
}

type DomainError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (domainError DomainError) Error() string {
	payload, err := json.Marshal(domainError)
	if err != nil {
		return domainError.Code
	}
	return string(payload)
}
