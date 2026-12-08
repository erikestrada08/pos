package cashmovements

import "strings"

type StoreCashMovementRequest struct {
	CategoryID CategoryID `json:"categoryId"`
	Amount     int64      `json:"amount"`
	Note       string     `json:"note"`
}

func (request StoreCashMovementRequest) validate() error {
	if request.Amount <= 0 {
		return ErrCashMovementAmountInvalid
	}
	return nil
}

func (request StoreCashMovementRequest) trimmedNote() string {
	return strings.TrimSpace(request.Note)
}
