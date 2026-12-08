package database

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const (
	applicationFolderName = "pos"
	databaseFileName      = "pos.db"
	folderPermissions     = 0o700
	databasePermissions   = 0o600
	rootFolderName        = "."
	driverName            = "sqlite"
	connectionOptions     = "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	maxOpenConnections    = 1
)

func DefaultPath() (string, error) {
	configFolder, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config folder: %w", err)
	}
	applicationFolder := filepath.Join(configFolder, applicationFolderName)
	if err := ensurePrivateFolder(applicationFolder); err != nil {
		return "", err
	}
	return filepath.Join(applicationFolder, databaseFileName), nil
}

func ensurePrivateFolder(folder string) error {
	if err := os.MkdirAll(folder, folderPermissions); err != nil {
		return fmt.Errorf("create application folder: %w", err)
	}
	folderRoot, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("open application folder: %w", err)
	}
	defer folderRoot.Close()
	return wrapError("restrict application folder", folderRoot.Chmod(rootFolderName, folderPermissions))
}

func Open(path string) (*sql.DB, error) {
	if err := ensureDatabaseFileIsPrivate(path); err != nil {
		return nil, err
	}
	database, err := sql.Open(driverName, path+connectionOptions)
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	database.SetMaxOpenConns(maxOpenConnections)
	if err := database.Ping(); err != nil {
		return nil, errors.Join(fmt.Errorf("connect to database %s: %w", path, err), database.Close())
	}
	return database, nil
}

func ensureDatabaseFileIsPrivate(path string) error {
	folderRoot, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("open database folder %s: %w", path, err)
	}
	defer folderRoot.Close()
	return createPrivateFile(folderRoot, filepath.Base(path))
}

func createPrivateFile(folderRoot *os.Root, fileName string) error {
	databaseFile, err := folderRoot.OpenFile(fileName, os.O_CREATE|os.O_RDONLY, databasePermissions)
	if err != nil {
		return fmt.Errorf("create database file %s: %w", fileName, err)
	}
	if err := databaseFile.Close(); err != nil {
		return fmt.Errorf("close database file %s: %w", fileName, err)
	}
	return wrapError("restrict database file", folderRoot.Chmod(fileName, databasePermissions))
}

func wrapError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", action, err)
}
