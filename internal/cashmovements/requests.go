package cashmovements

import (
	"strings"
	"unicode/utf8"

	"pos/internal/domain"
)

const maxNoteLength = 280

type StoreCashMovementRequest struct {
	CategoryID CategoryID `json:"categoryId"`
	Amount     int64      `json:"amount"`
	Note       string     `json:"note"`
}

func (request StoreCashMovementRequest) validate() error {
	if request.Amount <= 0 {
		return ErrCashMovementAmountInvalid
	}
	if !domain.IsValidMoneyAmount(request.Amount) {
		return domain.ErrAmountOutOfRange
	}
	if utf8.RuneCountInString(request.trimmedNote()) > maxNoteLength {
		return ErrCashMovementNoteTooLong
	}
	return nil
}

func (request StoreCashMovementRequest) trimmedNote() string {
	return strings.TrimSpace(request.Note)
}
