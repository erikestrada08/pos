# Tasks

> **Antes de empezar:** archivar `implement-go-backend` (`cash-shifts` debe existir en `openspec/specs/`).
> Todo el código Go sigue la skill `go-wails-coding-standards`.

```mermaid
flowchart LR
    G1["1 · 🗄️ Migración"] --> G2["2 · 🔐 Módulo auth"]
    G2 --> G3["3 · 💤 Suspensión"]
    G2 --> G4["4 · 🧾 Atribución en módulos"]
    G3 & G4 --> G5["5 · 🔌 main.go + semilla"]
    G5 --> G6["6 · 🔗 Contrato frontend"]
    G6 --> G7["7 · 🖥️ Login y bloqueo UI"]
    G7 --> G8["8 · ✅ Integración"]
```

## 1. 🗄️ Base de datos

- [x] 1.1 Crear `internal/database/migrations/0007_auth.sql` con `role`, `permission`, `role_permission`, `user`, `session_setting`, el catálogo de 6 permisos y la fila por defecto (5 min, bloquear al suspender). Verificar: `go test ./internal/database/...`
- [x] 1.2 En la misma migración: reconstruir `shift` (`cashier_id` → `opened_by_user_id`, más `closed_by_user_id`, con sus índices), agregar `user_id` con índice a `sale`, `cash_movement` y `sale_return`, y hacer `DROP TABLE cashier`. Verificar: la migración aplica sobre una base nueva sin errores
- [x] 1.3 Actualizar `internal/database/database_test.go` (sin `cashier`; `permission` = 6, `session_setting` = 1, `role` = 0, `user` = 0) y verificar que `go test ./internal/database/...` pasa
- [x] 1.4 Actualizar `docs/data-model.md` con las entidades y relaciones nuevas, sin `cashier` y con la nota de `user_id` nullable. Verificar que el diagrama Mermaid se renderiza

## 2. 🔐 Módulo `internal/auth`

- [x] 2.1 Agregar `type UserID int64` en `internal/domain` y verificar que `go build ./...` compila
- [x] 2.2 Pasar `golang.org/x/crypto` a dependencia directa (`go mod tidy`) y verificar que aparece en el bloque `require` directo de `go.mod`
- [x] 2.3 Crear `models.go`, `errors.go` (`AUTH_INVALID_CREDENTIALS`, `AUTH_PIN_INVALID_FORMAT`, `AUTH_DOCUMENT_REQUIRED`, `AUTH_SESSION_REQUIRED`), `requests.go` (`StoreSessionRequest.validate`: cédula no vacía y PIN de 4 dígitos) y `resources.go` (`SessionResource`, `UserResource` con iniciales calculadas). Verificar con pruebas de `validate` y de iniciales («Juan Pérez Gómez» → «JP»)
- [x] 2.4 Crear `store.go` con `FindActiveUserByDocumentNumber`, `FindPermissionCodesByRoleID` (una sola query con JOIN) y `FindSessionSetting`. Verificar con pruebas que usan `databasetest.OpenMigrated` y fixtures con ids ≥ 101
- [x] 2.5 Crear `session.go` (`ActiveSession` con mutex, la interfaz `Clock` y la hora de pared) y verificar con pruebas de inicio, `touch` y vencimiento usando un reloj falso
- [x] 2.6 Crear `services.go` con `SessionService` (`SetContext`, `Store`, `Show`, `Update`, `Destroy`) y comparación bcrypt. Verificar con pruebas: login correcto, PIN malo, usuario inactivo o eliminado (el mismo error), `Show` sin sesión → `AUTH_SESSION_REQUIRED`, y que el PIN y el hash no aparecen en la respuesta
- [x] 2.7 Crear `readers.go` con `ActingUserReader.FindActingUserID`, que renueva la actividad. Verificar con pruebas: sin sesión, sesión vencida y sesión vigente

## 3. 💤 Detección de suspensión

- [x] 3.1 Crear `suspend.go` con `SuspendWatcher` (tick de 5 s y salto de hora de pared > 30 s). Si `lock_on_suspend` está activo, cierra la sesión y emite `session:locked` con `"suspend"`. Verificar con una prueba que simula el salto con el reloj falso y comprueba que la sesión termina, y que no termina si `lock_on_suspend = 0`

## 4. 🧾 Atribución en los módulos existentes

- [x] 4.1 `shifts`:
  - quitar `Cashier`, `CashierID`, `FindActiveCashier` y `ErrCashierNotFound`;
  - declarar `ActingUserFinder`;
  - `Store` guarda `opened_by_user_id` y `Update` guarda `closed_by_user_id`;
  - `ShiftResource.cashier` sale de un JOIN a `user`;
  - `RegisterStatusResource` sin `cashier`.

  Verificar: `go test ./internal/shifts/...` con un finder falso, incluido el escenario «cierra un usuario distinto al que abrió»
- [x] 4.2 `sales`: declarar `ActingUserFinder` e insertar `sale.user_id`. Verificar: `go test ./internal/sales/...` comprueba el `user_id` guardado y el rechazo sin sesión
- [x] 4.3 `cashmovements`: lo mismo con `cash_movement.user_id`. Verificar: `go test ./internal/cashmovements/...`
- [x] 4.4 `returns`: lo mismo con `sale_return.user_id`. Verificar: `go test ./internal/returns/...`

## 5. 🔌 Cableado y semilla

- [x] 5.1 En `main.go`:
  - agregar el store de `auth` en `moduleStores`;
  - agregar `ActingUserReader` en `moduleReaders`, pasado a los 4 servicios;
  - bindear `SessionService`;
  - arrancar `SuspendWatcher` en `OnStartup`.

  Verificar: `go vet ./...` limpio
- [x] 5.2 Actualizar `main_test.go`: agregar el servicio a `application` y a `assignService`, sembrar un usuario e iniciar sesión antes del recorrido. Verificar que `TestFullShiftJourneyMatchesTheFrontendContract` pasa
- [x] 5.3 Crear `cmd/devseed/dev_seed.sql` (rol «Cajero jefe» con todos los permisos y usuario «Juan Pérez Gómez» `1000000001`/`1234` con hash bcrypt literal, `INSERT OR IGNORE`) y `cmd/devseed/main.go`. Verificar: `go run ./cmd/devseed` dos veces deja 1 rol y 1 usuario
- [x] 5.4 Actualizar `CLAUDE.md` (módulo `auth`, `go run ./cmd/devseed`, credenciales de prueba, borrar `pos.db` tras este cambio) y verificar que los comandos documentados corren tal cual

## 6. 🔗 Contrato con el frontend

- [x] 6.1 Correr `wails generate module` y verificar que existe `frontend/wailsjs/go/auth/SessionService.js`
- [x] 6.2 En `backend.wails.js`, agregar `login`, `getSession`, `touchSession`, `logout` y `onSessionLocked` (con `EventsOn` de `wailsjs/runtime`), y reexportarlos en `backend.js`. Verificar: `cd frontend && npm run build`
- [x] 6.3 Crear `stores/session.js` (state, `hasPermission`, `login`, `restore`, `lock(reason)` y `touch` limitado a una llamada cada 30 s) y hacer que `ui.showError` bloquee ante `AUTH_SESSION_REQUIRED`. Verificar en la app: un error de sesión lleva al login en vez de mostrar un toast
- [x] 6.4 Quitar `cashier` de `stores/shift.js`. `UserBadge`, `OpenShiftForm` y `CloseShiftForm` pasan a leer de `session`. Verificar: `npm run build` sin errores y el nombre visible en el encabezado y en los formularios del turno

## 7. 🖥️ Login y bloqueo en la interfaz

- [x] 7.1 Crear `components/base/PinInput.vue` (Options API, 4 casillas, solo dígitos, emite `update:modelValue` y `complete`). Verificar en la app: no acepta letras ni más de 4 dígitos
- [x] 7.2 Crear `components/login/LoginForm.vue` y `layouts/LoginLayout.vue` según el boceto de `design.md` (D6), con el aviso según `lockReason`. Verificar en la app: Enter envía, el error aparece en línea y el PIN se limpia tras un fallo
- [x] 7.3 En `App.vue`, dejar `AppLayout` siempre montado con `LoginLayout` como capa encima (`v-if="!isAuthenticated"`), llamar a `restore()` al montar y suscribirse a `onSessionLocked`. En `AppLayout`, poner la guarda `!isAuthenticated` en F2, F9 y Esc, y hacer `loadShift` al desbloquear. Verificar: al arrancar se ve el login; al desbloquear, DevTools muestra solo la llamada `getRegisterStatus` y no hay parpadeo
- [x] 7.4 Crear `utils/idle.js` (`startIdleWatch`/`stopIdleWatch`): listeners pasivos que solo asignan `lastActivityAt`, más un único `setInterval` de 5 s para inactividad, salto de reloj y `touchSession` como mucho cada 30 s. Usarlo en `AppLayout` según `isAuthenticated` y agregar el botón 🔒 «Bloquear» en `UserBadge`. Verificar:
  - con `idle_timeout_minutes = 1`, la app se bloquea al minuto;
  - en el panel Performance de DevTools, mover el mouse 10 s no genera renders de Vue ni tareas largas.
- [x] 7.5 Actualizar `docs/use-cases.md` con el caso de uso de iniciar sesión y bloquear (diagrama y tabla Pre/Flujo). Verificar que el Mermaid se renderiza

## 8. ✅ Integración de punta a punta

- [x] 8.1 Correr `go vet ./...`, `go test ./...` y `cd frontend && npm run build`, y verificar que los tres pasan
- [x] 8.2 Prueba manual con `wails dev` del escenario completo, y verificar cada paso:
  1. Ana entra y agrega productos al carrito.
  2. La app se bloquea por inactividad.
  3. Beto entra y ve el mismo carrito.
  4. Beto cobra, y en la BD `sale.user_id` es el de Beto.
  5. F9 no hace nada mientras está bloqueado.
- [x] 8.3 Prueba manual de suspensión: suspender el PC 1 minuto y reanudar. Verificar que aparece el login con «Sesión bloqueada por suspensión del equipo»
- [x] 8.4 Correr `openspec validate add-pin-login-roles --strict` y verificar que pasa

## Workflow follow-up

- Archivar `add-pin-login-roles` cuando esté revisado.
- En otro cambio: ocultar los botones según `hasPermission` y hacer cumplir los permisos en el backend.
