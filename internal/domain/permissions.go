package domain

type PermissionCode string

const (
	PermissionSaleCreate         PermissionCode = "sale.create"
	PermissionShiftOpen          PermissionCode = "shift.open"
	PermissionShiftClose         PermissionCode = "shift.close"
	PermissionCashMovementManage PermissionCode = "cash_movement.manage"
	PermissionSaleReturnManage   PermissionCode = "sale_return.manage"
)
