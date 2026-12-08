package auth

import (
	"regexp"
	"strings"
)

var (
	pinFormat      = regexp.MustCompile(`^[0-9]{4}$`)
	documentFormat = regexp.MustCompile(`^[0-9]{5,15}$`)
)

type StoreSessionRequest struct {
	DocumentNumber string `json:"documentNumber"`
	Pin            string `json:"pin"`
}

func (request StoreSessionRequest) validate() error {
	if request.trimmedDocumentNumber() == "" {
		return ErrDocumentRequired
	}
	if !documentFormat.MatchString(request.trimmedDocumentNumber()) {
		return ErrDocumentInvalidFormat
	}
	if !pinFormat.MatchString(request.Pin) {
		return ErrPinInvalidFormat
	}
	return nil
}

func (request StoreSessionRequest) trimmedDocumentNumber() string {
	return strings.TrimSpace(request.DocumentNumber)
}
