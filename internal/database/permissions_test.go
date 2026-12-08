package database

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

const (
	openFilePermissions   = 0o644
	openFolderPermissions = 0o755
)

func TestOpenCreatesAPrivateDatabaseFile(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), testDatabaseFileName)
	database, err := Open(databasePath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()
	expectPermissions(t, databasePath, databasePermissions)
}

func TestOpenRestrictsAnExistingDatabaseFile(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), testDatabaseFileName)
	if err := os.WriteFile(databasePath, nil, openFilePermissions); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.Chmod(databasePath, openFilePermissions); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	database, err := Open(databasePath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()
	expectPermissions(t, databasePath, databasePermissions)
}

func TestEnsurePrivateFolderRestrictsAnExistingFolder(t *testing.T) {
	applicationFolder := filepath.Join(t.TempDir(), applicationFolderName)
	if err := os.Mkdir(applicationFolder, openFolderPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := ensurePrivateFolder(applicationFolder); err != nil {
		t.Fatalf("ensure private folder: %v", err)
	}
	expectPermissions(t, applicationFolder, folderPermissions)
}

func expectPermissions(t *testing.T, path string, expectedPermissions fs.FileMode) {
	t.Helper()
	information, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if permissions := information.Mode().Perm(); permissions != expectedPermissions {
		t.Fatalf("%s permissions = %o, want %o", path, permissions, expectedPermissions)
	}
}
