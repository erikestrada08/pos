package shifts

import "pos/internal/domain"

type RegisterResource struct {
	ID   RegisterID `json:"id"`
	Name string     `json:"name"`
}

type CashierResource struct {
	ID       domain.UserID `json:"id"`
	Name     string        `json:"name"`
	Initials string        `json:"initials"`
}

type ShiftTotalsResource struct {
	Tickets  int64 `json:"tickets"`
	Sales    int64 `json:"sales"`
	Cash     int64 `json:"cash"`
	Card     int64 `json:"card"`
	Transfer int64 `json:"transfer"`
}

type ShiftRefundsResource struct {
	Cash     int64 `json:"cash"`
	Card     int64 `json:"card"`
	Transfer int64 `json:"transfer"`
}

type ShiftResource struct {
	ID           ShiftID              `json:"id"`
	RegisterID   RegisterID           `json:"registerId"`
	RegisterName string               `json:"registerName"`
	Cashier      CashierResource      `json:"cashier"`
	OpenedAt     string               `json:"openedAt"`
	OpeningFloat int64                `json:"openingFloat"`
	SalesGoal    int64                `json:"salesGoal"`
	OpeningNote  string               `json:"openingNote"`
	Totals       ShiftTotalsResource  `json:"totals"`
	Refunds      ShiftRefundsResource `json:"refunds"`
}

type ClosingAuditResource struct {
	ShiftID        ShiftID `json:"shiftId"`
	RegisterName   string  `json:"registerName"`
	ClosedAt       string  `json:"closedAt"`
	CashExpected   int64   `json:"cashExpected"`
	CashCounted    int64   `json:"cashCounted"`
	CashDifference int64   `json:"cashDifference"`
	OpeningFloat   int64   `json:"openingFloat"`
	CashSales      int64   `json:"cashSales"`
	CashIn         int64   `json:"cashIn"`
	CashOut        int64   `json:"cashOut"`
	CashRefunds    int64   `json:"cashRefunds"`
	CardTotal      int64   `json:"cardTotal"`
	TransferTotal  int64   `json:"transferTotal"`
	NextFloat      int64   `json:"nextFloat"`
	CashToDeliver  int64   `json:"cashToDeliver"`
}

type RegisterStatusResource struct {
	Shift                 *ShiftResource        `json:"shift"`
	LastClosing           *ClosingAuditResource `json:"lastClosing"`
	NextShiftID           ShiftID               `json:"nextShiftId"`
	SuggestedOpeningFloat int64                 `json:"suggestedOpeningFloat"`
}

func toRegisterResources(registers []Register) []RegisterResource {
	resources := make([]RegisterResource, 0, len(registers))
	for _, register := range registers {
		resources = append(resources, RegisterResource{ID: register.ID, Name: register.Name})
	}
	return resources
}

func toCashierResource(openedBy User) CashierResource {
	return CashierResource{ID: openedBy.ID, Name: openedBy.FullName, Initials: domain.InitialsOf(openedBy.FullName)}
}

func toShiftResource(shift Shift, activity shiftActivity) ShiftResource {
	return ShiftResource{
		ID:           shift.ID,
		RegisterID:   shift.RegisterID,
		RegisterName: shift.RegisterName,
		Cashier:      toCashierResource(shift.OpenedBy),
		OpenedAt:     shift.OpenedAt,
		OpeningFloat: shift.OpeningFloat,
		SalesGoal:    shift.SalesGoal,
		OpeningNote:  shift.OpeningNote,
		Totals:       ShiftTotalsResource(activity.sales),
		Refunds:      ShiftRefundsResource(activity.refunds),
	}
}

func toClosingAuditResource(shift Shift) ClosingAuditResource {
	activity := shift.closingActivity
	return ClosingAuditResource{
		ShiftID:        shift.ID,
		RegisterName:   shift.RegisterName,
		ClosedAt:       shift.ClosedAt,
		CashExpected:   shift.CashExpected,
		CashCounted:    shift.CashCounted,
		CashDifference: shift.CashDifference,
		OpeningFloat:   shift.OpeningFloat,
		CashSales:      activity.sales.Cash,
		CashIn:         activity.cashMovements.In,
		CashOut:        activity.cashMovements.Out,
		CashRefunds:    activity.refunds.Cash,
		CardTotal:      activity.sales.Card - activity.refunds.Card,
		TransferTotal:  activity.sales.Transfer - activity.refunds.Transfer,
		NextFloat:      shift.NextFloat,
		CashToDeliver:  max(0, shift.CashCounted-shift.NextFloat),
	}
}
