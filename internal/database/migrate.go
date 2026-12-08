package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const (
	migrationsFolder = "migrations"

	createMigrationTable = `
		CREATE TABLE IF NOT EXISTS schema_migration (
			version    TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
		)`

	selectAppliedVersions = `
		SELECT version
		FROM schema_migration`

	insertAppliedVersion = `
		INSERT INTO schema_migration (version)
		VALUES (?)`
)

type migration struct {
	version    string
	statements string
}

func Migrate(ctx context.Context, database *sql.DB) error {
	pendingMigrations, err := findPendingMigrations(ctx, database)
	if err != nil {
		return err
	}
	for _, pendingMigration := range pendingMigrations {
		if err := applyMigration(ctx, database, pendingMigration); err != nil {
			return err
		}
	}
	return nil
}

func findPendingMigrations(ctx context.Context, database *sql.DB) ([]migration, error) {
	isAppliedByVersion, err := findAppliedVersions(ctx, database)
	if err != nil {
		return nil, err
	}
	migrations, err := readMigrations()
	if err != nil {
		return nil, err
	}
	return withoutAppliedMigrations(migrations, isAppliedByVersion), nil
}

func findAppliedVersions(ctx context.Context, database *sql.DB) (map[string]bool, error) {
	if _, err := database.ExecContext(ctx, createMigrationTable); err != nil {
		return nil, fmt.Errorf("create migration table: %w", err)
	}
	rows, err := database.QueryContext(ctx, selectAppliedVersions)
	if err != nil {
		return nil, fmt.Errorf("find applied migrations: %w", err)
	}
	defer rows.Close()
	return scanAppliedVersions(rows)
}

func scanAppliedVersions(rows *sql.Rows) (map[string]bool, error) {
	isAppliedByVersion := map[string]bool{}
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan applied migration: %w", err)
		}
		isAppliedByVersion[version] = true
	}
	return isAppliedByVersion, rows.Err()
}

func readMigrations() ([]migration, error) {
	fileNames, err := fs.Glob(migrationFiles, path.Join(migrationsFolder, "*.sql"))
	if err != nil {
		return nil, fmt.Errorf("list migration files: %w", err)
	}
	sort.Strings(fileNames)
	migrations := make([]migration, 0, len(fileNames))
	for _, fileName := range fileNames {
		statements, err := migrationFiles.ReadFile(fileName)
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", fileName, err)
		}
		migrations = append(migrations, migration{version: path.Base(fileName), statements: string(statements)})
	}
	return migrations, nil
}

func withoutAppliedMigrations(migrations []migration, isAppliedByVersion map[string]bool) []migration {
	pendingMigrations := []migration{}
	for _, candidate := range migrations {
		if isAppliedByVersion[candidate.version] {
			continue
		}
		pendingMigrations = append(pendingMigrations, candidate)
	}
	return pendingMigrations
}

func applyMigration(ctx context.Context, database *sql.DB, pendingMigration migration) error {
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", pendingMigration.version, err)
	}
	defer transaction.Rollback()
	if err := runMigrationStatements(ctx, transaction, pendingMigration); err != nil {
		return err
	}
	return transaction.Commit()
}

func runMigrationStatements(ctx context.Context, transaction *sql.Tx, pendingMigration migration) error {
	if _, err := transaction.ExecContext(ctx, pendingMigration.statements); err != nil {
		return fmt.Errorf("apply migration %s: %w", pendingMigration.version, err)
	}
	if _, err := transaction.ExecContext(ctx, insertAppliedVersion, pendingMigration.version); err != nil {
		return fmt.Errorf("record migration %s: %w", pendingMigration.version, err)
	}
	return nil
}
