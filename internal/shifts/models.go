package shifts

import "pos/internal/domain"

type RegisterID int64

type ShiftID int64

const (
	statusOpen   = "open"
	statusClosed = "closed"
)

type Register struct {
	ID   RegisterID
	Name string
}

type User struct {
	ID       domain.UserID
	FullName string
}

type Shift struct {
	ID             ShiftID
	RegisterID     RegisterID
	RegisterName   string
	OpenedBy       User
	ClosedByUserID domain.UserID
	OpenedAt       string
	OpeningFloat   int64
	SalesGoal      int64
	OpeningNote    string
	ClosedAt       string
	CoinsCounted   int64
	CashCounted    int64
	CashExpected   int64
	CashDifference int64
	NextFloat      int64
}

type CashCountLine struct {
	Denomination int64
	Quantity     int64
}

type SalesTotals struct {
	Tickets  int64
	Sales    int64
	Cash     int64
	Card     int64
	Transfer int64
}

type CashMovementTotals struct {
	In  int64
	Out int64
}

type RefundTotals struct {
	Cash     int64
	Card     int64
	Transfer int64
}

type shiftActivity struct {
	sales         SalesTotals
	cashMovements CashMovementTotals
	refunds       RefundTotals
}

func (activity shiftActivity) expectedCash(openingFloat int64) int64 {
	cashAdded := activity.sales.Cash + activity.cashMovements.In
	cashRemoved := activity.cashMovements.Out + activity.refunds.Cash
	return openingFloat + cashAdded - cashRemoved
}
