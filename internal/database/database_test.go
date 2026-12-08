package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

const (
	testDatabaseFileName = "test.db"
	selectForeignKeys    = `PRAGMA foreign_keys`
	countAppliedVersions = `SELECT COUNT(*) FROM schema_migration`
)

func TestOpenEnablesForeignKeys(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), testDatabaseFileName))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()
	var foreignKeysEnabled int
	if err := database.QueryRow(selectForeignKeys).Scan(&foreignKeysEnabled); err != nil {
		t.Fatalf("read pragma: %v", err)
	}
	if foreignKeysEnabled != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeysEnabled)
	}
}

func TestMigrateTwiceAppliesNothingTheSecondTime(t *testing.T) {
	ctx := context.Background()
	database, err := Open(filepath.Join(t.TempDir(), testDatabaseFileName))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()
	if err := Migrate(ctx, database); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	appliedAfterFirstRun := countVersions(t, database)
	if err := Migrate(ctx, database); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if appliedAfterSecondRun := countVersions(t, database); appliedAfterSecondRun != appliedAfterFirstRun {
		t.Fatalf("applied versions changed from %d to %d", appliedAfterFirstRun, appliedAfterSecondRun)
	}
	if appliedAfterFirstRun == 0 {
		t.Fatal("no migration was applied")
	}
}

func countVersions(t *testing.T, database *sql.DB) int {
	t.Helper()
	var appliedVersions int
	if err := database.QueryRow(countAppliedVersions).Scan(&appliedVersions); err != nil {
		t.Fatalf("count versions: %v", err)
	}
	return appliedVersions
}

func TestNewDatabaseStartsWithSeedData(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), testDatabaseFileName))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()
	if err := Migrate(context.Background(), database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	expectedRowsByTable := map[string]int{
		"category": 4, "product": 12, "register": 2, "cash_movement_category": 9,
		"product_suggestion": 19, "shift": 0, "sale": 0, "cash_movement": 0, "sale_return": 0,
		"permission": 6, "session_setting": 1, "role": 0, "user": 0, "role_permission": 0,
	}
	for table, expectedRows := range expectedRowsByTable {
		var rows int
		if err := database.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&rows); err != nil || rows != expectedRows {
			t.Errorf("%s: got %d rows, want %d (%v)", table, rows, expectedRows, err)
		}
	}
}

const countCashierTables = `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'cashier'`

func TestNewDatabaseHasNoCashierTable(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), testDatabaseFileName))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()
	if err := Migrate(context.Background(), database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var cashierTables int
	if err := database.QueryRow(countCashierTables).Scan(&cashierTables); err != nil || cashierTables != 0 {
		t.Fatalf("cashier tables = %d (%v), want 0", cashierTables, err)
	}
}
