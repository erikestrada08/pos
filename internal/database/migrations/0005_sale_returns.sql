CREATE TABLE sale_return (
    id             INTEGER PRIMARY KEY,
    shift_id       INTEGER NOT NULL REFERENCES shift (id),
    created_at     TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    reason         TEXT    NOT NULL,
    item_condition TEXT    NOT NULL CHECK (item_condition IN ('restock', 'waste')),
    refund_method  TEXT    NOT NULL CHECK (refund_method IN ('cash', 'card', 'transfer')),
    total          INTEGER NOT NULL CHECK (total > 0)
);

CREATE INDEX sale_return_shift_id_index ON sale_return (shift_id);

CREATE TABLE sale_return_item (
    id             INTEGER PRIMARY KEY,
    sale_return_id INTEGER NOT NULL REFERENCES sale_return (id) ON DELETE CASCADE,
    sale_item_id   INTEGER NOT NULL REFERENCES sale_item (id),
    quantity       INTEGER NOT NULL CHECK (quantity > 0),
    unit_price     INTEGER NOT NULL CHECK (unit_price >= 0),
    created_at     TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (sale_return_id, sale_item_id)
);

CREATE INDEX sale_return_item_sale_item_id_index ON sale_return_item (sale_item_id);
