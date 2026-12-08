# session-lock Specification

## Purpose

Bloquea el POS cuando nadie lo usa o cuando el equipo se suspende, conservando el estado de
trabajo, para que solo un usuario identificado pueda continuar.

```mermaid
stateDiagram-v2
    direction LR
    [*] --> SinSesion: 🚀 Arranque
    SinSesion --> Activa: 🔐 Cédula + PIN ✅
    Activa --> Activa: 🖱️⌨️ Actividad (renueva)
    Activa --> Bloqueada: ⏱️ N min sin actividad
    Activa --> Bloqueada: 💤 PC suspendido
    Activa --> Bloqueada: 🔒 Botón «Bloquear»
    Bloqueada --> Activa: 🔐 Cualquier usuario entra<br/>(carrito y vista intactos)

    SinSesion: Sin sesión
    Activa: Sesión activa
    Bloqueada: Bloqueada 🛑
```

## Requirements

### Requirement: Tiempo de inactividad configurable
El sistema SHALL leer de la base de datos los minutos de inactividad permitidos (entero > 0, 5 por defecto) y si se bloquea al suspender (sí por defecto). Los dos valores SHALL viajar con la sesión.

| Configuración | Por defecto | Cómo cambiarla |
|---|---|---|
| `idle_timeout_minutes` | `5` | `UPDATE session_setting SET idle_timeout_minutes = 10` |
| `lock_on_suspend` | `1` (sí) | `UPDATE session_setting SET lock_on_suspend = 0` |

#### Scenario: Valor por defecto
- **WHEN** la app arranca con una base nueva y alguien inicia sesión
- **THEN** `idleTimeoutMinutes` es 5

#### Scenario: Valor cambiado en la base
- **GIVEN** `idle_timeout_minutes` vale 10
- **WHEN** alguien inicia sesión
- **THEN** `idleTimeoutMinutes` es 10 y el bloqueo ocurre tras 10 minutos sin actividad

### Requirement: Bloqueo por inactividad
El sistema SHALL bloquear la sesión cuando pasan los minutos configurados sin actividad (teclado, mouse, toque o lector de códigos). El backend MUST rechazar con `AUTH_SESSION_REQUIRED` toda operación que llegue después de ese tiempo, aunque el frontend no se haya bloqueado.

#### Scenario: Cinco minutos sin tocar nada
- **GIVEN** una sesión activa con 5 minutos de inactividad configurados
- **WHEN** pasan 5 minutos sin actividad
- **THEN** aparece la pantalla de login con el aviso «Sesión bloqueada por inactividad»

#### Scenario: La actividad renueva la sesión
- **GIVEN** una sesión activa
- **WHEN** el usuario escribe o mueve el mouse antes de que venza el tiempo
- **THEN** el plazo vuelve a empezar y la sesión sigue activa

#### Scenario: El backend no confía en el frontend
- **GIVEN** pasaron más minutos que los configurados desde la última actividad registrada
- **WHEN** llega una venta
- **THEN** el sistema la rechaza con `AUTH_SESSION_REQUIRED`

### Requirement: Bloqueo por suspensión del equipo
Si `lock_on_suspend` está activo, el sistema SHALL cerrar la sesión al detectar que el equipo se suspendió, sin importar cuánto duró la suspensión. Al reanudar SHALL mostrar el login con el aviso «Sesión bloqueada por suspensión del equipo».

#### Scenario: Suspensión corta
- **GIVEN** una sesión activa y `lock_on_suspend` activo
- **WHEN** el equipo se suspende 1 minuto y se reanuda
- **THEN** aparece la pantalla de login con el aviso de suspensión

#### Scenario: Bloqueo por suspensión desactivado
- **GIVEN** `lock_on_suspend` vale 0
- **WHEN** el equipo se suspende menos tiempo que la inactividad permitida
- **THEN** la sesión sigue activa al reanudar

### Requirement: El bloqueo conserva el estado del POS
Al bloquear, el sistema SHALL conservar el carrito, la pantalla en la que se estaba y el turno abierto. Mientras esté bloqueado, los atajos de teclado del POS (F2, F9, Esc) MUST NOT actuar sobre la venta.

```mermaid
sequenceDiagram
    actor A as 👤 Ana
    participant POS as 🖥️ POS
    actor B as 👤 Beto
    A->>POS: Agrega 3 productos al carrito 🛒
    Note over POS: ⏱️ 5 min sin actividad
    POS->>POS: 🔒 Bloquea (carrito intacto)
    B->>POS: 🔐 Cédula + PIN
    POS-->>B: Mismo carrito 🛒, misma vista
    B->>POS: F9 Cobrar
    Note over POS: 🧾 Venta a nombre de Beto
```

#### Scenario: Otro usuario retoma el carrito
- **GIVEN** Ana dejó un carrito con 3 productos sin cobrar y la sesión se bloqueó
- **WHEN** Beto inicia sesión
- **THEN** ve el mismo carrito y la misma pantalla, y si cobra, la venta queda a nombre de Beto

#### Scenario: Atajos inactivos mientras está bloqueado
- **GIVEN** la pantalla de login está visible por bloqueo
- **WHEN** se presiona F9
- **THEN** no se abre el cobro

### Requirement: Duración máxima de la sesión
El sistema SHALL cerrar la sesión cuando pasan 12 horas desde que inició, aunque haya actividad constante. El backend MUST rechazar con `AUTH_SESSION_REQUIRED` toda operación que llegue después de ese plazo, y el frontend SHALL mostrar el login como en el bloqueo por inactividad.

#### Scenario: Sesión de más de 12 horas con actividad
- **GIVEN** una sesión que inició hace 12 horas y tuvo actividad hace 1 minuto
- **WHEN** llega una venta
- **THEN** el sistema la rechaza con `AUTH_SESSION_REQUIRED` y hay que volver a iniciar sesión

#### Scenario: Sesión dentro del plazo
- **GIVEN** una sesión que inició hace 11 horas y tuvo actividad hace 1 minuto
- **WHEN** llega una venta válida
- **THEN** la venta se registra
