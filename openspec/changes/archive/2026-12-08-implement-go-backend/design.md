# Design

## Context

Ver proposal.md (Why). Estado actual:

- `main.go` solo abre la ventana de Wails v2. Cada paquete de `internal/` tiene solo un `doc.go`.
- El contrato con el frontend son las funciones que reexporta `frontend/src/services/backend.js`;
  hoy las implementa `backend.mock.js`. Los stores consumen las formas exactas que devuelve el mock.
- Restricciones del proyecto:
  - el código Go sigue la skill `go-wails-coding-standards`: un módulo por paquete con `models`,
    `requests`, `resources`, `errors`, `services` y `store`; el Service sin `ctx` y el Store con `ctx`;
    SQL puro; sin N+1; `DomainError`;
  - un módulo no importa el `Store` de otro;
  - `main.go` es el único lugar que cablea;
  - SQLite con `modernc.org/sqlite`;
  - dinero en `int64`.

## Goals / Non-Goals

**Goals:**
- Que todo el contrato de `backend.js` (19 funciones) funcione en Go sin que cambien los stores ni los componentes, salvo para quitar la demo del arqueo.
- Dependencias entre módulos sin ciclos, y cableado explícito en `main.go`.
- Ninguna consulta dentro de un bucle, y escrituras de varias tablas en una sola transacción.

**Non-Goals:**
- `internal/hardware` (impresora, cajón y lector), editar el catálogo desde la app, inventario, sincronización con la nube y varios cajeros.
- Copias de respaldo o exportación de la base de datos.

## Decisions

### D1. Un Service bindeado por entidad
Cada función del contrato corresponde a un método Laravel (`Index`, `Show`, `Store`, `Update`)
de un Service por entidad, por ejemplo `catalog.ProductService.Index`,
`shifts.ShiftService.Store` (abrir) y `shifts.ShiftService.Update` (cerrar).
Wails genera `wailsjs/go/<paquete>/<Servicio>.js`, así que el nombre del binding dice qué entidad toca.
*Alternativa:* un único `Service` por paquete con nombres como `ListProducts`. Se descarta porque
choca con los verbos que exige la skill y mezcla entidades.

### D2. Readers para leer datos de otros módulos, sin ciclos
Wails bindea todos los métodos exportados de un struct, y los métodos que leen datos llevan `ctx`.
Por eso, lo que un módulo le entrega a otro sale por un tipo aparte, el **Reader**, que no se
bindea y envuelve el Store del módulo dueño. El consumidor declara una interfaz mínima con lo
que necesita.

```
domain  <-- todos
catalog                               (sin dependencias)
shifts                                (sin dependencias; declara interfaces de totales)
sales         --> catalog, shifts     usa ProductReader y OpenShiftReader
cashmovements --> shifts              usa OpenShiftReader
returns       --> sales, shifts       usa SaleReader y OpenShiftReader
```

`shifts` necesita los totales de ventas, movimientos y devoluciones para mostrar el estado y
cerrar el turno, y eso crearía un ciclo. Para evitarlo, `shifts` declara interfaces que
devuelven sus propios tipos (`SalesTotals`, `CashMovementTotals`, `RefundTotals`).
`sales.ShiftTotalsReader`, `cashmovements.ShiftTotalsReader` y `returns.ShiftTotalsReader` las
implementan. Como importan `shifts` para esos tipos, la dirección de las flechas se mantiene.
`main.go` crea los Readers y construye `shifts` al final.
*Alternativa:* que `shifts` sume directamente sobre las tablas `sale`, `cash_movement` y
`sale_return`. Es más corto, pero rompe que cada tabla tenga un único módulo dueño.

### D3. La búsqueda de facturas vive en `returns`
`findInvoice` y `listRecentInvoices` solo se usan en devoluciones, y `returnedQuantity` es un
dato de `returns`. Si vivieran en `sales`, `sales` tendría que importar `returns`, que ya
importa `sales`, y se formaría un ciclo. `returns.InvoiceService` arma la factura con
`sales.SaleReader`, que devuelve la cabecera y los ítems con dos queries. A eso le suma `icon`
y `tone`, que `sales` obtiene con `catalog.ProductReader.FindByIDs` (una query `IN`), y lo ya
devuelto, con un `SUM … GROUP BY sale_item_id` propio. Para el `invoiceNumber` de la lista de
devoluciones, `returns` toma los `sale_item_id` de sus ítems y llama a
`SaleReader.FindInvoiceNumbersBySaleItemIDs`.

### D4. Un único turno abierto por equipo
El modelo de datos permite un turno abierto por caja (`UNIQUE WHERE status='open'` sobre
`register_id`), pero la v1 maneja un cajero por equipo y el frontend tiene un solo `current`.
Por eso `openShift` rechaza si existe **cualquier** turno abierto, y `OpenShiftReader` devuelve
ese único turno. El índice de la base de datos se deja como está.

### D5. Transacciones y consecutivos
- `database.Open` usa `SetMaxOpenConns(1)`: con un solo usuario no hay escrituras concurrentes,
  y se evita el error `database is locked`.
- Las ventas se guardan en una transacción: se calcula
  `invoice_number = FAC-%05d(COALESCE(MAX(id),0)+1)`, se inserta en `sale` y se insertan
  todas las líneas de `sale_item` en un solo `INSERT … VALUES (…),(…)`.
- `getNextInvoiceNumber` usa la misma fórmula, así que lo que se muestra coincide con lo que se guarda.
- El cierre de turno (`UPDATE shift` + insertar los `shift_cash_count` en un solo INSERT) y las
  devoluciones (cabecera + ítems) también van cada uno en su transacción.
- El Store expone métodos que reciben `*sql.Tx` solo de forma interna; el Service no ve SQL.

### D6. Fechas en ISO-8601 UTC
`CURRENT_TIMESTAMP` en SQLite devuelve `YYYY-MM-DD HH:MM:SS`, que no es ISO. Por eso:
- los valores por defecto de las migraciones usan `strftime('%Y-%m-%dT%H:%M:%fZ','now')`;
- las fechas de negocio (`opened_at`, `closed_at`, `created_at` de venta, movimiento y
  devolución) las manda Go con `time.Now().UTC().Format(time.RFC3339)`;
- el frontend ya las formatea con `formatTime`;
- se actualiza `docs/data-model.md`.

### D7. Migraciones embebidas y numeradas
- `internal/database/migrations/NNNN_name.sql` se embebe con `//go:embed`.
- La tabla `schema_migration(version TEXT PK, applied_at)` registra lo aplicado. Cada archivo
  pendiente se ejecuta en su propia transacción, en orden.
- Hay un archivo por módulo y uno de semilla (`0006_seed.sql`), que copia del mock los datos
  con los mismos ids.
- No hay migraciones hacia atrás. Si algo falla al arrancar, la app no abre.
*Alternativa:* una librería de migraciones como goose. Se descarta por ser una dependencia
extra para algo de unas 40 líneas.

### D8. Datos fijos como constantes de Go
Denominaciones, plataformas de transferencia, motivos de devolución, base por defecto
(200000), meta del turno (1200000), máximo de sugerencias (3) y cliente por defecto
(«Consumidor final») no son tablas en el modelo. Quedan como constantes con nombre en su
módulo y se exponen con `Index()` cuando el frontend las lista.

### D9. Errores hacia el frontend
- Todo error de negocio es un `DomainError{Code, Message}`, y su `Error()` devuelve JSON.
- Al fallar, Wails v2 rechaza la promesa con ese texto.
- `backend.wails.js` envuelve cada llamada: intenta `JSON.parse`; si trae `message`, lanza
  `new Error(message)` con `error.code`; si no, lanza el texto tal cual.
- Así `ui.js`, que muestra `error.message`, no cambia.
- Los mensajes son los mismos del mock.

### D10. Requests a partir de argumentos sueltos
Algunas funciones de `backend.js` reciben argumentos sueltos: `suggestProducts(ids)`,
`findInvoice(text)` y `listRecentInvoices(limit)`. `backend.wails.js` los adapta a lo que
espera Go: `ProductSuggestionService.Index({ productIdsInCart })`, `InvoiceService.Show(text)`
e `InvoiceService.Index(limit)`.

En `closeShift`, `quantityByDenomination` llega como objeto JSON con claves en texto
(`{"100000": 2}`). `encoding/json` lo decodifica directo en `map[int64]int64`.

## Risks / Trade-offs

- **La forma exacta de cada Resource** (campos que faltan o sobran): se toma como referencia
  `backend.mock.js` antes de borrarlo. Se agrega una prueba Go por Resource que compara las
  claves del JSON, y se hace el recorrido completo en `wails dev`.
- **Sin modo navegador:** al borrar el mock, `npm run dev` ya no sirve para trabajar el
  frontend solo. Se usa http://localhost:34115 con `wails dev`, y se actualiza `CLAUDE.md`.
- **Base de datos en `os.UserConfigDir()`:** un reinstalado no la borra, lo que es bueno para
  no perder datos. Para empezar de cero hay que borrar `~/.config/pos/pos.db` a mano. Queda
  documentado.
- **Numeración desde `MAX(id)`:** si alguien borra a mano la última venta de la base de datos,
  su número se reutiliza. Es aceptable porque la app no borra ventas.
- **Totales calculados en cada consulta**, en lugar de guardarlos en el turno: con el volumen de
  una tienda son pocas sumas indexadas por `shift_id`. A cambio, no hay contadores que se
  puedan desincronizar.

## Migration Plan

1. Implementar módulo por módulo, en el orden de las dependencias. Cada uno queda cubierto
   con `go test` antes de pasar al siguiente. El frontend sigue con el mock mientras tanto.
2. Al final, cablear `main.go`, ejecutar `wails generate module`, crear
   `backend.wails.js`, cambiar el import en `backend.js`, quitar la demo del arqueo y borrar
   el mock.
3. Hacer el recorrido completo en `wails dev` y verificar que `wails build` compila.

No hay datos reales previos que migrar. Como el proyecto no está en git, antes de borrar
`backend.mock.js` se guarda una copia de respaldo fuera de `frontend/`, para poder
restaurarlo si hiciera falta.
