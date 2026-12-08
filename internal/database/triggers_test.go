package database

import (
	"context"
	"strings"
	"testing"
)

const triggerFixtures = `
	INSERT INTO role (id, name) VALUES (1, 'Rol prueba');
	INSERT INTO user (id, role_id, document_number, full_name, pin_hash) VALUES (1, 1, '1000000001', 'Juan Pérez', 'hash');
	INSERT INTO shift (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal)
	VALUES (1, 1, 1, 'open', '2026-12-01T08:00:00.000Z', 200000, 0);
	INSERT INTO sale (id, invoice_number, shift_id, user_id, payment_method, total, cash_amount)
	VALUES (1, 'FAC-00001', 1, 1, 'cash', 24000, 24000);
	INSERT INTO sale_item (id, sale_id, product_id, product_name, unit_price, quantity)
	VALUES (1, 1, 1, 'Salsa BBQ 1000g', 12000, 2);
	INSERT INTO sale_return (id, shift_id, sale_id, user_id, reason, item_condition, refund_method, total)
	VALUES (1, 1, 1, 1, 'Otro', 'waste', 'cash', 24000);
	INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price) VALUES (1, 1, 2, 12000);`

func TestTriggersAbortOutOfRangeInserts(t *testing.T) {
	database := openUnmigrated(t)
	if err := Migrate(context.Background(), database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := database.Exec(triggerFixtures); err != nil {
		t.Fatalf("fixtures: %v", err)
	}
	expectedCodeByStatement := map[string]string{
		`INSERT INTO sale_item (sale_id, product_id, product_name, unit_price, quantity) VALUES (1, 1, 'Salsa', 12000, 10000)`:                                     "SALE_ITEM_QUANTITY_OUT_OF_RANGE",
		`INSERT INTO sale (invoice_number, shift_id, payment_method, total, cash_amount) VALUES ('FAC-00002', 1, 'cash', 1000000001, 1000000001)`:                  "SALE_AMOUNT_OUT_OF_RANGE",
		`INSERT INTO cash_movement (shift_id, category_id, amount) VALUES (1, 1, 1000000001)`:                                                                      "CASH_MOVEMENT_AMOUNT_OUT_OF_RANGE",
		`INSERT INTO sale_return_item (sale_return_id, sale_item_id, quantity, unit_price) VALUES (1, 1, 1, 12000)`:                                                "SALE_RETURN_QUANTITY_EXCEEDS_SOLD",
		`INSERT INTO shift (register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal) VALUES (2, 1, 'open', '2026-12-01T09:00:00.000Z', 0, 0)`: "SHIFT_ALREADY_OPEN",
	}
	for statement, expectedCode := range expectedCodeByStatement {
		_, err := database.Exec(statement)
		if err == nil || !strings.Contains(err.Error(), expectedCode) {
			t.Errorf("%s: got %v, want %s", expectedCode, err, expectedCode)
		}
	}
}
