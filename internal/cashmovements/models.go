package cashmovements

import (
	"pos/internal/domain"
	"pos/internal/shifts"
)

type CategoryID int64

type CashMovementID int64

const (
	movementTypeIn  = "in"
	movementTypeOut = "out"
)

type Category struct {
	ID   CategoryID
	Type string
	Name string
}

type cashMovementAttribution struct {
	shiftID shifts.ShiftID
	userID  domain.UserID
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
