CREATE TABLE register (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

CREATE UNIQUE INDEX register_name_active_unique ON register (name) WHERE deleted_at IS NULL;

CREATE TABLE cashier (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    initials   TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

CREATE TABLE shift (
    id              INTEGER PRIMARY KEY,
    register_id     INTEGER NOT NULL REFERENCES register (id),
    cashier_id      INTEGER NOT NULL REFERENCES cashier (id),
    status          TEXT    NOT NULL CHECK (status IN ('open', 'closed')),
    opened_at       TEXT    NOT NULL,
    opening_float   INTEGER NOT NULL CHECK (opening_float >= 0),
    sales_goal      INTEGER NOT NULL CHECK (sales_goal >= 0),
    opening_note    TEXT,
    closed_at       TEXT,
    coins_counted   INTEGER,
    cash_counted    INTEGER,
    cash_expected   INTEGER,
    cash_difference INTEGER,
    next_float      INTEGER,
    created_at      TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at      TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE UNIQUE INDEX shift_register_open_unique ON shift (register_id) WHERE status = 'open';
CREATE INDEX shift_cashier_id_index ON shift (cashier_id);

CREATE TABLE shift_cash_count (
    shift_id     INTEGER NOT NULL REFERENCES shift (id) ON DELETE CASCADE,
    denomination INTEGER NOT NULL CHECK (denomination > 0),
    quantity     INTEGER NOT NULL CHECK (quantity >= 0),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (shift_id, denomination)
);
