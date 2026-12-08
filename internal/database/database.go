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
	folderPermissions     = 0o755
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
	if err := os.MkdirAll(applicationFolder, folderPermissions); err != nil {
		return "", fmt.Errorf("create application folder: %w", err)
	}
	return filepath.Join(applicationFolder, databaseFileName), nil
}

func Open(path string) (*sql.DB, error) {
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
