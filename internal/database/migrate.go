package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var errForeignKeyViolation = errors.New("foreign key violation")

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

	disableForeignKeys = `PRAGMA foreign_keys = OFF`
	enableForeignKeys  = `PRAGMA foreign_keys = ON`
	checkForeignKeys   = `PRAGMA foreign_key_check`
)

type migration struct {
	version    string
	statements string
}

func Migrate(ctx context.Context, database *sql.DB) error {
	connection, err := database.Conn(ctx)
	if err != nil {
		return fmt.Errorf("reserve migration connection: %w", err)
	}
	defer connection.Close()
	pendingMigrations, err := findPendingMigrations(ctx, connection)
	if err != nil {
		return err
	}
	return applyWithoutForeignKeys(ctx, connection, pendingMigrations)
}

func findPendingMigrations(ctx context.Context, connection *sql.Conn) ([]migration, error) {
	isAppliedByVersion, err := findAppliedVersions(ctx, connection)
	if err != nil {
		return nil, err
	}
	migrations, err := readMigrations()
	if err != nil {
		return nil, err
	}
	return withoutAppliedMigrations(migrations, isAppliedByVersion), nil
}

func findAppliedVersions(ctx context.Context, connection *sql.Conn) (map[string]bool, error) {
	if _, err := connection.ExecContext(ctx, createMigrationTable); err != nil {
		return nil, fmt.Errorf("create migration table: %w", err)
	}
	rows, err := connection.QueryContext(ctx, selectAppliedVersions)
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

func applyWithoutForeignKeys(ctx context.Context, connection *sql.Conn, pendingMigrations []migration) error {
	if _, err := connection.ExecContext(ctx, disableForeignKeys); err != nil {
		return fmt.Errorf("disable foreign keys: %w", err)
	}
	return errors.Join(applyMigrations(ctx, connection, pendingMigrations), restoreForeignKeys(ctx, connection))
}

func restoreForeignKeys(ctx context.Context, connection *sql.Conn) error {
	_, err := connection.ExecContext(ctx, enableForeignKeys)
	return wrapError("enable foreign keys", err)
}

func applyMigrations(ctx context.Context, connection *sql.Conn, pendingMigrations []migration) error {
	for _, pendingMigration := range pendingMigrations {
		if err := applyMigration(ctx, connection, pendingMigration); err != nil {
			return err
		}
	}
	return nil
}

func applyMigration(ctx context.Context, connection *sql.Conn, pendingMigration migration) error {
	transaction, err := connection.BeginTx(ctx, nil)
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
	return ensureForeignKeysAreValid(ctx, transaction, pendingMigration.version)
}

func ensureForeignKeysAreValid(ctx context.Context, transaction *sql.Tx, version string) error {
	rows, err := transaction.QueryContext(ctx, checkForeignKeys)
	if err != nil {
		return fmt.Errorf("check foreign keys of migration %s: %w", version, err)
	}
	defer rows.Close()
	if rows.Next() {
		return fmt.Errorf("migration %s: %w", version, errForeignKeyViolation)
	}
	return rows.Err()
}
