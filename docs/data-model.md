# Data model

```mermaid
erDiagram
    category ||--o{ product : "groups"
    product ||--o{ product_suggestion : "suggests"
    register ||--o{ shift : "opens"
    role ||--o{ user : "has"
    role ||--o{ role_permission : "grants"
    permission ||--o{ role_permission : "granted in"
    user ||--o{ shift : "opens / closes"
    user ||--o{ sale : "charges"
    user ||--o{ cash_movement : "records"
    user ||--o{ sale_return : "records"
    shift ||--o{ shift_cash_count : "counts"
    shift ||--o{ sale : "records"
    sale ||--|{ sale_item : "contains"
    product ||--o{ sale_item : "sold as"
    shift ||--o{ cash_movement : "records"
    cash_movement_category ||--o{ cash_movement : "classifies"
    shift ||--o{ sale_return : "records"
    sale_return ||--|{ sale_return_item : "contains"
    sale ||--o{ sale_return : "returned in"
    sale_item ||--o{ sale_return_item : "returned as"

    category {
        integer id PK
        text name "NOT NULL, UNIQUE WHERE deleted_at IS NULL"
        integer sort_order "NOT NULL DEFAULT 0"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text deleted_at "NULL = active"
    }
    product {
        integer id PK
        integer category_id FK "NOT NULL, IDX, ON DELETE RESTRICT"
        text barcode "NOT NULL, UNIQUE WHERE deleted_at IS NULL"
        text name "NOT NULL"
        text short_name "NOT NULL"
        integer price "NOT NULL, CHECK >= 0"
        text icon "NOT NULL"
        text tone "NOT NULL"
        text image_path "NULL"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text deleted_at "NULL = active"
    }
    product_suggestion {
        integer product_id PK, FK "ON DELETE CASCADE"
        integer suggested_product_id PK, FK "-> product.id, IDX, ON DELETE CASCADE, CHECK <> product_id"
        integer sort_order "NOT NULL DEFAULT 0"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
    }
    register {
        integer id PK
        text name "NOT NULL, UNIQUE WHERE deleted_at IS NULL"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text deleted_at "NULL = active"
    }
    role {
        integer id PK
        text name "NOT NULL, UNIQUE WHERE deleted_at IS NULL"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text deleted_at "NULL = active"
    }
    permission {
        integer id PK
        text code UK "NOT NULL, sale.create"
        text description "NOT NULL"
    }
    role_permission {
        integer role_id PK, FK "ON DELETE CASCADE"
        integer permission_id PK, FK "IDX"
    }
    user {
        integer id PK
        integer role_id FK "NOT NULL, IDX"
        text document_number "NOT NULL, UNIQUE WHERE deleted_at IS NULL"
        text full_name "NOT NULL"
        text pin_hash "NOT NULL, bcrypt"
        integer is_active "NOT NULL DEFAULT 1, CHECK IN (0,1)"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text deleted_at "NULL = active"
    }
    session_setting {
        integer id PK "CHECK id = 1"
        integer idle_timeout_minutes "NOT NULL DEFAULT 5, CHECK > 0"
        integer lock_on_suspend "NOT NULL DEFAULT 1, CHECK IN (0,1)"
    }
    shift {
        integer id PK
        integer register_id FK "NOT NULL, UNIQUE WHERE status = 'open', TRIGGER single open shift"
        integer opened_by_user_id FK "NOT NULL, IDX"
        integer closed_by_user_id FK "NULL until closed, IDX"
        text status "NOT NULL, CHECK IN ('open','closed')"
        text opened_at "NOT NULL"
        integer opening_float "NOT NULL, CHECK >= 0"
        integer sales_goal "NOT NULL, CHECK >= 0"
        text opening_note "NULL"
        text closed_at "NULL until closed"
        integer coins_counted "NULL until closed"
        integer cash_counted "NULL until closed"
        integer cash_expected "NULL until closed"
        integer cash_difference "NULL until closed, counted - expected"
        integer next_float "NULL until closed"
        integer sales_tickets "NULL until closed, snapshot"
        integer sales_total "NULL until closed, snapshot"
        integer cash_sales "NULL until closed, snapshot"
        integer card_sales "NULL until closed, snapshot"
        integer transfer_sales "NULL until closed, snapshot"
        integer cash_in "NULL until closed, snapshot"
        integer cash_out "NULL until closed, snapshot"
        integer cash_refunds "NULL until closed, snapshot"
        integer card_refunds "NULL until closed, snapshot"
        integer transfer_refunds "NULL until closed, snapshot"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
    }
    shift_cash_count {
        integer shift_id PK, FK "ON DELETE CASCADE"
        integer denomination PK "CHECK > 0"
        integer quantity "NOT NULL, CHECK >= 0"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
    }
    sale {
        integer id PK
        text invoice_number UK "NOT NULL, FAC-00985"
        integer shift_id FK "NOT NULL, IDX"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC), IDX"
        text payment_method "NOT NULL, CHECK IN ('cash','card','transfer','mixed')"
        integer total "NOT NULL, CHECK >= 0, TRIGGER amounts <= 1000000000"
        integer cash_amount "NOT NULL DEFAULT 0, CHECK >= 0, net of change"
        integer card_amount "NOT NULL DEFAULT 0, CHECK >= 0"
        integer transfer_amount "NOT NULL DEFAULT 0, CHECK >= 0"
        integer change_given "NOT NULL DEFAULT 0, CHECK >= 0"
        text transfer_platform "NULL"
        text payment_reference "NULL"
        text customer_name "NOT NULL DEFAULT 'Consumidor final'"
        integer user_id FK "NULL in schema, always set by backend, IDX"
    }
    sale_item {
        integer id PK
        integer sale_id FK "NOT NULL, ON DELETE CASCADE"
        integer product_id FK "NOT NULL, IDX, ON DELETE RESTRICT"
        text product_name "NOT NULL, snapshot"
        integer unit_price "NOT NULL, CHECK >= 0, snapshot"
        integer quantity "NOT NULL, CHECK > 0, TRIGGER <= 9999"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
    }
    cash_movement_category {
        integer id PK
        text type "NOT NULL, CHECK IN ('in','out')"
        text name "NOT NULL, UNIQUE (type, name) WHERE deleted_at IS NULL"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text updated_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text deleted_at "NULL = active"
    }
    cash_movement {
        integer id PK
        integer shift_id FK "NOT NULL, IDX"
        integer category_id FK "NOT NULL, IDX"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        integer amount "NOT NULL, CHECK > 0, TRIGGER <= 1000000000"
        text note "NULL"
        integer user_id FK "NULL in schema, always set by backend, IDX"
    }
    sale_return {
        integer id PK
        integer shift_id FK "NOT NULL, IDX"
        integer sale_id FK "NOT NULL, IDX"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
        text reason "NOT NULL"
        text item_condition "NOT NULL, CHECK IN ('restock','waste')"
        text refund_method "NOT NULL, CHECK IN ('cash','card','transfer','exchange')"
        integer total "NOT NULL, CHECK > 0"
        integer user_id FK "NULL in schema, always set by backend, IDX"
    }
    sale_return_item {
        integer id PK
        integer sale_return_id FK "NOT NULL, ON DELETE CASCADE, UK(sale_return_id, sale_item_id)"
        integer sale_item_id FK "NOT NULL, IDX, TRIGGER returned <= sold"
        integer quantity "NOT NULL, CHECK > 0"
        integer unit_price "NOT NULL, CHECK >= 0, snapshot"
        text created_at "NOT NULL DEFAULT now (ISO-8601 UTC)"
    }
```

## Fechas

Todas las fechas se guardan como texto ISO-8601 en UTC (`2026-12-06T15:04:05.000Z`).
Los valores por defecto de las migraciones usan `strftime('%Y-%m-%dT%H:%M:%fZ', 'now')` en lugar
del timestamp por defecto de SQLite, que no trae `T` ni zona horaria. Las fechas de negocio
(`opened_at`, `closed_at` y `created_at` de ventas, movimientos y devoluciones) las asigna el
backend al registrar la operación.

## Usuarios, roles y sesión

- `user` reemplaza a la antigua tabla `cashier` (migración `0007_auth.sql`). El PIN se guarda solo
  como hash bcrypt en `pin_hash`; las iniciales no se guardan, se calculan de `full_name`.
- `permission` es un catálogo fijo del sistema (6 códigos) que trae la migración. Los roles y los
  usuarios no vienen en las migraciones: en desarrollo se crean con `go run ./cmd/devseed`.
- `session_setting` tiene una sola fila (`id = 1`) con los minutos de inactividad y si se bloquea al
  suspender el equipo.
- `sale.user_id`, `cash_movement.user_id` y `sale_return.user_id` son **nullable en el esquema**
  porque SQLite no permite `ADD COLUMN ... NOT NULL REFERENCES` con las llaves foráneas activas.
  El backend siempre los llena con el usuario en sesión.

## Topes y triggers (migración `0008_hardening.sql`)

El backend valida estos topes en Go con mensajes de dominio (`internal/domain/money.go`). Los
triggers `BEFORE INSERT` repiten la regla como última barrera y abortan con un código:

| Trigger | Regla | Código |
|---|---|---|
| `sale_item_quantity_limit` | `sale_item.quantity` ≤ 9.999 (`MaxItemQuantity`) | `SALE_ITEM_QUANTITY_OUT_OF_RANGE` |
| `sale_amount_limit` | montos de `sale` ≤ 1.000.000.000 (`MaxMoneyAmount`) | `SALE_AMOUNT_OUT_OF_RANGE` |
| `cash_movement_amount_limit` | `cash_movement.amount` ≤ 1.000.000.000 | `CASH_MOVEMENT_AMOUNT_OUT_OF_RANGE` |
| `sale_return_item_within_sold_quantity` | lo devuelto de una línea ≤ lo vendido | `SALE_RETURN_QUANTITY_EXCEEDS_SOLD` |
| `shift_single_open` | un solo turno `open` en el equipo | `SHIFT_ALREADY_OPEN` |

- `sale_return.sale_id` identifica la factura devuelta (todas las líneas son de la misma venta).
- `refund_method = 'exchange'` es una reposición del mismo producto: no suma a los reembolsos del turno.
- Las columnas de totales de `shift` (`sales_tickets` … `transfer_refunds`) son la foto del arqueo
  al cerrar; el estado de la caja las lee en vez de recalcular el turno cerrado.
- `database.Migrate` aplica las migraciones con `PRAGMA foreign_keys = OFF`, verifica
  `PRAGMA foreign_key_check` antes de cada commit y reactiva las llaves foráneas al terminar, para
  poder recrear tablas sin borrar en cascada.
