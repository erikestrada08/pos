CREATE TABLE sale_return_new (
    id             INTEGER PRIMARY KEY,
    shift_id       INTEGER NOT NULL REFERENCES shift (id),
    sale_id        INTEGER NOT NULL REFERENCES sale (id),
    user_id        INTEGER REFERENCES user (id),
    created_at     TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    reason         TEXT    NOT NULL,
    item_condition TEXT    NOT NULL CHECK (item_condition IN ('restock', 'waste')),
    refund_method  TEXT    NOT NULL CHECK (refund_method IN ('cash', 'card', 'transfer', 'exchange')),
    total          INTEGER NOT NULL CHECK (total > 0)
);

INSERT INTO sale_return_new (id, shift_id, sale_id, user_id, created_at, reason, item_condition, refund_method, total)
SELECT sale_return.id, sale_return.shift_id,
    (SELECT sale_item.sale_id
     FROM sale_return_item
     JOIN sale_item ON sale_item.id = sale_return_item.sale_item_id
     WHERE sale_return_item.sale_return_id = sale_return.id
     ORDER BY sale_return_item.id
     LIMIT 1),
    sale_return.user_id, sale_return.created_at, sale_return.reason, sale_return.item_condition,
    sale_return.refund_method, sale_return.total
FROM sale_return;

DROP TABLE sale_return;

ALTER TABLE sale_return_new RENAME TO sale_return;

CREATE INDEX sale_return_shift_id_index ON sale_return (shift_id);
CREATE INDEX sale_return_sale_id_index ON sale_return (sale_id);
CREATE INDEX sale_return_user_id_index ON sale_return (user_id);

ALTER TABLE shift ADD COLUMN sales_tickets INTEGER;
ALTER TABLE shift ADD COLUMN sales_total INTEGER;
ALTER TABLE shift ADD COLUMN cash_sales INTEGER;
ALTER TABLE shift ADD COLUMN card_sales INTEGER;
ALTER TABLE shift ADD COLUMN transfer_sales INTEGER;
ALTER TABLE shift ADD COLUMN cash_in INTEGER;
ALTER TABLE shift ADD COLUMN cash_out INTEGER;
ALTER TABLE shift ADD COLUMN cash_refunds INTEGER;
ALTER TABLE shift ADD COLUMN card_refunds INTEGER;
ALTER TABLE shift ADD COLUMN transfer_refunds INTEGER;

UPDATE shift
SET sales_tickets    = (SELECT COUNT(*) FROM sale WHERE sale.shift_id = shift.id),
    sales_total      = (SELECT COALESCE(SUM(total), 0) FROM sale WHERE sale.shift_id = shift.id),
    cash_sales       = (SELECT COALESCE(SUM(cash_amount), 0) FROM sale WHERE sale.shift_id = shift.id),
    card_sales       = (SELECT COALESCE(SUM(card_amount), 0) FROM sale WHERE sale.shift_id = shift.id),
    transfer_sales   = (SELECT COALESCE(SUM(transfer_amount), 0) FROM sale WHERE sale.shift_id = shift.id),
    cash_in          = (SELECT COALESCE(SUM(cash_movement.amount), 0)
                        FROM cash_movement
                        JOIN cash_movement_category ON cash_movement_category.id = cash_movement.category_id
                        WHERE cash_movement.shift_id = shift.id AND cash_movement_category.type = 'in'),
    cash_out         = (SELECT COALESCE(SUM(cash_movement.amount), 0)
                        FROM cash_movement
                        JOIN cash_movement_category ON cash_movement_category.id = cash_movement.category_id
                        WHERE cash_movement.shift_id = shift.id AND cash_movement_category.type = 'out'),
    cash_refunds     = (SELECT COALESCE(SUM(total), 0) FROM sale_return
                        WHERE sale_return.shift_id = shift.id AND refund_method = 'cash'),
    card_refunds     = (SELECT COALESCE(SUM(total), 0) FROM sale_return
                        WHERE sale_return.shift_id = shift.id AND refund_method = 'card'),
    transfer_refunds = (SELECT COALESCE(SUM(total), 0) FROM sale_return
                        WHERE sale_return.shift_id = shift.id AND refund_method = 'transfer')
WHERE status = 'closed';

CREATE TRIGGER sale_item_quantity_limit
BEFORE INSERT ON sale_item
WHEN NEW.quantity > 9999
BEGIN
    SELECT RAISE(ABORT, 'SALE_ITEM_QUANTITY_OUT_OF_RANGE');
END;

CREATE TRIGGER sale_amount_limit
BEFORE INSERT ON sale
WHEN NEW.total > 1000000000 OR NEW.cash_amount > 1000000000 OR NEW.card_amount > 1000000000
    OR NEW.transfer_amount > 1000000000 OR NEW.change_given > 1000000000
BEGIN
    SELECT RAISE(ABORT, 'SALE_AMOUNT_OUT_OF_RANGE');
END;

CREATE TRIGGER cash_movement_amount_limit
BEFORE INSERT ON cash_movement
WHEN NEW.amount > 1000000000
BEGIN
    SELECT RAISE(ABORT, 'CASH_MOVEMENT_AMOUNT_OUT_OF_RANGE');
END;

CREATE TRIGGER sale_return_item_within_sold_quantity
BEFORE INSERT ON sale_return_item
WHEN NEW.quantity + (SELECT COALESCE(SUM(quantity), 0) FROM sale_return_item WHERE sale_item_id = NEW.sale_item_id)
    > (SELECT quantity FROM sale_item WHERE id = NEW.sale_item_id)
BEGIN
    SELECT RAISE(ABORT, 'SALE_RETURN_QUANTITY_EXCEEDS_SOLD');
END;

CREATE TRIGGER shift_single_open
BEFORE INSERT ON shift
WHEN NEW.status = 'open' AND EXISTS (SELECT 1 FROM shift WHERE status = 'open')
BEGIN
    SELECT RAISE(ABORT, 'SHIFT_ALREADY_OPEN');
END;
