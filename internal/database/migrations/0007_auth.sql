CREATE TABLE role (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at TEXT
);

CREATE UNIQUE INDEX role_name_active_unique ON role (name) WHERE deleted_at IS NULL;

CREATE TABLE permission (
    id          INTEGER PRIMARY KEY,
    code        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL
);

CREATE TABLE role_permission (
    role_id       INTEGER NOT NULL REFERENCES role (id) ON DELETE CASCADE,
    permission_id INTEGER NOT NULL REFERENCES permission (id),
    PRIMARY KEY (role_id, permission_id)
);

CREATE INDEX role_permission_permission_id_index ON role_permission (permission_id);

CREATE TABLE user (
    id              INTEGER PRIMARY KEY,
    role_id         INTEGER NOT NULL REFERENCES role (id),
    document_number TEXT    NOT NULL,
    full_name       TEXT    NOT NULL,
    pin_hash        TEXT    NOT NULL,
    is_active       INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at      TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at      TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted_at      TEXT
);

CREATE INDEX user_role_id_index ON user (role_id);
CREATE UNIQUE INDEX user_document_number_active_unique ON user (document_number) WHERE deleted_at IS NULL;

CREATE TABLE session_setting (
    id                   INTEGER PRIMARY KEY CHECK (id = 1),
    idle_timeout_minutes INTEGER NOT NULL DEFAULT 5 CHECK (idle_timeout_minutes > 0),
    lock_on_suspend      INTEGER NOT NULL DEFAULT 1 CHECK (lock_on_suspend IN (0, 1))
);

INSERT INTO permission (id, code, description) VALUES
    (1, 'sale.create', 'Cobrar ventas'),
    (2, 'shift.open', 'Abrir caja'),
    (3, 'shift.close', 'Cerrar caja'),
    (4, 'cash_movement.manage', 'Movimientos de caja'),
    (5, 'sale_return.manage', 'Devoluciones'),
    (6, 'user.manage', 'Administrar usuarios y roles');

INSERT INTO session_setting (id, idle_timeout_minutes, lock_on_suspend) VALUES (1, 5, 1);

CREATE TABLE shift_new (
    id                INTEGER PRIMARY KEY,
    register_id       INTEGER NOT NULL REFERENCES register (id),
    opened_by_user_id INTEGER NOT NULL REFERENCES user (id),
    closed_by_user_id INTEGER REFERENCES user (id),
    status            TEXT    NOT NULL CHECK (status IN ('open', 'closed')),
    opened_at         TEXT    NOT NULL,
    opening_float     INTEGER NOT NULL CHECK (opening_float >= 0),
    sales_goal        INTEGER NOT NULL CHECK (sales_goal >= 0),
    opening_note      TEXT,
    closed_at         TEXT,
    coins_counted     INTEGER,
    cash_counted      INTEGER,
    cash_expected     INTEGER,
    cash_difference   INTEGER,
    next_float        INTEGER,
    created_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

INSERT INTO shift_new (id, register_id, opened_by_user_id, status, opened_at, opening_float, sales_goal, opening_note,
    closed_at, coins_counted, cash_counted, cash_expected, cash_difference, next_float, created_at, updated_at)
SELECT id, register_id, cashier_id, status, opened_at, opening_float, sales_goal, opening_note,
    closed_at, coins_counted, cash_counted, cash_expected, cash_difference, next_float, created_at, updated_at
FROM shift;

DROP TABLE shift;

ALTER TABLE shift_new RENAME TO shift;

CREATE UNIQUE INDEX shift_register_open_unique ON shift (register_id) WHERE status = 'open';
CREATE INDEX shift_opened_by_user_id_index ON shift (opened_by_user_id);
CREATE INDEX shift_closed_by_user_id_index ON shift (closed_by_user_id);

ALTER TABLE sale ADD COLUMN user_id INTEGER REFERENCES user (id);
CREATE INDEX sale_user_id_index ON sale (user_id);

ALTER TABLE cash_movement ADD COLUMN user_id INTEGER REFERENCES user (id);
CREATE INDEX cash_movement_user_id_index ON cash_movement (user_id);

ALTER TABLE sale_return ADD COLUMN user_id INTEGER REFERENCES user (id);
CREATE INDEX sale_return_user_id_index ON sale_return (user_id);

DROP TABLE cashier;
