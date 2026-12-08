package shifts

import (
	"slices"
	"strings"
	"unicode/utf8"

	"pos/internal/domain"
)

var denominations = []int64{100000, 50000, 20000, 10000, 5000, 2000, 1000}

const maxNoteLength = 280

type OpenShiftRequest struct {
	RegisterID   RegisterID `json:"registerId"`
	OpeningFloat int64      `json:"openingFloat"`
	OpeningNote  string     `json:"openingNote"`
}

type CloseShiftRequest struct {
	QuantityByDenomination map[int64]int64 `json:"quantityByDenomination"`
	CoinsCounted           int64           `json:"coinsCounted"`
	NextFloat              int64           `json:"nextFloat"`
}

func (request OpenShiftRequest) validate() error {
	if !domain.IsValidMoneyAmount(request.OpeningFloat) {
		return ErrShiftOpeningFloatInvalid
	}
	if utf8.RuneCountInString(request.trimmedNote()) > maxNoteLength {
		return ErrShiftOpeningNoteTooLong
	}
	return nil
}

func (request OpenShiftRequest) trimmedNote() string {
	return strings.TrimSpace(request.OpeningNote)
}

func (request CloseShiftRequest) validate() error {
	if !domain.IsValidMoneyAmount(request.CoinsCounted) || !domain.IsValidMoneyAmount(request.NextFloat) {
		return ErrShiftCashCountInvalid
	}
	for denomination, quantity := range request.QuantityByDenomination {
		if !isValidCountedQuantity(quantity) || !slices.Contains(denominations, denomination) {
			return ErrShiftCashCountInvalid
		}
	}
	return nil
}

func isValidCountedQuantity(quantity int64) bool {
	return quantity == 0 || domain.IsValidQuantity(quantity)
}

func (request CloseShiftRequest) cashCountLines() []CashCountLine {
	lines := make([]CashCountLine, 0, len(denominations))
	for _, denomination := range denominations {
		lines = append(lines, CashCountLine{Denomination: denomination, Quantity: request.QuantityByDenomination[denomination]})
	}
	return lines
}

func (request CloseShiftRequest) cashCounted() (int64, error) {
	cashCounted := request.CoinsCounted
	for _, line := range request.cashCountLines() {
		var err error
		if cashCounted, err = addLineValueOf(line, cashCounted); err != nil {
			return 0, err
		}
	}
	return cashCounted, nil
}

func addLineValueOf(line CashCountLine, cashCounted int64) (int64, error) {
	lineValue, err := domain.MultiplyMoney(line.Denomination, line.Quantity)
	if err != nil {
		return 0, err
	}
	return domain.AddMoney(cashCounted, lineValue)
}
