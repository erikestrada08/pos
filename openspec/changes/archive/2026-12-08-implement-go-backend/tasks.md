# Tasks

Antes de escribir Go, cargar la skill `go-wails-coding-standards` y seguirla al pie de la letra.
Cada módulo lleva `models.go`, `requests.go`, `resources.go`, `errors.go`, `services.go` y
`store.go`, más `readers.go` si provee datos a otros módulos (design D2). Sus pruebas se
escriben contra una base SQLite en `t.TempDir()` con las migraciones aplicadas.

## 1. Cimientos

- [x] 1.1 Agregar `modernc.org/sqlite` con `go get` y verificar que `go build ./...` compila
- [x] 1.2 Crear `internal/domain/errors.go` con `DomainError{Code, Message}`, cuyo `Error()` devuelve JSON, y verificarlo con una prueba de `Error()` y `errors.Is`
- [x] 1.3 Crear `internal/database/database.go` con `Open(path)`: driver `sqlite`, `foreign_keys=ON`, WAL, `busy_timeout`, `SetMaxOpenConns(1)`, y una función que resuelva la ruta `os.UserConfigDir()/pos/pos.db` creando la carpeta. Verificar con una prueba que abre en `t.TempDir()` y lee `PRAGMA foreign_keys` = 1
- [x] 1.4 Crear `internal/database/migrate.go` con `Migrate(ctx, database)` (embed, tabla `schema_migration`, una transacción por archivo, en orden) y un helper de pruebas que abre una base temporal ya migrada. Verificar con una prueba que corre `Migrate` dos veces y la segunda no aplica nada
- [x] 1.5 Actualizar `docs/data-model.md`: valores por defecto de las fechas en ISO-8601 (design D6). Verificar que ninguna línea del documento siga diciendo `CURRENT_TIMESTAMP`

## 2. Catálogo (`internal/catalog`)

- [x] 2.1 Crear `migrations/0001_catalog.sql` con `category`, `product` y `product_suggestion` según `docs/data-model.md` (CHECK, FK, índices y únicos parciales). Verificar con una prueba que un `price` negativo y una sugerencia de un producto a sí mismo fallan
- [x] 2.2 Implementar `CategoryService.Index` y `ProductService.Index` con sus Resources (`imagePath` como `*string`). Verificar con pruebas que los eliminados no salen y que las categorías respetan el orden (spec `catalog`)
- [x] 2.3 Implementar `ProductSuggestionService.Index(SuggestProductsRequest)` con dos queries `IN` y ordenamiento en memoria. Verificar con pruebas los escenarios del spec: prioridad al último agregado, excluye lo que está en el carrito, máximo 3 y carrito vacío
- [x] 2.4 Implementar `ProductReader.FindByIDs` (no bindeado). Verificar con una prueba que con varios ids devuelve solo los activos y con una sola query

## 3. Turnos de caja (`internal/shifts`)

- [x] 3.1 Crear `migrations/0002_shifts.sql` con `register`, `cashier`, `shift` y `shift_cash_count`. Verificar con una prueba que el índice único parcial impide dos turnos `open` en la misma caja
- [x] 3.2 Declarar los tipos `SalesTotals`, `CashMovementTotals` y `RefundTotals`, y sus interfaces de lectura (design D2). Implementar `OpenShiftReader.FindOpenShift`, que devuelve `ErrRegisterClosed` («La caja está cerrada») si no hay turno abierto. Verificar con prueba
- [x] 3.3 Implementar `RegisterService.Index` y `DenominationService.Index` (constantes). Verificar con prueba
- [x] 3.4 Implementar `ShiftService.Store(OpenShiftRequest)`: valida la base, que la caja exista y que no haya un turno abierto en el equipo (design D4); usa el cajero activo y la meta constante. Verificar con pruebas los cuatro escenarios de «Abrir turno»
- [x] 3.5 Implementar `RegisterStatusService.Show()`: el turno con `totals` y `refunds` sacados de los Readers (en las pruebas, con fakes de las interfaces), `lastClosing`, `nextShiftId` y `suggestedOpeningFloat`. Verificar con pruebas «Primera vez», «Después de un cierre» y «Totales del turno abierto»
- [x] 3.6 Implementar `ShiftService.Update(CloseShiftRequest)`: valida el conteo, calcula contado, esperado, diferencia y `cashToDeliver`, y en una transacción hace el `UPDATE shift` y un solo INSERT de varias filas en `shift_cash_count`. Devuelve la auditoría. Verificar con pruebas «Cuadre exacto», «Faltante», «Caja ya cerrada», «Conteo inválido» y los dos de `cashToDeliver`

## 4. Ventas (`internal/sales`)

- [x] 4.1 Crear `migrations/0003_sales.sql` con `sale` y `sale_item`. Verificar con una prueba que un `payment_method` inválido falla
- [x] 4.2 Implementar `InvoiceNumberService.Show()` y `TransferPlatformService.Index()`. Verificar con pruebas `FAC-00001` sin ventas y el consecutivo
- [x] 4.3 Implementar `SaleService.Store(StoreSaleRequest)`: turno abierto (OpenShiftReader), validación de ítems y pagos por medio, precios con `ProductReader.FindByIDs`, cantidades de productos repetidos sumadas, y una transacción con número de factura, `sale` y un solo INSERT de varias filas en `sale_item`. Verificar con pruebas todos los escenarios de «Registrar venta con precios del backend», «Validar pagos según el medio» y «Respuesta de la venta registrada»
- [x] 4.4 Implementar `sales.ShiftTotalsReader`, que cumple la interfaz de totales de ventas de `shifts`, con un solo `SUM … WHERE shift_id = ?`. Verificar con una prueba de tickets y montos por medio
- [x] 4.5 Implementar `SaleReader` (no bindeado) con `FindRecent(limit)`, `FindByInvoiceNumber` (cabecera e ítems, con `icon` y `tone` sacados de `ProductReader`), `FindItemsByIDs` y `FindInvoiceNumbersBySaleItemIDs`, todos sin N+1. Verificar con pruebas

## 5. Movimientos de caja (`internal/cashmovements`)

- [x] 5.1 Crear `migrations/0004_cash_movements.sql` con `cash_movement_category` y `cash_movement`. Verificar con una prueba que `amount = 0` falla
- [x] 5.2 Implementar `CashMovementCategoryService.Index()`. Verificar con prueba
- [x] 5.3 Implementar `CashMovementService.Index()` (del turno abierto; `[]` si la caja está cerrada) y `CashMovementService.Store(StoreCashMovementRequest)`. Verificar con pruebas todos los escenarios del spec `cash-movements`
- [x] 5.4 Implementar `cashmovements.ShiftTotalsReader` (ingresos y egresos por turno, con una query). Verificar con prueba

## 6. Devoluciones (`internal/returns`)

- [x] 6.1 Crear `migrations/0005_sale_returns.sql` con `sale_return` y `sale_return_item`. Verificar con una prueba que se rechaza la misma línea de venta repetida en una devolución
- [x] 6.2 Implementar `ReturnReasonService.Index()` y `InvoiceService.Index(limit)`. Verificar con pruebas «Listado» y «Límite»
- [x] 6.3 Implementar `InvoiceService.Show(searchText)`: normaliza el texto, trae la factura con `SaleReader` y le suma `returnedQuantity` con una query `IN`; si no existe, devuelve `null`. Verificar con pruebas «Formatos equivalentes», «Factura inexistente» y «Ya devuelto»
- [x] 6.4 Implementar `SaleReturnService.Store(StoreSaleReturnRequest)`: valida, trae los ítems de la venta en una query, exige que sean de la misma factura, compara con lo disponible y guarda cabecera e ítems en una transacción. Verificar con pruebas todos los escenarios de «Registrar devolución»
- [x] 6.5 Implementar `SaleReturnService.Index()` con `invoiceNumber` sacado de `SaleReader.FindInvoiceNumbersBySaleItemIDs`, y `returns.ShiftTotalsReader` (reembolsos por medio). Verificar con pruebas «Turno nuevo» y «Venta de un turno anterior»

## 7. Semilla y cableado

- [x] 7.1 Crear `migrations/0006_seed.sql` con las categorías, productos, sugerencias, cajas, cajero y categorías de movimiento de `backend.mock.js`, con los mismos ids. Verificar con una prueba que una base nueva tiene 4 categorías, 12 productos, 2 cajas, 1 cajero y 9 categorías de movimiento
- [x] 7.2 Reescribir `main.go` (design D2): abrir y migrar la base, crear Stores, Readers y Services, `SetContext` en `OnStartup`, cerrar la base en `OnShutdown`, y poner solo los Services en `Bind`; si el arranque falla, mostrar el error y terminar. Verificar que `go vet ./...` y `go build ./...` pasan
- [x] 7.3 Ejecutar `wails generate module` y verificar que existen los bindings en `frontend/wailsjs/go/{catalog,shifts,sales,cashmovements,returns}/`

## 8. Frontend

- [x] 8.1 Crear `frontend/src/services/backend.wails.js` con las 19 funciones del contrato. Incluye un helper que convierte el JSON de `DomainError` en `Error(message)` con `code` (design D9) y el paso de argumentos sueltos a Requests (D10). Verificar que `npm run build` compila
- [x] 8.2 Cambiar el import de `backend.js` a `./backend.wails.js` y quitar `getSampleCashCount` del destructuring. Verificar que `npm run build` compila
- [x] 8.3 Quitar la demo del arqueo: `loadSampleCashCount` de `stores/shift.js`, el `@load-example` y `loadSampleCount` de `components/shift/CloseShiftForm.vue`, y el botón y el emit `load-example` de `components/shift/CashCountTable.vue`. Verificar que `grep -rn "getSampleCashCount\|load-example\|SampleCount" frontend/src` no encuentra nada
- [x] 8.4 Guardar una copia de respaldo de `backend.mock.js` fuera de `frontend/` y borrarlo. Verificar que `grep -rn "backend.mock" frontend/src` no encuentra nada y que `npm run build` compila
- [x] 8.5 Actualizar `CLAUDE.md` y `README.md`:
  - quitar `npm run dev` con el backend simulado y `backend.mock.js`;
  - documentar `backend.wails.js`, la ruta de `pos.db` y cómo empezar de cero;
  - verificar que ya no se menciona el mock.

## 9. Integración

- [x] 9.1 `go vet ./...` y `go test ./...` pasan completos
- [x] 9.2 Recorrido completo en `wails dev`. Verificar que todo se ve igual que con el mock y sin errores en la consola de http://localhost:34115:
  1. abrir caja;
  2. vender en efectivo con cambio, con datáfono, por transferencia y mixto (indicadores y factura avanzan);
  3. sugerencias al armar el carrito;
  4. registrar un ingreso y un egreso;
  5. devolver parte de una factura en efectivo;
  6. cerrar caja: la auditoría coincide con el esperado calculado a mano y aparece el último cierre;
  7. reiniciar la app: los datos persisten.
- [x] 9.3 `wails build` sin errores y `./build/bin/pos` arranca y crea `~/.config/pos/pos.db` con las tablas esperadas, comprobado con `sqlite3 ~/.config/pos/pos.db '.tables'`

## Workflow follow-up

- Archivar el change con `openspec archive implement-go-backend` cuando todo esté verificado, para pasar los specs a `openspec/specs/`.
