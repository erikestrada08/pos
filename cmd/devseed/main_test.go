package main

import (
	"context"
	"path/filepath"
	"testing"

	"pos/internal/database"
)

const (
	testDatabaseFileName = "devseed.db"
	countSeededRows      = `
		SELECT
			(SELECT COUNT(*) FROM role WHERE name = 'Cajero jefe'),
			(SELECT COUNT(*) FROM user WHERE document_number = '1000000001'),
			(SELECT COUNT(*) FROM role_permission WHERE role_id = 1)`
)

func TestSeedingTwiceLeavesOneRoleWithAllPermissionsAndOneUser(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), testDatabaseFileName)
	sqliteDatabase, err := database.Open(databasePath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer closeDatabase(sqliteDatabase)
	for range 2 {
		if err := seed(context.Background(), sqliteDatabase, databasePath); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	var roles, users, rolePermissions int
	if err := sqliteDatabase.QueryRow(countSeededRows).Scan(&roles, &users, &rolePermissions); err != nil {
		t.Fatalf("count: %v", err)
	}
	if roles != 1 || users != 1 || rolePermissions != 6 {
		t.Fatalf("roles %d, users %d, role permissions %d", roles, users, rolePermissions)
	}
}
