package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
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

func TestSeedRequiresTheDevFlag(t *testing.T) {
	for _, arguments := range [][]string{{}, {"-dev=false"}} {
		if err := ensureDevFlag(arguments, io.Discard); !errors.Is(err, errDevFlagRequired) {
			t.Fatalf("arguments %v: got %v, want errDevFlagRequired", arguments, err)
		}
	}
	if err := ensureDevFlag([]string{"-dev"}, io.Discard); err != nil {
		t.Fatalf("-dev: %v", err)
	}
	if err := ensureDevFlag([]string{"-unknown"}, io.Discard); err == nil {
		t.Fatal("an unknown flag was accepted")
	}
}

func TestRunWithoutTheDevFlagWritesNothing(t *testing.T) {
	configDirectory := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDirectory)
	t.Setenv("HOME", configDirectory)
	if err := run(nil); !errors.Is(err, errDevFlagRequired) {
		t.Fatalf("got %v, want errDevFlagRequired", err)
	}
	databasePath, err := database.DefaultPath()
	if err != nil {
		t.Fatalf("default path: %v", err)
	}
	if !strings.HasPrefix(databasePath, configDirectory) {
		t.Fatalf("default path %s is outside the test directory", databasePath)
	}
	if _, err := os.Stat(databasePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the database was created without -dev: %v", err)
	}
}
