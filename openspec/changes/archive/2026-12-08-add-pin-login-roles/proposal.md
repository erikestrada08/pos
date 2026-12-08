# Proposal

## Why

Hoy cualquiera que se siente frente al POS vende, abre o cierra la caja y registra
devoluciones **a nombre de «Juan P.»**: no se sabe quién hizo cada operación ni se
puede limitar qué hace cada persona. Hace falta **identificar a quien opera**
(cédula + PIN), **atribuirle cada operación** y preparar **roles con permisos**
para luego ocultar acciones sensibles (Devoluciones, Movimientos…).

```mermaid
flowchart LR
    subgraph HOY["😟 Hoy"]
        direction TB
        A1["Cualquiera usa el POS"] --> A2["Todo queda a nombre<br/>del cajero «Juan P.»"]
    end
    subgraph DESPUES["✅ Con este cambio"]
        direction TB
        B1["🔐 Cédula + PIN"] --> B2["👤 Usuario con rol"]
        B2 --> B3["🧾 Cada venta, movimiento,<br/>devolución y turno<br/>queda a su nombre"]
        B2 --> B4["🛡️ Permisos listos para<br/>mostrar / ocultar botones"]
    end
    HOY ==> DESPUES
```

## What Changes

| | Cambio | Detalle |
|---|---|---|
| ➕ | **Pantalla de login** | Cédula + PIN de **4 dígitos**. Nuevo `LoginLayout` hecho con los componentes `base/`. |
| ➕ | **Usuarios** | Nombre completo, cédula única, PIN cifrado (bcrypt), activo/inactivo y **un rol**. |
| ➕ | **Roles y permisos** | Un rol tiene *n* permisos. El catálogo de permisos lo define el sistema. Los permisos llegan al frontend con la sesión; **todavía no se ocultan botones**. |
| ➕ | **Bloqueo de sesión** | Tras **5 min** sin actividad (configurable en la tabla `session_setting`) o cuando **el PC se suspende**. |
| ➕ | **Estado conservado** | Al bloquear, el carrito, la vista y el turno **siguen ahí**; lo que se haga después queda a nombre de **quien vuelva a entrar**. |
| ➕ | **Atribución** | `sale`, `cash_movement` y `sale_return` guardan `user_id`. El turno guarda quién lo **abrió** y quién lo **cerró**. |
| ➕ | **Semilla de desarrollo** | `go run ./cmd/devseed` crea el rol **Cajero jefe** (todos los permisos) y un usuario de prueba. **No** es una migración. |
| ⚠️ | **BREAKING: adiós `cashier`** | La tabla `cashier` desaparece y `shift.cashier_id` pasa a ser `opened_by_user_id`. Las bases de desarrollo con turnos se borran una vez. |
| ⚠️ | **BREAKING: estado de la caja** | El estado de la caja ya no trae `cashier`; quien opera sale de la sesión. |

## Capabilities

### New Capabilities
- `user-auth`: inicio de sesión con cédula y PIN, la sesión vigente, el cierre de sesión y la atribución de cada operación al usuario en sesión.
- `access-control`: roles, el catálogo de permisos del sistema y los permisos que trae la sesión.
- `session-lock`: el bloqueo por inactividad configurable y por suspensión del equipo, conservando el estado del POS.

### Modified Capabilities
- `cash-shifts`:
  - el estado de la caja deja de traer `cashier`;
  - abrir turno usa al usuario en sesión, en lugar del «cajero del equipo»;
  - cerrar registra quién cierra;
  - los datos iniciales ya no traen cajero.

> ℹ️ `cash-shifts` todavía vive en el cambio `implement-go-backend` (39/40 tareas) y no en
> `openspec/specs/`. **Ese cambio se archiva antes que este** para que el delta MODIFIED aplique.

## Impact

```mermaid
flowchart TB
    subgraph GO["🟦 Backend Go"]
        AUTH["🆕 internal/auth"]:::new
        DOM["internal/domain<br/>+ UserID"]:::mod
        SH["internal/shifts"]:::mod
        SA["internal/sales"]:::mod
        CM["internal/cashmovements"]:::mod
        RT["internal/returns"]:::mod
        MAIN["main.go / main_test.go"]:::mod
        MIG["🆕 0007_auth.sql"]:::new
        SEED["🆕 cmd/devseed"]:::new
    end
    subgraph VUE["🟩 Frontend Vue"]
        LL["🆕 LoginLayout + LoginForm"]:::new
        PIN["🆕 base/PinInput"]:::new
        SS["🆕 stores/session"]:::new
        IDLE["🆕 utils/idle.js"]:::new
        APP["App.vue · AppLayout · UserBadge<br/>Open/CloseShiftForm · stores/shift"]:::mod
        BE["services/backend*.js"]:::mod
    end
    AUTH --> SH & SA & CM & RT
    MAIN --> AUTH
    SS --> BE --> AUTH
    classDef new fill:#d1fae5,stroke:#059669,color:#064e3b
    classDef mod fill:#fef3c7,stroke:#d97706,color:#78350f
```

🟩 nuevo · 🟨 modificado

- **Dependencias:** `golang.org/x/crypto` (bcrypt) pasa de indirecta a directa.
- **Docs:** `docs/data-model.md`, `docs/use-cases.md` (nuevo CU de login/bloqueo) y `CLAUDE.md`.
- **Fuera de alcance:**
  - pantalla para administrar usuarios y roles;
  - ocultar botones según permisos (se hará en otro cambio);
  - recuperar el PIN;
  - bloqueo por intentos fallidos.
