CREATE TABLE sale (
    id                INTEGER PRIMARY KEY,
    invoice_number    TEXT    NOT NULL UNIQUE,
    shift_id          INTEGER NOT NULL REFERENCES shift (id),
    created_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    payment_method    TEXT    NOT NULL CHECK (payment_method IN ('cash', 'card', 'transfer', 'mixed')),
    total             INTEGER NOT NULL CHECK (total >= 0),
    cash_amount       INTEGER NOT NULL DEFAULT 0 CHECK (cash_amount >= 0),
    card_amount       INTEGER NOT NULL DEFAULT 0 CHECK (card_amount >= 0),
    transfer_amount   INTEGER NOT NULL DEFAULT 0 CHECK (transfer_amount >= 0),
    change_given      INTEGER NOT NULL DEFAULT 0 CHECK (change_given >= 0),
    transfer_platform TEXT,
    payment_reference TEXT,
    customer_name     TEXT    NOT NULL DEFAULT 'Consumidor final'
);

CREATE INDEX sale_shift_id_index ON sale (shift_id);
CREATE INDEX sale_created_at_index ON sale (created_at);

CREATE TABLE sale_item (
    id           INTEGER PRIMARY KEY,
    sale_id      INTEGER NOT NULL REFERENCES sale (id) ON DELETE CASCADE,
    product_id   INTEGER NOT NULL REFERENCES product (id) ON DELETE RESTRICT,
    product_name TEXT    NOT NULL,
    unit_price   INTEGER NOT NULL CHECK (unit_price >= 0),
    quantity     INTEGER NOT NULL CHECK (quantity > 0),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE INDEX sale_item_sale_id_index ON sale_item (sale_id);
CREATE INDEX sale_item_product_id_index ON sale_item (product_id);
