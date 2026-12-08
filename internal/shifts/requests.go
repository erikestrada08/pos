package shifts

import (
	"slices"
	"strings"
)

var denominations = []int64{100000, 50000, 20000, 10000, 5000, 2000, 1000}

type OpenShiftRequest struct {
	RegisterID   RegisterID `json:"registerId"`
	OpeningFloat int64      `json:"openingFloat"`
	OpeningNote  string     `json:"openingNote"`
}

func (request OpenShiftRequest) validate() error {
	if request.OpeningFloat < 0 {
		return ErrShiftOpeningFloatInvalid
	}
	return nil
}

func (request OpenShiftRequest) trimmedNote() string {
	return strings.TrimSpace(request.OpeningNote)
}

type CloseShiftRequest struct {
	QuantityByDenomination map[int64]int64 `json:"quantityByDenomination"`
	CoinsCounted           int64           `json:"coinsCounted"`
	NextFloat              int64           `json:"nextFloat"`
}

func (request CloseShiftRequest) validate() error {
	if request.CoinsCounted < 0 || request.NextFloat < 0 {
		return ErrShiftCashCountInvalid
	}
	for denomination, quantity := range request.QuantityByDenomination {
		if quantity < 0 || !slices.Contains(denominations, denomination) {
			return ErrShiftCashCountInvalid
		}
	}
	return nil
}

func (request CloseShiftRequest) cashCountLines() []CashCountLine {
	lines := make([]CashCountLine, 0, len(denominations))
	for _, denomination := range denominations {
		lines = append(lines, CashCountLine{Denomination: denomination, Quantity: request.QuantityByDenomination[denomination]})
	}
	return lines
}

func (request CloseShiftRequest) cashCounted() int64 {
	cashCounted := request.CoinsCounted
	for _, line := range request.cashCountLines() {
		cashCounted += line.Denomination * line.Quantity
	}
	return cashCounted
}
