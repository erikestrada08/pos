package databasetest

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"pos/internal/database"
)

const testDatabaseFileName = "test.db"

func OpenMigrated(t *testing.T) *sql.DB {
	t.Helper()
	testDatabase, err := database.Open(filepath.Join(t.TempDir(), testDatabaseFileName))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { closeTestDatabase(t, testDatabase) })
	if err := database.Migrate(context.Background(), testDatabase); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return testDatabase
}

func closeTestDatabase(t *testing.T, testDatabase *sql.DB) {
	if err := testDatabase.Close(); err != nil {
		t.Errorf("close test database: %v", err)
	}
}

func Exec(t *testing.T, testDatabase *sql.DB, statements string) {
	t.Helper()
	if _, err := testDatabase.Exec(statements); err != nil {
		t.Fatalf("exec fixture: %v", err)
	}
}

func ExecExpectingFailure(t *testing.T, testDatabase *sql.DB, statements string) {
	t.Helper()
	if _, err := testDatabase.Exec(statements); err == nil {
		t.Fatalf("expected the statement to fail: %s", statements)
	}
}
