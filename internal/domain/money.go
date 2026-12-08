package domain

import "math"

var ErrAmountOutOfRange = DomainError{
	Code:    "AMOUNT_OUT_OF_RANGE",
	Message: "El valor está fuera del rango permitido",
}

const (
	MaxItemQuantity = 9999
	MaxMoneyAmount  = 1_000_000_000
)

func IsValidQuantity(quantity int64) bool {
	return quantity > 0 && quantity <= MaxItemQuantity
}

func IsValidMoneyAmount(amount int64) bool {
	return amount >= 0 && amount <= MaxMoneyAmount
}

func MultiplyMoney(unitPrice int64, quantity int64) (int64, error) {
	if multiplicationOverflows(unitPrice, quantity) {
		return 0, ErrAmountOutOfRange
	}
	return unitPrice * quantity, nil
}

func multiplicationOverflows(unitPrice int64, quantity int64) bool {
	if unitPrice < 0 || quantity < 0 {
		return true
	}
	return quantity != 0 && unitPrice > math.MaxInt64/quantity
}

func AddMoney(augend int64, addend int64) (int64, error) {
	if additionOverflows(augend, addend) {
		return 0, ErrAmountOutOfRange
	}
	return augend + addend, nil
}

func additionOverflows(augend int64, addend int64) bool {
	if addend > 0 {
		return augend > math.MaxInt64-addend
	}
	return augend < math.MinInt64-addend
}
