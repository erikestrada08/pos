# Design

## Context

Ver `proposal.md` (Why) y los specs `user-auth`, `access-control`, `session-lock` y `cash-shifts`.
Estado actual relevante:

| Pieza | Hoy |
|---|---|
| Persona que opera | `cashier`. `FindActiveCashier` toma el primero (`ORDER BY id LIMIT 1`) |
| Turno | `shift.cashier_id NOT NULL REFERENCES cashier` |
| Venta / movimiento / devolución | Solo `shift_id`; no se sabe quién la hizo |
| Migraciones | `database.Migrate` aplica al arrancar los `.sql` embebidos que faltan en `schema_migration` |
| Frontend | `App.vue` → `AppLayout`. Sin rutas protegidas. `shift.cashier` alimenta a `UserBadge` |
| Reglas | Skill `go-wails-coding-standards`, Options API, sin composables, `main.go` como único cableado |

## Goals / Non-Goals

**Goals:**
- Un módulo `auth` autocontenido. Los demás módulos solo conocen una interfaz mínima, `ActingUserFinder`.
- El backend como autoridad sobre la vigencia de la sesión. El frontend solo ayuda a la experiencia.
- Bloquear sin perder el estado del POS.

**Non-Goals:**
- Hacer cumplir permisos en el backend. Por ahora solo se exponen; se aplican en otro cambio.
- Varias sesiones simultáneas o varios equipos: la v1 tiene un equipo y una sesión.
- Pantalla para administrar usuarios y roles.

## Decisions

### D1 · Vista general de la arquitectura

```mermaid
flowchart TB
    subgraph FE["🟩 Frontend (Vue · Options API)"]
        APP["App.vue"]
        LL["LoginLayout<br/>+ LoginForm + PinInput"]
        AL["AppLayout<br/>(idle watch · hotkeys)"]
        SS[("stores/session")]
        BJS["services/backend.js"]
        APP -->|"!isAuthenticated"| LL
        APP -->|"isAuthenticated"| AL
        LL & AL --> SS --> BJS
    end

    subgraph GO["🟦 Backend Go"]
        SVC["auth.SessionService<br/>Store · Show · Update · Destroy"]
        ACT["auth.ActiveSession<br/>(memoria + mutex)"]
        RDR["auth.ActingUserReader"]
        SW["auth.SuspendWatcher<br/>⏲️ cada 5 s"]
        ST["auth.Store"]
        SH["shifts"] & SA["sales"] & CM["cashmovements"] & RT["returns"]
        SVC --> ACT & ST
        RDR --> ACT
        SW --> ACT
        SH & SA & CM & RT -.->|"ActingUserFinder"| RDR
    end

    BJS ==>|"bindings"| SVC
    SW -.->|"📣 session:locked"| BJS
    ST --> DB[("🗄️ SQLite")]
```

### D2 · Modelo de datos (migración `0007_auth.sql`)

```mermaid
erDiagram
    role ||--o{ user : "tiene"
    role ||--o{ role_permission : "concede"
    permission ||--o{ role_permission : "se otorga en"
    user ||--o{ shift : "abre / cierra"
    user ||--o{ sale : "cobra"
    user ||--o{ cash_movement : "registra"
    user ||--o{ sale_return : "registra"
    register ||--o{ shift : "opens"

    role {
        integer id PK
        text name "NOT NULL, UNIQUE WHERE deleted_at IS NULL"
        text created_at "NOT NULL DEFAULT now"
        text updated_at "NOT NULL DEFAULT now"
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
        text pin_hash "NOT NULL (bcrypt)"
        integer is_active "NOT NULL DEFAULT 1, CHECK IN (0,1)"
        text created_at "NOT NULL DEFAULT now"
        text updated_at "NOT NULL DEFAULT now"
        text deleted_at "NULL = active"
    }
    session_setting {
        integer id PK "CHECK id = 1"
        integer idle_timeout_minutes "NOT NULL DEFAULT 5, CHECK > 0"
        integer lock_on_suspend "NOT NULL DEFAULT 1, CHECK IN (0,1)"
    }
    shift {
        integer opened_by_user_id FK "NOT NULL, IDX (antes cashier_id)"
        integer closed_by_user_id FK "NULL"
    }
    sale {
        integer user_id FK "IDX (ADD COLUMN)"
    }
    cash_movement {
        integer user_id FK "IDX (ADD COLUMN)"
    }
    sale_return {
        integer user_id FK "IDX (ADD COLUMN)"
    }
```

**Pasos de la migración**, en una sola transacción, como ya hace `applyMigration`:

```mermaid
flowchart LR
    A["CREATE role · permission<br/>role_permission · user<br/>session_setting"] --> B["INSERT catálogo<br/>6 permisos<br/>+ fila session_setting"]
    B --> C["CREATE shift_new<br/>(opened_by / closed_by)"]
    C --> D["INSERT … SELECT<br/>shift → shift_new"]
    D --> E["DROP shift<br/>RENAME shift_new → shift<br/>+ índices"]
    E --> F["ALTER sale · cash_movement<br/>sale_return ADD user_id<br/>+ índices"]
    F --> G["DROP cashier"]
```

| Decisión | Por qué | Alternativa descartada |
|---|---|---|
| Reconstruir `shift` | SQLite no permite `DROP COLUMN` sobre una columna con FK | Conservar `cashier` ligado a `user`: serían dos tablas para la misma persona |
| `ADD COLUMN user_id` nullable en venta, movimiento y devolución | SQLite no admite `NOT NULL` + `REFERENCES` en `ADD COLUMN` con FK activas. El backend siempre lo llena | Reconstruir 3 tablas más, que tienen hijas (`sale_item`, `sale_return_item`): mucho SQL de alto riesgo |
| Catálogo de permisos y `session_setting` **en la migración** | El código depende de esos códigos y valores: son del sistema, no datos de prueba | Ponerlos en la semilla de desarrollo: la producción quedaría sin permisos |
| `session_setting` con una sola fila (`CHECK id = 1`) | Columnas tipadas y con `CHECK`, sin parsear strings | Una tabla genérica clave/valor: sin tipos ni validación |
| Tabla `user` en singular | Sigue la convención actual (`register`, `shift`). `user` no es palabra reservada en SQLite | `app_user` o `users` |

### D3 · Flujo de inicio de sesión (backend)

```mermaid
flowchart TD
    S(["SessionService.Store(request)"]) --> V{"request.validate()"}
    V -- "❌ cédula vacía / PIN ≠ 4 dígitos" --> E1["AUTH_DOCUMENT_REQUIRED<br/>AUTH_PIN_INVALID_FORMAT"]
    V -- ✅ --> F["store.FindActiveUserByDocumentNumber"]
    F -- "no existe / inactivo" --> E2["AUTH_INVALID_CREDENTIALS"]
    F -- ✅ --> P{"bcrypt.Compare<br/>(hash, pin)"}
    P -- ❌ --> E2
    P -- ✅ --> L["store.FindPermissionCodesByRoleID<br/>(1 query, JOIN)"]
    L --> C["store.FindSessionSetting"]
    C --> O["activeSession.start(user, setting, now)"]
    O --> R(["SessionResource"])
```

- El mismo error, `AUTH_INVALID_CREDENTIALS`, para «no existe», «inactivo» y «PIN malo», para no revelar qué cédulas existen.
- `bcrypt` (`golang.org/x/crypto/bcrypt`, `bcrypt.DefaultCost` = 10: unos 50–100 ms de CPU solo al iniciar sesión; **no subirlo a 12 o más**, porque en un equipo de caja modesto cada login pasaría de 300 ms) en vez de SHA-256: bcrypt trae sal y es lento a propósito. Con PINs de 4 dígitos (10⁴ combinaciones) un hash rápido se rompería al instante si alguien copia la base. bcrypt no lo hace imposible, pero sí lo frena.
- Las iniciales se calculan del `full_name` («Juan Pérez Gómez» → «JP»: las dos primeras palabras). No hay columna.

### D4 · La sesión vive en memoria del backend

```mermaid
classDiagram
    class ActiveSession {
        -mutex sync.Mutex
        -user *User
        -permissionCodes []string
        -setting SessionSetting
        -lastActivityAt time.Time
        -clock Clock
        start(user, permissions, setting)
        current() (snapshot, error)
        touch() error
        end()
        isExpired(now) bool
    }
    class Clock {
        <<interface>>
        Now() time.Time
    }
    class ActingUserReader {
        FindActingUserID(ctx) (domain.UserID, error)
    }
    class SuspendWatcher {
        Start(ctx)
        -detectSuspend(previous, now) bool
    }
    ActiveSession --> Clock
    ActingUserReader --> ActiveSession
    SuspendWatcher --> ActiveSession
```

| Decisión | Por qué |
|---|---|
| En memoria, sin tabla `session` | Hay un solo equipo y una sola ventana. Si la app se reinicia, se debe volver a entrar, y eso es lo deseable |
| `Clock` como interfaz inyectable | Las pruebas avanzan el tiempo sin `sleep`. No es un callback: es una dependencia con nombre |
| Hora de pared (`time.Now().Round(0)`) | El reloj monotónico de Go **se detiene** durante la suspensión en Linux. La hora de pared no, así que una suspensión larga también vence por inactividad |
| `FindActingUserID` renueva la actividad | Una operación real también cuenta como actividad |

**Contrato entre módulos.** Igual que con `OpenShiftFinder`, cada consumidor declara su propia interfaz:

```go
type ActingUserFinder interface {
	FindActingUserID(ctx context.Context) (domain.UserID, error)
}
```

`domain.UserID` es un tipo nuevo y compartido, para que `shifts` siga sin importar a nadie.

### D5 · Detección de suspensión

`options.Windows.OnSuspend/OnResume` **solo existe en Windows** (según la doc de Wails v2). En Linux no hay hook, así que se usa un método que funciona en los tres sistemas:

```mermaid
sequenceDiagram
    participant T as ⏲️ Ticker 5 s
    participant W as SuspendWatcher
    participant S as ActiveSession
    participant FE as 🟩 Frontend
    loop cada 5 s
        T->>W: tick
        W->>W: salto = pared(ahora) − pared(anterior)
        alt salto > 30 s 💤 (hubo suspensión)
            W->>S: end() si lock_on_suspend
            W-->>FE: EventsEmit("session:locked", "suspend")
        end
    end
```

- El umbral es de 30 s, muy por encima del tick de 5 s, para no confundir con una carga pesada.
- Si el `EventsEmit` se pierde (por ejemplo, el webview todavía está despertando), la próxima operación recibe `AUTH_SESSION_REQUIRED` y el frontend se bloquea igual. **Hay doble red.**
- El frontend también vigila el reloj: un `setInterval` compara `Date.now()`. Es un respaldo barato con la misma lógica.

### D6 · Frontend: bloquear sin perder el estado

```mermaid
flowchart LR
    subgraph PINIA["🍍 Pinia (no se toca al bloquear)"]
        CART[("cart")] ~~~ SHIFT[("shift")] ~~~ CAT[("catalog")] ~~~ UI[("ui")]
    end
    subgraph SESSION["stores/session"]
        AUTH{{"isAuthenticated"}}
    end
    APPL["🛒 AppLayout + router-view<br/>(siempre montado)"]
    LOGIN["🔐 LoginLayout<br/>(capa fixed inset-0 encima)"]
    AUTH -- false --> LOGIN
    AUTH -- "false → true" --> RELOAD["↻ solo loadShift()"]
    APPL -. lee .-> PINIA
    LOGIN -. tapa .-> APPL
```

- `App.vue` deja `AppLayout` **siempre montado** y pinta `LoginLayout` encima como una capa a pantalla completa (`v-if="!isAuthenticated"`, `fixed inset-0 z-50`). Nada se desmonta, así que el carrito, la ruta, los modales y el scroll siguen tal cual.
- Al desbloquear (un `watch` de `isAuthenticated` que pasa de `false` a `true`) **solo se recarga el turno** (`loadShift`): puede haber cambiado de estado. El catálogo, la factura y los movimientos no se recargan.
- Los handlers de F2, F9 y Esc en `AppLayout` empiezan con la guarda `if (!this.isAuthenticated) return`. Así se cumple «F9 no cobra bloqueado».

```
   Antes (v-if)                         Ahora (capa encima)
   ─────────────                         ───────────────────
   🔒 → desmonta AppLayout               🔒 → LoginLayout tapa la pantalla
   🔓 → monta AppLayout                  🔓 → quita la capa
        ↻ shift ↻ catalog                     ↻ shift
        ↻ invoice ↻ movements                 (1 llamada, sin parpadeo)
        (4 llamadas + parpadeo)
```

**Detección de inactividad** en `utils/idle.js`, con funciones puras al estilo de `utils/hotkeys.js`. **El trabajo por evento es O(1) y no toca la reactividad:**

```mermaid
sequenceDiagram
    actor U as 👤
    participant L as listeners<br/>(passive, capture)
    participant V as lastActivityAt<br/>(variable no reactiva)
    participant T as ⏲️ setInterval 5 s
    participant SS as stores/session
    participant B as backend
    U->>L: mousemove · keydown · pointerdown · wheel
    L->>V: = Date.now()  ⟵ nada más
    loop cada 5 s
        T->>V: lee
        alt inactivo ≥ idleTimeoutMinutes
            T->>SS: onIdle() → lock('idle') → logout()
        else el reloj saltó > 30 s 💤
            T->>SS: lock('suspend')
        else hubo actividad y pasaron ≥ 30 s del último toque
            T->>SS: onActivity() → touchSession()
        end
    end
```

| Regla | Por qué |
|---|---|
| ✅ El handler solo asigna `lastActivityAt = Date.now()` | `mousemove` llega 60 a 120 veces por segundo |
| ❌ Nada de `clearTimeout`/`setTimeout` por evento | Reiniciar timers a esa frecuencia es trabajo inútil |
| ❌ Nada de escribir en Pinia por evento | Cada escritura dispararía reactividad y renders |
| ✅ `{ passive: true, capture: true }` | No bloquea el scroll y ve los eventos aunque un hijo los detenga |
| ✅ Un solo `setInterval` de 5 s para inactividad, suspensión y toque | Un único timer en toda la app |
| ✅ La vigilancia se arranca y detiene con `isAuthenticated` | Bloqueado no hay nada que vigilar |

**Errores `AUTH_SESSION_REQUIRED`.** `ui.showError(error)` revisa `error.code` y, si es ese código, llama a `session.lock('expired')` en vez de mostrar un toast. Así cualquier store queda cubierto sin repetir código.

**Mapa de componentes:**

| Archivo | Tipo | Rol |
|---|---|---|
| `layouts/LoginLayout.vue` | 🆕 | Pantalla completa, marca, tarjeta, aviso según `lockReason` |
| `components/login/LoginForm.vue` | 🆕 | `BaseInput` (cédula) + `PinInput` + `BaseButton primary block`. Enter envía |
| `components/base/PinInput.vue` | 🆕 base | 4 casillas, un solo `<input>` real, solo dígitos. Emite `update:modelValue` y `complete` |
| `stores/session.js` | 🆕 | `user`, `permissions`, `idleTimeoutMinutes`, `isAuthenticated`, `lockReason` · `hasPermission` · `login`, `restore`, `lock`, `touch` |
| `utils/idle.js` | 🆕 | `startIdleWatch` / `stopIdleWatch`: listeners pasivos y un único intervalo de 5 s |
| `App.vue` | ✏️ | `AppLayout` siempre montado y `LoginLayout` como capa encima. Llama a `restore()` y se suscribe a `onSessionLocked` |
| `AppLayout.vue` | ✏️ | Vigilancia de inactividad según `isAuthenticated`, guarda en los atajos y `loadShift` al desbloquear |
| `header/UserBadge.vue` | ✏️ | Muestra el usuario de la sesión y el botón 🔒 «Bloquear» |
| `OpenShiftForm` · `CloseShiftForm` · `stores/shift.js` | ✏️ | El nombre sale de `session.user`; se quita `cashier` del store |
| `services/backend*.js` | ✏️ | `login`, `getSession`, `touchSession`, `logout`, `onSessionLocked` |

**Boceto de la pantalla de login:**

```
┌──────────────────────────────────────────────────────────┐
│                                                          │
│                    ◼ POS · Caja 01                       │
│                                                          │
│          ┌──────────────────────────────────┐            │
│          │  🔒 Sesión bloqueada por         │            │
│          │     inactividad                  │            │
│          │                                  │            │
│          │  Cédula                          │            │
│          │  ┌────────────────────────────┐  │            │
│          │  │ 🪪 1000000001              │  │            │
│          │  └────────────────────────────┘  │            │
│          │  PIN                             │            │
│          │   ┌───┐ ┌───┐ ┌───┐ ┌───┐        │            │
│          │   │ ● │ │ ● │ │ ● │ │   │        │            │
│          │   └───┘ └───┘ └───┘ └───┘        │            │
│          │                                  │            │
│          │  ┌────────────────────────────┐  │            │
│          │  │        Ingresar ⏎          │  │ ← esmeralda │
│          │  └────────────────────────────┘  │            │
│          │  ⚠ Cédula o PIN incorrectos      │            │
│          └──────────────────────────────────┘            │
└──────────────────────────────────────────────────────────┘
```

### D7 · Contrato con el frontend

| `backend.js` | Binding Go | Devuelve |
|---|---|---|
| `login({ documentNumber, pin })` | `auth/SessionService.Store` | `SessionResource` |
| `getSession()` | `auth/SessionService.Show` | `SessionResource` o `AUTH_SESSION_REQUIRED` |
| `touchSession()` | `auth/SessionService.Update` | — |
| `logout()` | `auth/SessionService.Destroy` | — |
| `onSessionLocked(handler)` | `runtime.EventsOn('session:locked')` | Función para cancelar la escucha |

```json
{
  "user": { "id": 1, "fullName": "Juan Pérez Gómez", "initials": "JP", "roleName": "Cajero jefe" },
  "permissions": ["sale.create", "shift.open", "shift.close", "cash_movement.manage", "sale_return.manage", "user.manage"],
  "idleTimeoutMinutes": 5
}
```

**Cambio que rompe compatibilidad:** `getRegisterStatus()` deja de traer `cashier`. `shift.cashier` sigue con la misma forma y ahora sale de un JOIN a `user` (quien abrió).

### D8 · Semilla de desarrollo

```mermaid
flowchart LR
    CMD["go run ./cmd/devseed"] --> P["database.DefaultPath()"]
    P --> O["database.Open + Migrate"]
    O --> SQL["//go:embed dev_seed.sql<br/>INSERT OR IGNORE"]
    SQL --> R["👔 Cajero jefe<br/>(todos los permisos)"]
    SQL --> U["👤 Juan Pérez Gómez<br/>🪪 1000000001 · 🔑 1234"]
```

- Va en Go y no en `sqlite3` porque **la CLI de `sqlite3` no está instalada** en el equipo. El SQL sigue en un archivo aparte, legible y editable.
- El hash bcrypt de `1234` se genera una vez y se pega como literal en el `.sql`.
- Los INSERT son idempotentes (`INSERT OR IGNORE` con ids fijos, más `INSERT … SELECT` para los permisos).

## Rendimiento

El cambio no agrega trabajo continuo apreciable. El único punto de riesgo, desmontar y volver a montar al desbloquear, se evita con D6.

| Pieza | Costo | Veredicto |
|---|---|---|
| ⏲️ `SuspendWatcher` Go (tick de 5 s) | 1 goroutine, 12 comparaciones de tiempo por minuto | 🟢 Despreciable |
| 🖱️ Listeners de actividad | O(1) por evento, sin reactividad ni timers | 🟢 Despreciable |
| ⏲️ Intervalo del frontend (5 s) | Un solo timer en la app | 🟢 Despreciable |
| 📡 `touchSession` | ≤ 2 llamadas IPC por minuto, solo con actividad | 🟢 Despreciable |
| 👤 `FindActingUserID` por operación | Mutex y memoria, sin SQL | 🟢 Despreciable |
| 🔑 bcrypt al iniciar sesión | 50–100 ms de CPU, solo al entrar | 🟡 Intencional |
| 🗂️ Índices `user_id` nuevos | Una inserción más en un índice por venta, movimiento o devolución | 🟢 Despreciable |
| 🔗 JOIN `shift` → `user` | Búsqueda por PK | 🟢 Despreciable |
| 🛡️ Permisos al iniciar sesión | 1 query con JOIN | 🟢 Despreciable |
| 🏗️ Reconstruir `shift` en la migración | Una sola vez | 🟢 Despreciable |
| 🔓 Desbloquear | 1 llamada (`getRegisterStatus`), sin volver a montar | 🟢 Despreciable (con D6) |

> ℹ️ Con la ventana minimizada, el webview espacia los timers y el bloqueo en pantalla puede llegar unos segundos tarde. No es un problema de seguridad: el backend rechaza igual cualquier operación con la sesión vencida.

## Risks / Trade-offs

| Riesgo | Mitigación |
|---|---|
| ⚠️ Las bases de desarrollo con turnos no migran (`cashier` no tiene cédula ni PIN) | Se documenta que hay que borrar `pos.db*` una vez. La migración falla dentro de la transacción y no deja la base a medias |
| ⚠️ `user_id` nullable en `sale`, `cash_movement` y `sale_return` | El backend siempre lo llena, y hay pruebas que lo verifican. Se documenta en `data-model.md` |
| 🔓 El PIN de 4 dígitos es débil si alguien copia `pos.db` | bcrypt lo frena. El equipo es local y de confianza. La v1 no tiene bloqueo por intentos (lo pidió el usuario) |
| 💤 Una suspensión menor a 30 s no se detecta | Es aceptable: la inactividad igual vence a los 5 min. Lo normal es suspender por minutos |
| 🧩 Las operaciones de lectura (`Index`) no exigen sesión | El frontend no las llama mientras está bloqueado, y no exponen nada sensible. Se puede endurecer después |
| 🔀 El delta `cash-shifts` depende de que `implement-go-backend` esté archivado | Archivar ese cambio primero (le falta 1/40 tareas) |

## Migration Plan

1. Archivar `implement-go-backend` para que `cash-shifts` exista en `openspec/specs/`.
2. Implementar. `0007_auth.sql` se aplica sola al arrancar con `database.Migrate`; no hay comando aparte.
3. Desarrollo:
   ```bash
   rm -f ~/.config/pos/pos.db ~/.config/pos/pos.db-wal ~/.config/pos/pos.db-shm
   wails dev              # crea la base y aplica 0001 → 0007; cerrar la app
   go run ./cmd/devseed   # rol Cajero jefe + usuario de prueba
   wails dev              # entrar con 1000000001 / 1234
   ```
4. Para deshacer: volver al commit anterior y borrar `pos.db`. No hay instalaciones en producción que conservar.
