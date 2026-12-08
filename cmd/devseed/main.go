package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"pos/internal/database"
)

//go:embed dev_seed.sql
var devSeedStatements string

var errDevFlagRequired = errors.New("la semilla de desarrollo crea un usuario con PIN conocido; ejecútala con -dev solo en desarrollo")

const (
	failureExitCode = 1
	commandName     = "devseed"
	devFlagName     = "dev"
	devFlagUsage    = "confirma que la base es de desarrollo"
	successMessage  = "Semilla de desarrollo aplicada en %s: rol «Cajero jefe» y usuario 1000000001 / PIN 1234\n"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(failureExitCode)
	}
}

func run(arguments []string) error {
	if err := ensureDevFlag(arguments, os.Stderr); err != nil {
		return err
	}
	databasePath, err := database.DefaultPath()
	if err != nil {
		return err
	}
	return seedDatabaseAt(databasePath)
}

func ensureDevFlag(arguments []string, output io.Writer) error {
	flags := flag.NewFlagSet(commandName, flag.ContinueOnError)
	flags.SetOutput(output)
	isDevelopment := flags.Bool(devFlagName, false, devFlagUsage)
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if !*isDevelopment {
		return errDevFlagRequired
	}
	return nil
}

func seedDatabaseAt(databasePath string) error {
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
