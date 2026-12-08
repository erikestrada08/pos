# Design

## Context

Estado actual relevante (detalle y líneas en `docs/audits/2026-12-08_17-21_auditoria.md`):

- **Concurrencia.** Wails v2 atiende cada llamada del frontend en su propia goroutine (`wails/v2@v2.17.1/internal/frontend/desktop/linux/frontend.go:528`). La base usa `SetMaxOpenConns(1)`: una transacción abierta tiene la única conexión, y cualquier consulta a `*sql.DB` hecha mientras tanto **espera**. Dentro de una transacción, una consulta a `*sql.DB` se queda bloqueada para siempre.
- **Validaciones fuera de la transacción.** Ventas, movimientos y devoluciones validan «turno abierto» y «cantidad disponible» con consultas sueltas y luego graban en otra transacción. El cierre calcula los totales antes de su transacción.
- **Totales repartidos.** `shifts` no importa a nadie. Los totales del turno los aportan `sales`, `cashmovements` y `returns` a través de `shifts.TotalsFinders`, conectados en `main.go`.
- **Permisos sin uso.** `auth.ActiveSession` ya guarda `permissionCodes` en el `sessionSnapshot`, pero `ActingUserReader` solo devuelve el `UserID`.
- **Normas de código.** Todo código Go sigue la skill `go-wails-coding-standards`:
  - SQL puro en constantes, sin ORM.
  - Funciones cortas y sin `else`, sin `any` en APIs propias.
  - Errores de dominio como `DomainError`.
  - Services sin `ctx`; Stores con `ctx`.

## Goals / Non-Goals

**Goals:**
- Que toda regla de dinero se cumpla en el backend aunque el frontend sea hostil y aunque lleguen llamadas simultáneas.
- Doble defensa en lo crítico: validación en Go (mensajes de dominio claros) y triggers en SQLite (última barrera ante cualquier camino que se salte el Service).
- No cambiar la forma de las respuestas, salvo el campo de la petición de venta (`cashReceived`).

**Non-Goals:**
- Administración de usuarios y roles (pantallas, cerrar la sesión de un usuario al desactivarlo).
- Límite global de intentos de login entre cédulas distintas, y persistir los bloqueos entre reinicios.
- Paginación del catálogo (R5) y cambio de `synchronous` (R1).
- Implementar `internal/hardware`.

## Decisions

### D1. Permisos: el Reader de usuario exige el permiso
`auth.ActingUserReader` pasa a exponer `FindActingUserWith(ctx, permission domain.PermissionCode) (domain.UserID, error)`. Verifica la sesión, renueva la actividad y comprueba que `permission` esté en `snapshot.permissionCodes`. Si no está, devuelve `auth.ErrPermissionDenied` (`AUTH_PERMISSION_DENIED`). Los códigos viven en `internal/domain/permissions.go` como constantes `PermissionCode`, porque los usan `auth` y los cuatro módulos consumidores. Cada consumidor actualiza su interfaz `ActingUserFinder` y pide su permiso en `findAttribution` / `findShiftOpener` / `findShiftCloser`. Se elimina `FindActingUserID`: así ninguna operación de escritura puede olvidarse del permiso.
- *Alternativa descartada:* un middleware o *decorator* sobre los Services bindeados. Wails bindea por reflexión, así que quedaría implícito («nada mágico» en la skill) y los tests no lo verían por módulo.

### D2. Topes y aritmética de dinero en `domain`
Nuevo `internal/domain/money.go`:
- `MaxItemQuantity = 9999`, `MaxMoneyAmount = 1_000_000_000`.
- `IsValidQuantity`, `IsValidMoneyAmount`.
- `MultiplyMoney(unitPrice, quantity) (int64, error)` y `AddMoney(augend, addend) (int64, error)`, que devuelven `ErrAmountOutOfRange` si se desbordan.

Constantes de módulo: `maxSaleLines = 200`, `maxNoteLength = 280`, `maxReferenceLength = 64`, cédula `^[0-9]{5,15}$`, `maxRecentInvoices = 50`. Los `totalOf` de `sales` y `returns`, `cashCounted` y `expectedCash` de `shifts` pasan a devolver `(int64, error)`.
- *Por qué estos topes:* 9.999 unidades y $1.000 millones están muy por encima de cualquier operación real de la tienda, y su producto (≈10¹³) queda lejos de `MaxInt64` (≈9,2×10¹⁸). Con eso, los `SUM` de SQLite tampoco pueden desbordarse en la vida útil de una base.

### D3. Atomicidad: transacción explícita y `database.Querier`
Nuevo `internal/database/querier.go`:

```go
type Querier interface {
	ExecContext(ctx context.Context, query string, arguments ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, arguments ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, arguments ...any) *sql.Row
}
```

`*sql.DB` y `*sql.Tx` ya lo cumplen (es una interfaz de la librería estándar con `any` permitido por la skill).

- **Ventas, movimientos y devoluciones:** el encabezado se inserta con `INSERT … SELECT … FROM shift WHERE shift.id = ? AND shift.status = 'open'`. Si `RowsAffected() == 0`, se devuelve `shifts.ErrRegisterClosed`. Es una sola sentencia, sin nuevas dependencias.
- **Devoluciones:** dentro de la misma transacción del encabezado:
  - Cada línea se inserta con `INSERT … SELECT … WHERE vendido − devuelto ≥ cantidad` (ver auditoría A1). Si `RowsAffected() == 0`, la respuesta es `ErrSaleReturnQuantityInvalid` y se hace rollback.
  - Si el reembolso es en efectivo, se comprueba con el `*sql.Tx` que no supere el efectivo esperado, usando el mismo `shifts.ExpectedCashReader` de los movimientos.
  - Son una sentencia por línea dentro de una transacción (no es un N+1 de lectura). Hay pocas líneas por devolución (≤ 200).
- **Cierre de turno:** `ShiftService.Update` orquesta una transacción explícita.
  1. `transaction, err := service.store.Begin(ctx)`.
  2. `store.MarkOpenShiftClosed(ctx, transaction, closing)`: `UPDATE … WHERE status = 'open'`. Desde aquí ninguna inserción nueva entra al turno.
  3. `service.totals.findActivity(ctx, transaction, shiftID)`: los `TotalsFinders` reciben un `database.Querier`.
  4. `store.SaveClosingAudit(ctx, transaction, closedShift, activity, cashCountLines)`.
  5. `Commit`.

  Así se respeta R2: dentro de la transacción solo se usa el `*sql.Tx`.
- **Egreso ≤ efectivo de la caja (M5):** `CashMovementService.Store` abre la transacción con `store.Begin(ctx)`. Lee el turno abierto y el efectivo esperado con el `*sql.Tx`, a través de un nuevo `shifts.ExpectedCashReader` (construido en `main.go` con los `TotalsFinders`). Luego inserta y confirma.
- **Un solo turno abierto (B2):** `INSERT … SELECT … WHERE NOT EXISTS (SELECT 1 FROM shift WHERE status = 'open')`, más el trigger de D5.
- *Alternativas descartadas:*
  - `BEGIN IMMEDIATE` con `_txlock`: no hace falta con una conexión, y las validaciones seguirían fuera.
  - Un callback `RunInTransaction(func(tx) error)`: la skill prohíbe callbacks si no son estrictamente necesarios, y aquí basta con pasar el `*sql.Tx`.
  - Un mutex en Go por Service: no protege contra otros Services que escriben en las mismas tablas.

### D4. Cambio calculado por el backend
`StoreSaleRequest` reemplaza `ChangeGiven` por `CashReceived int64 \`json:"cashReceived"\``. Validación:
- `IsValidMoneyAmount(CashReceived)`.
- `CashReceived == 0` si el medio es `card` o `transfer`.
- `CashReceived ≥ Payments.Cash` si el medio es `cash` o `mixed`.

Cálculo: `ChangeGiven = CashReceived − Payments.Cash`. La plataforma de transferencia se exige si `Payments.Transfer > 0`, y se guarda también en ventas `mixed`. En el frontend, `PaymentModal.vue` envía el efectivo entregado (`cashReceived` en efectivo, `mixedPayments.cash` en mixto) y deja de enviar `changeGiven`. La respuesta conserva `changeGiven`.

### D5. Migración `0008_hardening.sql`
- **Se recrea `sale_return`**:
  - el `CHECK` de `refund_method` admite `exchange`;
  - se agrega `sale_id INTEGER NOT NULL REFERENCES sale (id)` con índice, llenado desde `sale_return_item → sale_item`. Simplifica el plazo de devolución y la lista del turno (deja de necesitar el `MIN(sale_item_id)`).

  En SQLite cambiar un `CHECK` exige recrear la tabla: `sale_return_new`, copia de los datos, `DROP` y `RENAME`, y se recrean los índices.
- **Totales del arqueo en `shift`** (R3), todos `INTEGER` que se llenan al cerrar: `sales_tickets`, `sales_total`, `cash_sales`, `card_sales`, `transfer_sales`, `cash_in`, `cash_out`, `cash_refunds`, `card_refunds`, `transfer_refunds`. Para los turnos ya cerrados se llenan con `UPDATE … SET … = (SELECT …)`. `RegisterStatusService.withLastClosing` los lee de la fila y deja de llamar a `findActivity`.
- **Triggers `BEFORE INSERT`** con `RAISE(ABORT, '<CODIGO>')`:
  - `sale_item.quantity > 9999`.
  - Montos de `sale` y `cash_movement.amount > 1000000000`.
  - `sale_return_item`, cuando lo devuelto más lo nuevo supera lo vendido.
  - `shift`, cuando ya existe uno con `status = 'open'`.

  Son la última barrera. El camino normal siempre falla antes en Go con su mensaje de dominio. Si un trigger salta, el error llega como `INTERNAL_ERROR` (D7) y queda en el log.
- **Actualizar `docs/data-model.md`** (fuente de verdad de las tablas).
- *Por qué triggers y no `CHECK` para los topes:* en SQLite agregar un `CHECK` exige recrear la tabla. Los triggers se agregan sin tocar los datos. Solo `sale_return` se recrea, porque su `CHECK` actual prohíbe `exchange`.

### D5b. Migrador con llaves foráneas desactivadas
Con `foreign_keys` activo, `DROP TABLE` hace un `DELETE` implícito que dispara los `ON DELETE CASCADE`. Recrear `sale_return` borraría todas las líneas de `sale_return_item`, y en 0007 recrear `shift` funcionó solo porque las bases de prueba no tenían ventas. El `PRAGMA foreign_keys` no se puede cambiar dentro de una transacción. Por eso `database.Migrate`, siguiendo el procedimiento oficial de SQLite para alterar tablas:
1. Ejecuta `PRAGMA foreign_keys = OFF` antes de las migraciones pendientes.
2. Aplica cada migración en su transacción.
3. Antes del `Commit`, ejecuta `PRAGMA foreign_key_check`; si devuelve filas, hace rollback con un error.
4. Al final, vuelve a `PRAGMA foreign_keys = ON`, también si hubo error.

Con `SetMaxOpenConns(1)` el pragma afecta a la única conexión, que es la misma que usa la app. Por eso hay que restaurarlo siempre.

### D5c. Reposición (`exchange`)
`exchange` es un valor más de `refundMethods` en `returns`.
- `FindRefundTotalsByShiftID` ya suma por `refund_method` `cash`/`card`/`transfer`, así que las reposiciones quedan fuera de los reembolsos del turno sin cambiar la consulta.
- No hay control de inventario en v1. Por eso la unidad entregada no genera una venta nueva: queda registrada la devolución con su motivo y su `item_condition`.
- La vista muestra la etiqueta «Reposición» (`utils/format.js`) y la opción en `ReturnDetailsForm.vue`.
- La nota de `ReturnSummary.vue` sobre el efectivo solo se muestra con `cash`.

### D5d. Plazo de devolución visible
- Nuevo Service bindeado sin estado `returns.ReturnPolicyService.Show() ReturnPolicyResource{WindowDays}`, en el mismo estilo que `ReturnReasonService`. Lo consume el store `returns` y `ReturnsView` lo muestra como nota fija.
- `InvoiceResource` agrega `returnDeadline` (`createdAt + returnWindow`, ISO-8601) e `isReturnable` (calculado con el reloj del backend).
- `InvoiceSearch`/`ReturnSummary` muestran la fecha límite con `formatTime`. Si `isReturnable` es falso, muestran el aviso y deshabilitan «Devolver».
- El backend sigue validando el plazo al registrar (D3): la vista solo informa.

### D6. Límite de intentos y tiempo uniforme
Nuevo `internal/auth/attempts.go` con `LoginThrottle`. Usa un mutex, el `Clock` existente y un `failedAttemptsByDocumentNumber map[string]failedAttempts`. Los topes son `maxFailedAttempts = 5` y `lockoutDuration = 5 * time.Minute`. `SessionService.Store` hace, en orden:
1. `validate`.
2. `ensureNotLocked`.
3. `authenticate`.
4. `recordFailure` o `reset`, según el resultado.

Las entradas vencidas se borran al registrar un fallo, para que el mapa no crezca sin fin. Para el tiempo uniforme, una constante `decoyPinHash` (bcrypt del mismo costo que los hashes reales, generada una vez y pegada como literal) se compara cuando la cédula no existe. El error nuevo es `ErrTooManyAttempts` (`AUTH_TOO_MANY_ATTEMPTS`).
- *Alternativa descartada:* persistir los intentos en una tabla. Un reinicio de la app no es un ataque práctico desde la pantalla del POS, y agrega escrituras en cada login.

### D7. Errores internos con el `ErrorFormatter` de Wails
`options.App.ErrorFormatter` (disponible en Wails v2.17.1, `pkg/options/options.go:70`) se configura en `main.go` con un `backendErrorFormatter`, que guarda el `ctx` de `OnStartup`:
- Si `errors.As(err, &domainError)`, devuelve `domainError.Error()`. Así, de paso, quita los prefijos de `fmt.Errorf("…: %w")`.
- Si no, llama a `runtime.LogError(ctx, err.Error())` y devuelve `domain.ErrInternal.Error()`.

Un solo punto, sin tocar los 13 Services. La firma `func(error) any` la impone Wails.

### D8. Duración máxima de la sesión
`ActiveSession` guarda `startedAt` en `start()`, e `isExpired` también vence si `now − startedAt ≥ maxSessionDuration` (12 h). El frontend ya reacciona a `AUTH_SESSION_REQUIRED` mostrando el login.

### D9. Archivo de base privado
En `database.DefaultPath`, `folderPermissions = 0o700` y `os.Chmod` de la carpeta aunque ya exista. `database.Open` crea o abre el archivo con `os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)` y hace `os.Chmod(path, 0o600)` antes de `sql.Open`. SQLite hereda esos permisos para `-wal` y `-shm`. En Windows, `Chmod` solo afecta el atributo de solo lectura: no es dañino y la carpeta de usuario ya es privada.

### D10. Otros
- **R4:** `nextInvoiceNumber = FormatInvoiceNumber(int64(sale.ID) + 1)` sin consultar.
- **Semilla (B6):** paquete `flag` con `-dev`. Sin la bandera, la semilla termina con un error y el código de salida 1. Se actualizan los comandos de `CLAUDE.md`.
- **B1/B9:** `scripts/security-check.sh` ejecuta `go vet`, `go test -race`, `govulncheck` y `gosec -exclude=G201`. Agrega un `grep` que falla si algún `fmt.Sprintf` de un `store.go` interpola algo distinto de `database.Placeholders` o `database.ValueGroups`, para que excluir G201 no oculte una inyección real. También se actualiza `golang.org/x/crypto`.
- **R1, sin cambio:** se mantiene `synchronous=FULL`. En un POS, perder la última venta por un corte de luz pesa más que los milisegundos de `fsync`.
- **B5:** se conserva la cédula recordada en `localStorage` (función pedida explícitamente; D6 quita el riesgo de fuerza bruta), pero en pantalla se ve enmascarada (D11).
- **B8:** se agregan a `internal/CLAUDE.md` las reglas para `hardware` (sin `sh -c`, dispositivos de una lista blanca del backend, el cajón solo se abre como efecto de una operación grabada).
- **R2:** se agrega a `internal/CLAUDE.md` la regla «dentro de una transacción, toda consulta usa el `*sql.Tx`».

### D11. Cédula enmascarada en el login
Nuevo componente genérico `components/base/MaskedInput.vue`, sin lógica de negocio, en Options API con `name`, `props` (`modelValue`, `visibleTailLength`, `maskCharacter`, más los de `BaseInput`) y `emits` (`update:modelValue`).
- **Valor real y valor mostrado separados.** El `<input>` muestra el valor enmascarado, calculado por una función pura `maskAllButLast(text, visibleTailLength, maskCharacter)` en `utils/format.js`. Como el texto en pantalla no es el valor real, la edición se maneja en `beforeinput` con `preventDefault`:
  - `insertText` e `insertFromPaste` agregan solo dígitos al final;
  - `deleteContentBackward` borra el último;
  - `deleteContentForward` y las selecciones borran todo.

  El cursor siempre queda al final. Es suficiente para una cédula numérica.
- **Botón de ojo** (`AppIcon`; se agregan los íconos `eye` y `eyeOff` a `PATHS`), `type="button"`. Muestra el valor real con `pointerdown` y lo oculta con `pointerup`, `pointerleave`, `pointercancel` y `blur`. Para teclado, lo mismo con `keydown`/`keyup` de Espacio y Enter. Lleva `aria-pressed` y `aria-label` «Mantén presionado para ver la cédula». `pointerdown` llama a `preventDefault` para no quitarle el foco al campo.
- `LoginForm.vue` reemplaza `BaseInput` por `MaskedInput` con `visibleTailLength = 4`. El valor real sigue en `documentNumber`, así que el envío y el recordar la cédula no cambian.
- *Alternativa descartada:* `type="password"` oculta todos los dígitos y no deja ver los últimos 4. `-webkit-text-security` tampoco permite mostrar una parte.

## Risks / Trade-offs

- [Los Stores cambian de firma (`Querier`, `Begin`) en cuatro módulos] → Se hace módulo por módulo, cada uno con sus pruebas en verde antes de seguir. `go vet` y la compilación detectan los usos olvidados.
- [Un usuario de desarrollo sin todos los permisos ya no puede operar] → La semilla da los 6 permisos al «Cajero jefe». Las pruebas crean roles a medida con `databasetest`.
- [Los triggers duplican reglas de Go y pueden divergir] → Una prueba por trigger que inserte directo con SQL y espere el `ABORT`. Los topes viven en una sola constante de Go, y la migración usa los mismos números (documentados juntos en `docs/data-model.md`).
- [El cambio de contrato de `createSale` rompe un frontend desactualizado] → Frontend y backend se despliegan en el mismo binario. Hay que regenerar los bindings (`wails generate module`) en la misma tarea.
- [Permitir cualquier medio de reembolso deja abierto el reembolso en efectivo de una venta pagada con tarjeta] → Se mitiga con el permiso `sale_return.manage` (C1), con el tope por la caja (D3) y con que cada devolución queda a nombre del usuario. Si hace falta, más adelante se puede agregar un reporte de reembolsos con un medio distinto al de la venta.
- [Recrear `sale_return` con las llaves foráneas desactivadas] → `PRAGMA foreign_key_check` antes del `Commit`, y una prueba que migra una base con devoluciones y verifica que se conservan todas las líneas de `sale_return_item`.
- [Enmascarar con `beforeinput` puede comportarse distinto en WebKitGTK] → Se prueba a mano en `wails dev` (Linux, WebKitGTK 4.1): escribir, borrar, pegar y la cédula precargada.
- [La ventana de 30 días es una regla de negocio supuesta] → Es una constante (`returnWindow`). Cambiarla no afecta el diseño.
- [Un trigger que bloquea un segundo turno abierto rompe una base de desarrollo que ya tenga dos] → La migración no lo valida retroactivamente. Si existen dos turnos abiertos, se cierra el más nuevo a mano antes de actualizar (anotado en el plan de migración).

## Migration Plan

1. Antes de instalar la versión nueva en la tienda, copiar `pos.db` (con la app cerrada).
2. Al arrancar, la migración `0008` se aplica sola en una transacción: columnas, llenado de datos históricos y triggers. Si falla, la transacción se revierte y la app no arranca. Se restaura la copia y se vuelve a la versión anterior.
3. Las bases de desarrollo migran igual. Si alguna tiene dos turnos abiertos, cerrar uno con `UPDATE shift SET status = 'closed' …` antes de arrancar.
4. No hay vuelta atrás automática de la migración. La reversión es restaurar la copia del paso 1.
5. Después de desplegar, marcar en `docs/audits/2026-12-08_17-21_auditoria.md` cada hallazgo como corregido, con referencia a este cambio.
