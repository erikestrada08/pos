package auth

import (
	"regexp"
	"strings"
)

var pinFormat = regexp.MustCompile(`^[0-9]{4}$`)

type StoreSessionRequest struct {
	DocumentNumber string `json:"documentNumber"`
	Pin            string `json:"pin"`
}

func (request StoreSessionRequest) validate() error {
	if request.trimmedDocumentNumber() == "" {
		return ErrDocumentRequired
	}
	if !pinFormat.MatchString(request.Pin) {
		return ErrPinInvalidFormat
	}
	return nil
}

func (request StoreSessionRequest) trimmedDocumentNumber() string {
	return strings.TrimSpace(request.DocumentNumber)
}
