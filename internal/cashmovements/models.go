package cashmovements

import (
	"pos/internal/domain"
	"pos/internal/shifts"
)

const (
	movementTypeIn  = "in"
	movementTypeOut = "out"
)

type CategoryID int64

type CashMovementID int64

type Category struct {
	ID   CategoryID
	Type string
	Name string
}

type CashMovement struct {
	ID        CashMovementID
	ShiftID   shifts.ShiftID
	UserID    domain.UserID
	CreatedAt string
	Category  Category
	Amount    int64
	Note      string
}

func (cashMovement CashMovement) exceedsCash(expectedCash int64) bool {
	return cashMovement.Category.Type == movementTypeOut && cashMovement.Amount > expectedCash
}
