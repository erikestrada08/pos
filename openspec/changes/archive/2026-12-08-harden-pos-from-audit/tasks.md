# Tasks

Antes de tocar código Go, cargar la skill `go-wails-coding-standards` (regla obligatoria de `CLAUDE.md`). Cada grupo termina con `go vet ./... && go test -race ./...` en verde.

## 1. Base común en `domain` y `database`

- [x] 1.1 Crear `internal/domain/money.go`. Debe tener `MaxItemQuantity`, `MaxMoneyAmount`, `IsValidQuantity`, `IsValidMoneyAmount`, `MultiplyMoney`, `AddMoney` y `ErrAmountOutOfRange`. Verificar con `internal/domain/money_test.go`:
  - el desbordamiento `12000 × 576460752303423489` devuelve error;
  - los límites 9999 y 1.000.000.000 son válidos y 10000 y 1.000.000.001 no lo son.
- [x] 1.2 Crear `internal/domain/permissions.go` con los 5 `PermissionCode` del catálogo usados en escrituras. Agregar `ErrInternal` (`INTERNAL_ERROR`, «Ocurrió un error, intenta de nuevo») en `internal/domain/errors.go`. Verificar con una prueba que compara los códigos con las filas de la tabla `permission` de una base migrada.
- [x] 1.3 Crear `internal/database/querier.go` con la interfaz `Querier`. Verificar con un `var _ Querier = (*sql.DB)(nil)` y otro para `*sql.Tx` en `querier_test.go`.
- [x] 1.4 Permisos del archivo de base (D9) en `internal/database/database.go`: carpeta `0700` con `Chmod` aunque ya exista, y archivo `0600` antes de `sql.Open`. Verificar con `database_test.go`:
  - una base nueva queda con `0600` y su carpeta con `0700`;
  - una base creada antes con `0644` queda con `0600` al abrirla.

## 2. Migración `0008_hardening.sql`

- [x] 2.0 Hacer que `database.Migrate` desactive las llaves foráneas, verifique con `PRAGMA foreign_key_check` antes de cada `Commit` y las reactive siempre al final (D5b). Verificar en `database_test.go`:
  - después de `Migrate`, `PRAGMA foreign_keys` vale 1, también cuando una migración falla;
  - una migración de prueba que deja una llave foránea rota se revierte.
- [x] 2.1 Escribir `internal/database/migrations/0008_hardening.sql` (D5):
  - `sale_return` recreada con `refund_method` que admite `exchange` y `sale_id NOT NULL` con índice, llenado desde `sale_return_item`;
  - columnas de totales en `shift`, llenadas para los turnos cerrados;
  - triggers de cantidad, montos, devolución por encima de lo vendido y segundo turno abierto.

  Verificar con `go test ./internal/database/...`:
  - la migración aplica sobre una base nueva y sobre una base con datos de 0001–0007;
  - una base con devoluciones conserva todas sus filas de `sale_return_item` y cada `sale_return.sale_id` correcto.
- [x] 2.2 Agregar a `internal/database/database_test.go` una prueba por trigger que inserte con SQL directo y espere el `ABORT`. Verificar que las 5 pasan.
- [x] 2.3 Actualizar `docs/data-model.md` con las columnas nuevas, los triggers y los topes. Verificar que el diagrama entidad-relación muestra `sale_return.sale_id` y las columnas de totales en `shift`.

## 3. Permisos en el backend (C1)

- [x] 3.1 En `internal/auth`:
  - reemplazar `ActingUserReader.FindActingUserID` por `FindActingUserWith(ctx, permission)`;
  - agregar `ErrPermissionDenied` (`AUTH_PERMISSION_DENIED`).

  Verificar en `auth_test.go`: con permiso devuelve el usuario, sin permiso devuelve `AUTH_PERMISSION_DENIED`, sin sesión devuelve `AUTH_SESSION_REQUIRED`.
- [x] 3.2 Actualizar las interfaces `ActingUserFinder` y las llamadas en `sales`, `cashmovements`, `returns` y `shifts` (abrir y cerrar), cada una con su permiso. Verificar con una prueba por módulo: un rol sin el permiso recibe `AUTH_PERMISSION_DENIED` y la tabla correspondiente no cambia.
- [x] 3.3 Ajustar `main.go` y `main_test.go` a la firma nueva. Verificar con `go build ./... && go test ./...`.

## 4. Login: formato, intentos y tiempo uniforme (A3)

- [x] 4.1 Validar la cédula con `^[0-9]{5,15}$` y agregar `ErrDocumentInvalidFormat` («La cédula debe tener entre 5 y 15 dígitos»). Verificar en `auth_test.go` con `12a45`, `1234` y 16 dígitos.
- [x] 4.2 Crear `internal/auth/attempts.go` con `LoginThrottle` (5 fallos, 5 minutos, borrado de entradas vencidas) y `ErrTooManyAttempts`. Conectarlo en `SessionService.Store` y en `main.go`. Verificar en `auth_test.go`, con el `Clock` falso:
  - el quinto fallo bloquea;
  - un PIN correcto durante el bloqueo es rechazado;
  - a los 5 minutos se puede entrar y el conteo vuelve a cero;
  - otra cédula no se afecta.
- [x] 4.3 Agregar la constante `decoyPinHash` y compararla cuando la cédula no existe o el usuario está inactivo. Verificar con una prueba que un hash señuelo inyectable se usa cuando la cédula no existe.

- [x] 4.4 Agregar `maskAllButLast(text, visibleTailLength, maskCharacter)` a `frontend/src/utils/format.js`, los íconos `eye`/`eyeOff` a `AppIcon.vue`, y el componente genérico `components/base/MaskedInput.vue` según D11 (Options API, `name` y `emits` declarados, sin `ref()` ni composables). Verificar con `cd frontend && npm run build`, y que `maskAllButLast('1000000001', 4, '•')` da `••••••0001` y `maskAllButLast('123', 4, '•')` da `123`.
- [x] 4.5 Usar `MaskedInput` en `LoginForm.vue` para la cédula (`visibleTailLength` 4). Verificar a mano en `wails dev`:
  - la cédula precargada se ve `••••••0001`;
  - escribir `12345678` muestra `••••5678`;
  - Backspace borra el último dígito, y pegar `1000000001` funciona;
  - mantener presionado el ojo (mouse y Espacio) muestra la cédula y soltarlo o salir del botón la oculta;
  - el login entra con la cédula real.

## 5. Sesión con duración máxima (B4)

- [x] 5.1 Agregar `startedAt` y `maxSessionDuration = 12 * time.Hour` a `ActiveSession`. Verificar en `auth_test.go` con el `Clock` falso: con actividad cada minuto, a las 11 h la sesión sigue y a las 12 h responde `AUTH_SESSION_REQUIRED`.

## 6. Ventas: topes, cambio y atomicidad (C2, M3, M4, A2, R4)

- [x] 6.1 En `internal/sales/requests.go`:
  - topes de líneas (200), de cantidad por producto sumada, de montos y de referencia (64);
  - `CashReceived` en lugar de `ChangeGiven`;
  - plataforma obligatoria si `Payments.Transfer > 0`.

  Verificar en `sales_test.go` con los escenarios del delta `specs/sales/spec.md`: cantidad gigante, dos líneas de 6000, límite de 9999, efectivo recibido insuficiente, mixto sin plataforma, `cashReceived` con tarjeta, referencia de 65 caracteres.
- [x] 6.2 Pasar `totalOf` a `MultiplyMoney`/`AddMoney` y calcular `ChangeGiven = CashReceived − Payments.Cash` en `buildSaleFrom`. Verificar con los escenarios «Pago mixto con cambio» (10000) y «Efectivo con cambio» (26000).
- [x] 6.3 Insertar el encabezado con `INSERT … SELECT … WHERE shift.status = 'open'` y devolver `shifts.ErrRegisterClosed` si no se insertó ninguna fila. Calcular `nextInvoiceNumber` como `sale.ID + 1`. Verificar con una prueba que cierra el turno entre `findAttribution` y `InsertSale` (Store directo) y espera «La caja está cerrada» sin filas nuevas.
- [x] 6.4 Frontend:
  - `services/backend.wails.js` y `backend.js`: `createSale` envía `cashReceived`;
  - `stores/cart.js`: ajustar el comentario del contrato;
  - `components/payment/PaymentModal.vue`: envía el efectivo entregado (en efectivo y en mixto).

  Ejecutar `wails generate module`. Verificar con `cd frontend && npm run build` y probando en `wails dev` una venta en efectivo con cambio y una mixta: el cambio mostrado coincide con la respuesta del backend.

## 7. Devoluciones: tope, medio, plazo y atomicidad (A1, A4, M2, B7)

- [x] 7.1 Poner tope de 50 en `recentInvoiceLimitFrom`. Verificar en `returns_test.go` que un límite de 100000000 devuelve como máximo 50 facturas.
- [x] 7.2 Validar el plazo de 30 días (`returnWindow`) y el total > 0, con `ErrSaleReturnWindowExpired` y `ErrSaleReturnTotalInvalid`. `SaleFinder.FindItemsByIDs` trae el `created_at` de la venta con el `JOIN` existente (sin N+1). Verificar con las facturas de hace 29 y 31 días y con una línea a precio 0.
- [x] 7.3 En `returns/store.go`, dentro de una transacción:
  - encabezado condicionado a turno abierto y con `sale_id`;
  - líneas con `INSERT … SELECT … WHERE vendido − devuelto ≥ cantidad`;
  - si es en efectivo, tope por el efectivo esperado (`shifts.ExpectedCashReader` de la tarea 8.2) con `ErrSaleReturnExceedsCash` («El reembolso supera el efectivo en caja»).

  Verificar en `returns_test.go`:
  - venta con tarjeta reembolsada en efectivo con caja de 200000: aceptada, y el esperado baja a 188000;
  - reembolso de 12000 en efectivo con caja de 5000: rechazado;
  - **dos `Store` en goroutines** sobre la misma unidad: uno pasa y el otro da «Cantidad a devolver inválida».

  Esta tarea depende de 8.2: hacer primero el grupo 8, o crear el Reader aquí y reutilizarlo allá.
- [x] 7.5 Agregar `exchange` a `refundMethods` (D5c). Verificar en `returns_test.go` que una reposición se registra con `refundMethod` `exchange`, sube `returnedQuantity` y no cambia los reembolsos del turno ni el efectivo esperado.
- [x] 7.6 Crear `ReturnPolicyService.Show()` (`windowDays`) y bindearlo en `main.go`. Agregar `returnDeadline` e `isReturnable` a `InvoiceResource` (D5d). Ejecutar `wails generate module`. Verificar en `returns_test.go`:
  - con el escenario «Fecha límite», una venta del 2026-12-01T15:00:00.000Z da `returnDeadline` 2026-12-31T15:00:00.000Z;
  - `isReturnable` es falso para una factura de hace 31 días.
- [x] 7.7 Frontend de devoluciones:
  - `backend.wails.js`/`backend.js`: `getReturnPolicy`;
  - store `returns`: guarda la política;
  - `ReturnsView`: nota fija «Se aceptan devoluciones hasta N días después de la venta», con N del backend;
  - `InvoiceSearch`/`ReturnSummary`: fecha límite con `formatTime`, y aviso «Esta factura superó el plazo de devolución» con «Devolver» deshabilitado si `isReturnable` es falso;
  - `ReturnDetailsForm.vue`: opción «Reposición»;
  - `utils/format.js`: etiqueta `exchange: 'Reposición'`.

  Verificar con `cd frontend && npm run build` y en `wails dev`:
  - la nota aparece al abrir la vista;
  - una factura vieja (fecha cambiada con SQL en la base de desarrollo) muestra el aviso y no deja devolver;
  - una reposición aparece como «Reposición» en la lista del turno.
- [x] 7.4 Hacer que la lista de devoluciones del turno use `sale_return.sale_id` en lugar de `MIN(sale_item_id)`. Verificar que la prueba existente de listado sigue en verde.

## 8. Movimientos de caja: topes, nota, egreso y atomicidad (A5, M3, M5)

- [x] 8.1 Validar el monto con `IsValidMoneyAmount` y la nota (≤ 280), con `ErrCashMovementNoteTooLong`. Verificar en `cashmovements_test.go`:
  - un monto `9223372036854775807` es rechazado;
  - después de rechazarlo, `RegisterStatusService.Show` sigue respondiendo.
- [x] 8.2 Crear `shifts.ExpectedCashReader` (con `Querier`) y `CashMovementStore.Begin`. En `CashMovementService.Store`, leer el turno abierto y el efectivo esperado con el `*sql.Tx`, rechazar un `out` mayor con `ErrCashMovementExceedsCash` («El egreso supera el efectivo en caja») e insertar condicionado a turno abierto. Verificar con los escenarios de 300000 y 250000 sobre 250000, y con el ingreso sobre caja en 0.

## 9. Turnos: topes, turno único y cierre atómico (A2, B2, R3)

- [x] 9.1 Topes en `OpenShiftRequest` (base ≤ máximo, nota ≤ 280) y en `CloseShiftRequest` (cantidad por denominación ≤ 9999, monedas y base siguiente ≤ máximo). `cashCounted` y `expectedCash` usan `MultiplyMoney`/`AddMoney`. Verificar en `shifts_test.go` con base gigante y con cantidad 10000.
- [x] 9.2 Insertar el turno con `WHERE NOT EXISTS (… status = 'open')` y devolver `ErrShiftAlreadyOpen` si no se insertó ninguna fila. Verificar con dos aperturas en goroutines para cajas distintas: solo una abre.
- [x] 9.3 Hacer que `TotalsFinders` y los Readers de totales de `sales`, `cashmovements` y `returns` reciban un `database.Querier`. Reescribir `ShiftService.Update` según D3: `Begin` → `MarkOpenShiftClosed` → `findActivity(tx)` → `SaveClosingAudit` (conteo y totales del arqueo) → `Commit`. Verificar con una prueba que lanza en goroutines una venta y el cierre: si la venta quedó en el turno, su efectivo está en `cashExpected`; si no, fue rechazada con «La caja está cerrada».
- [x] 9.4 Hacer que `withLastClosing` lea los totales guardados en `shift` sin llamar a `findActivity`. Verificar con el escenario «Auditoría estable del último cierre» y comprobando que `Show` ya no consulta `sale` para el turno cerrado.

## 10. Errores internos, semilla y herramientas (B1, B3, B6, B9)

- [x] 10.1 Agregar `backendErrorFormatter` en `main.go` con `options.App.ErrorFormatter` (D7): los `DomainError` pasan tal cual aunque estén envueltos, el resto se registra con `runtime.LogError` y se convierte en `ErrInternal`. Verificar en `main_test.go`:
  - un `fmt.Errorf("x: %w", shifts.ErrRegisterClosed)` produce el JSON de `REGISTER_CLOSED`;
  - un error de SQLite produce el JSON de `INTERNAL_ERROR` sin la ruta de la base.
- [x] 10.2 Hacer que `cmd/devseed` exija `-dev` (paquete `flag`). Actualizar los comandos en `CLAUDE.md` (`go run ./cmd/devseed -dev`). Verificar en `cmd/devseed/main_test.go` que sin la bandera no se escribe nada, y que `go run ./cmd/devseed -dev` funciona dos veces seguidas.
- [x] 10.3 Ejecutar `go get golang.org/x/crypto@latest && go mod tidy`. Verificar con `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` sin hallazgos de módulo.
- [x] 10.4 Crear `scripts/security-check.sh` (vet, test -race, govulncheck, gosec `-exclude=G201`, y el `grep` de `fmt.Sprintf` permitido en `store.go`) y documentarlo en `CLAUDE.md`. Verificar que el script termina con código 0.
- [x] 10.5 Agregar a `internal/CLAUDE.md` la regla «dentro de una transacción, toda consulta usa el `*sql.Tx`» y las reglas para `hardware` (D10). Verificar que el archivo las contiene.

## 11. Verificación integral

- [x] 11.1 Ejecutar `scripts/security-check.sh` y `cd frontend && npm run build`, ambos en verde.
- [x] 11.2 Probar a mano en `wails dev` con una base nueva y `go run ./cmd/devseed -dev`:
  - venta en efectivo con cambio y venta mixta;
  - devolución en efectivo de una venta con tarjeta, una reposición, y la nota y el aviso del plazo en la vista de devoluciones;
  - cédula enmascarada y el ojo en el login;
  - retiro mayor que la caja (rechazado);
  - 5 PIN erróneos (bloqueo con su mensaje en el login);
  - cierre de turno con cuadre exacto.
- [x] 11.3 Actualizar `docs/audits/2026-12-08_17-21_auditoria.md` con una columna de estado por hallazgo («corregido en `harden-pos-from-audit`» o «decisión: sin cambio», con referencia a `design.md` D10). Verificar que todos los hallazgos tienen estado.

## Workflow follow-up

- Archivar el cambio con `openspec archive harden-pos-from-audit` cuando todas las tareas estén hechas y revisadas.
- Antes de instalar en la tienda, seguir el «Migration Plan» de `design.md` (copia de `pos.db`).
