package database

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

const (
	lastVersionBeforeHardening = "0007_auth.sql"

	dataBeforeHardening = `
		INSERT INTO role (id, name) VALUES (1, 'Rol prueba');
		INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES (1, 1, '1000000001', 'Juan Pérez', 'hash');
		INSERT INTO shift (id, register_id, opened_by_user_id, closed_by_user_id, status, opened_at, opening_float, sales_goal, closed_at)
		VALUES (1, 1, 1, 1, 'closed', '2026-12-01T08:00:00.000Z', 200000, 0, '2026-12-01T18:00:00.000Z');
		INSERT INTO sale (id, invoice_number, shift_id, user_id, payment_method, total, cash_amount)
		VALUES (1, 'FAC-00001', 1, 1, 'cash', 24000, 24000), (2, 'FAC-00002', 1, 1, 'card', 18000, 0);
		UPDATE sale SET card_amount = 18000 WHERE id = 2;
		INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity)
		VALUES (1, 1, 1, 'Salsa BBQ 1000g', 12000, 2), (2, 2, 4, 'Envase desechable x50', 18000, 1);
		INSERT INTO cash_movement (shift_id, category_id, user_id, amount) VALUES (1, 1, 1, 50000), (1, 5, 1, 45000);
		INSERT INTO sale_return (id, shift_id, user_id, reason, item_condition, refund_method, total)
		VALUES (1, 1, 1, 'Otro', 'waste', 'cash', 12000), (2, 1, 1, 'Otro', 'restock', 'card', 18000);
		INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price)
		VALUES (1, 1, 1, 12000), (2, 2, 1, 18000);`

	brokenForeignKeyMigration = `
		INSERT INTO product (id, category_id, barcode, name, short_name, price, icon, tone)
		VALUES (999, 999, 'X999', 'Sin categoría', 'Sin categoría', 1000, 'box', 'sky');`

	selectForeignKeysPragma = `PRAGMA foreign_keys`
	countProductsWithID999  = `SELECT COUNT(*) FROM product WHERE id = 999`
	countSaleReturnItems    = `SELECT COUNT(*) FROM sale_return_item`
	selectSaleIDByReturnID  = `SELECT sale_id FROM sale_return WHERE id = ?`
	selectClosedShiftTotals = `
		SELECT sales_tickets, sales_total, cash_sales, card_sales, transfer_sales,
			cash_in, cash_out, cash_refunds, card_refunds, transfer_refunds
		FROM shift WHERE id = 1`
)

func openUnmigrated(t *testing.T) *sql.DB {
	t.Helper()
	database, err := Open(filepath.Join(t.TempDir(), testDatabaseFileName))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func applyTestMigrations(t *testing.T, database *sql.DB, migrations []migration) error {
	t.Helper()
	ctx := context.Background()
	connection, err := database.Conn(ctx)
	if err != nil {
		t.Fatalf("connection: %v", err)
	}
	defer connection.Close()
	if _, err := findAppliedVersions(ctx, connection); err != nil {
		t.Fatalf("migration table: %v", err)
	}
	return applyWithoutForeignKeys(ctx, connection, migrations)
}

func migrationsUpTo(t *testing.T, lastVersion string) []migration {
	t.Helper()
	migrations, err := readMigrations()
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	selectedMigrations := []migration{}
	for _, candidate := range migrations {
		if candidate.version > lastVersion {
			continue
		}
		selectedMigrations = append(selectedMigrations, candidate)
	}
	return selectedMigrations
}

func expectForeignKeysEnabled(t *testing.T, database *sql.DB) {
	t.Helper()
	var foreignKeysEnabled int
	if err := database.QueryRow(selectForeignKeysPragma).Scan(&foreignKeysEnabled); err != nil || foreignKeysEnabled != 1 {
		t.Fatalf("foreign_keys = %d (%v), want 1", foreignKeysEnabled, err)
	}
}

func TestMigrateLeavesForeignKeysEnabled(t *testing.T) {
	database := openUnmigrated(t)
	if err := Migrate(context.Background(), database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	expectForeignKeysEnabled(t, database)
}

func TestMigrationThatBreaksAForeignKeyIsRolledBack(t *testing.T) {
	database := openUnmigrated(t)
	if err := Migrate(context.Background(), database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	err := applyTestMigrations(t, database, []migration{{version: "9999_broken.sql", statements: brokenForeignKeyMigration}})
	if !errors.Is(err, errForeignKeyViolation) {
		t.Fatalf("got %v, want a foreign key violation", err)
	}
	var brokenProducts int
	if err := database.QueryRow(countProductsWithID999).Scan(&brokenProducts); err != nil || brokenProducts != 0 {
		t.Fatalf("broken products = %d (%v), want 0", brokenProducts, err)
	}
	expectForeignKeysEnabled(t, database)
}

func TestHardeningMigrationKeepsReturnsAndFillsClosedShiftTotals(t *testing.T) {
	database := openUnmigrated(t)
	if err := applyTestMigrations(t, database, migrationsUpTo(t, lastVersionBeforeHardening)); err != nil {
		t.Fatalf("migrate up to 0007: %v", err)
	}
	if _, err := database.Exec(dataBeforeHardening); err != nil {
		t.Fatalf("insert data: %v", err)
	}
	if err := Migrate(context.Background(), database); err != nil {
		t.Fatalf("migrate 0008: %v", err)
	}
	expectReturnsKept(t, database)
	expectClosedShiftTotals(t, database)
	expectForeignKeysEnabled(t, database)
}

func expectReturnsKept(t *testing.T, database *sql.DB) {
	t.Helper()
	var returnItems int
	if err := database.QueryRow(countSaleReturnItems).Scan(&returnItems); err != nil || returnItems != 2 {
		t.Fatalf("sale return items = %d (%v), want 2", returnItems, err)
	}
	expectedSaleIDByReturnID := map[int64]int64{1: 1, 2: 2}
	for returnID, expectedSaleID := range expectedSaleIDByReturnID {
		var saleID int64
		if err := database.QueryRow(selectSaleIDByReturnID, returnID).Scan(&saleID); err != nil || saleID != expectedSaleID {
			t.Errorf("return %d sale_id = %d (%v), want %d", returnID, saleID, err, expectedSaleID)
		}
	}
}

func expectClosedShiftTotals(t *testing.T, database *sql.DB) {
	t.Helper()
	totals := make([]int64, 10)
	destinations := make([]any, 0, len(totals))
	for position := range totals {
		destinations = append(destinations, &totals[position])
	}
	if err := database.QueryRow(selectClosedShiftTotals).Scan(destinations...); err != nil {
		t.Fatalf("closed shift totals: %v", err)
	}
	expectedTotals := []int64{2, 42000, 24000, 18000, 0, 50000, 45000, 12000, 18000, 0}
	for position, expectedTotal := range expectedTotals {
		if totals[position] != expectedTotal {
			t.Errorf("total %d = %d, want %d", position, totals[position], expectedTotal)
		}
	}
}
