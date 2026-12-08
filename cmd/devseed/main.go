package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"

	"pos/internal/database"
)

//go:embed dev_seed.sql
var devSeedStatements string

const (
	failureExitCode = 1
	successMessage  = "Semilla de desarrollo aplicada en %s: rol «Cajero jefe» y usuario 1000000001 / PIN 1234\n"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(failureExitCode)
	}
}

func run() error {
	databasePath, err := database.DefaultPath()
	if err != nil {
		return err
	}
	sqliteDatabase, err := database.Open(databasePath)
	if err != nil {
		return err
	}
	defer closeDatabase(sqliteDatabase)
	return seed(context.Background(), sqliteDatabase, databasePath)
}

func seed(ctx context.Context, sqliteDatabase *sql.DB, databasePath string) error {
	if err := database.Migrate(ctx, sqliteDatabase); err != nil {
		return err
	}
	if _, err := sqliteDatabase.ExecContext(ctx, devSeedStatements); err != nil {
		return fmt.Errorf("apply dev seed: %w", err)
	}
	fmt.Printf(successMessage, databasePath)
	return nil
}

func closeDatabase(sqliteDatabase *sql.DB) {
	if err := sqliteDatabase.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "Error closing database:", err)
	}
}
