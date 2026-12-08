CREATE TABLE cash_movement_category (
    id         INTEGER PRIMARY KEY,
    type       TEXT NOT NULL CHECK (type IN ('in', 'out')),
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

CREATE UNIQUE INDEX cash_movement_category_type_name_active_unique
    ON cash_movement_category (type, name) WHERE deleted_at IS NULL;

CREATE TABLE cash_movement (
    id          INTEGER PRIMARY KEY,
    shift_id    INTEGER NOT NULL REFERENCES shift (id),
    category_id INTEGER NOT NULL REFERENCES cash_movement_category (id),
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    amount      INTEGER NOT NULL CHECK (amount > 0),
    note        TEXT
);

CREATE INDEX cash_movement_shift_id_index ON cash_movement (shift_id);
CREATE INDEX cash_movement_category_id_index ON cash_movement (category_id);
