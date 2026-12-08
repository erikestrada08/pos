# Proposal

## Why

El frontend del POS está completo, pero funciona contra un backend simulado en memoria
(`frontend/src/services/backend.mock.js`): nada se guarda y todo se pierde al cerrar la app.
El backend en Go (`internal/*`) solo tiene paquetes vacíos. Para que la tienda pueda
usar la app de verdad hace falta implementar toda la lógica de negocio en Go sobre
SQLite local y conectar el frontend a ella.

## What Changes

- Base de datos SQLite local (archivo en la carpeta de configuración del usuario) con las
  tablas de `docs/data-model.md`. Las migraciones se aplican solas al arrancar.
- Datos iniciales en una base nueva: catálogo de ejemplo (categorías, productos y
  sugerencias), cajas, cajero y categorías de movimientos de caja. Sin ventas ni turnos.
- Módulos Go con la lógica de negocio:
  - catálogo
  - turnos de caja (apertura, estado e indicadores, cierre con arqueo ciego y auditoría)
  - ventas (precios recalculados, pagos en efectivo, datáfono, transferencia y mixto,
    facturas consecutivas)
  - movimientos de caja
  - devoluciones
- Cada módulo se expone al frontend con bindings de Wails, con el mismo contrato de
  funciones y campos que hoy cumple el mock.
- Errores de negocio con código y mensaje en español, que el frontend muestra igual que hoy.
- Nuevo `frontend/src/services/backend.wails.js`. `backend.js` pasa a usarlo.
- **BREAKING**: se elimina `frontend/src/services/backend.mock.js`. El frontend ya no corre
  solo en el navegador con `npm run dev`; para usar las DevTools se abre
  http://localhost:34115 mientras corre `wails dev`.
- **BREAKING**: se elimina `getSampleCashCount` del contrato, junto con el botón de demo
  que llenaba el arqueo con valores de ejemplo.
- Las numeraciones empiezan desde cero: la primera factura es `FAC-00001` y el primer
  turno es el 1.

## Capabilities

### New Capabilities

- `catalog`: consulta de categorías y productos activos, y sugerencias de productos según
  el contenido del carrito.
- `cash-shifts`: cajas, cajero y turnos. Cubre la apertura con base, el estado de la caja
  con sus indicadores, el cierre con arqueo ciego y la auditoría (esperado, contado y
  diferencia).
- `sales`: registro de ventas con precios recalculados por el backend, medios de pago,
  validación de pagos y numeración consecutiva de facturas.
- `cash-movements`: ingresos y egresos de efectivo del turno, clasificados por categoría.
- `sale-returns`: búsqueda de facturas y devolución parcial o total de sus productos, con
  motivo, estado del producto y medio de reembolso.

### Modified Capabilities

(ninguna; todavía no hay specs en `openspec/specs/`)

## Impact

- **Go**: `main.go` (abre la BD, aplica migraciones, crea y bindea servicios),
  `internal/domain`, `internal/database` (+ `migrations/*.sql`), `internal/catalog`,
  `internal/shifts`, `internal/sales`, `internal/cashmovements`, `internal/returns`.
  `internal/hardware` no se toca.
- **Dependencias**: se agrega `modernc.org/sqlite` (Go puro, sin CGO).
- **Frontend**:
  - `services/backend.js`;
  - `services/backend.wails.js` (nuevo);
  - `services/backend.mock.js` (se borra);
  - bindings generados en `frontend/wailsjs/go/*`;
  - `stores/shift.js` y `components/shift/CloseShiftForm.vue`, más el componente hijo del
    conteo, para quitar la demo del arqueo.
  - Ningún otro store ni componente cambia.
- **Documentación**:
  - `docs/data-model.md`: los valores por defecto de las fechas pasan a ISO-8601;
  - `CLAUDE.md`: se quita el modo navegador con backend simulado.
- **Datos**: archivo `pos.db` en la carpeta de configuración del usuario
  (`~/.config/pos/pos.db` en Linux).
