package domain_test

import (
	"testing"

	"pos/internal/database/databasetest"
	"pos/internal/domain"
)

const countPermissionByCode = `SELECT COUNT(*) FROM permission WHERE code = ?`

func TestPermissionCodesExistInTheCatalog(t *testing.T) {
	testDatabase := databasetest.OpenMigrated(t)
	permissionCodes := []domain.PermissionCode{
		domain.PermissionSaleCreate, domain.PermissionShiftOpen, domain.PermissionShiftClose,
		domain.PermissionCashMovementManage, domain.PermissionSaleReturnManage,
	}
	for _, permissionCode := range permissionCodes {
		var matchingPermissions int
		if err := testDatabase.QueryRow(countPermissionByCode, string(permissionCode)).Scan(&matchingPermissions); err != nil || matchingPermissions != 1 {
			t.Errorf("%s: found %d (%v), want 1", permissionCode, matchingPermissions, err)
		}
	}
}
