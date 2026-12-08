CREATE TABLE category (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

CREATE UNIQUE INDEX category_name_active_unique ON category (name) WHERE deleted_at IS NULL;

CREATE TABLE product (
    id          INTEGER PRIMARY KEY,
    category_id INTEGER NOT NULL REFERENCES category (id) ON DELETE RESTRICT,
    barcode     TEXT    NOT NULL,
    name        TEXT    NOT NULL,
    short_name  TEXT    NOT NULL,
    price       INTEGER NOT NULL CHECK (price >= 0),
    icon        TEXT    NOT NULL,
    tone        TEXT    NOT NULL,
    image_path  TEXT,
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at  TEXT
);

CREATE INDEX product_category_id_index ON product (category_id);
CREATE UNIQUE INDEX product_barcode_active_unique ON product (barcode) WHERE deleted_at IS NULL;

CREATE TABLE product_suggestion (
    product_id           INTEGER NOT NULL REFERENCES product (id) ON DELETE CASCADE,
    suggested_product_id INTEGER NOT NULL REFERENCES product (id) ON DELETE CASCADE,
    sort_order           INTEGER NOT NULL DEFAULT 0,
    created_at           TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (product_id, suggested_product_id),
    CHECK (suggested_product_id <> product_id)
);

CREATE INDEX product_suggestion_suggested_product_id_index ON product_suggestion (suggested_product_id);
