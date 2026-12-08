# user-auth Specification

## Purpose

Identifica a la persona que opera el POS con su cédula y un PIN de 4 dígitos, mantiene la
sesión vigente y deja cada operación de caja a nombre del usuario en sesión.

```mermaid
sequenceDiagram
    autonumber
    actor U as 👤 Usuario
    participant L as 🖥️ Login
    participant B as ⚙️ Backend
    participant DB as 🗄️ SQLite
    U->>L: Cédula + PIN (4 dígitos)
    L->>B: login(documentNumber, pin)
    B->>DB: Usuario activo por cédula
    alt ✅ PIN correcto
        B-->>L: { user, permissions, idleTimeoutMinutes }
        L-->>U: Entra al POS
    else ❌ Cédula, PIN o usuario inactivo
        B-->>L: «Cédula o PIN incorrectos»
        L-->>U: Mensaje + PIN limpio
    end
```

## Requirements

### Requirement: Iniciar sesión con cédula y PIN
El sistema SHALL iniciar sesión cuando la cédula corresponde a un usuario activo y no eliminado y el PIN coincide con el guardado. La respuesta SHALL traer `user` (`id`, `fullName`, `initials`, `roleName`), `permissions` (códigos) e `idleTimeoutMinutes`.

#### Scenario: Credenciales correctas
- **GIVEN** existe el usuario activo «Juan Pérez Gómez» con cédula `1000000001` y PIN `1234`
- **WHEN** se inicia sesión con `1000000001` y `1234`
- **THEN** la respuesta trae `user.fullName` «Juan Pérez Gómez», `user.initials` «JP», su rol, sus permisos e `idleTimeoutMinutes` 5

#### Scenario: PIN incorrecto
- **WHEN** se inicia sesión con la cédula `1000000001` y el PIN `9999`
- **THEN** el sistema rechaza con el mensaje «Cédula o PIN incorrectos» y no hay sesión

#### Scenario: Usuario inexistente o inactivo
- **WHEN** se inicia sesión con una cédula que no existe, o que es de un usuario inactivo o eliminado
- **THEN** el sistema rechaza con el mismo mensaje «Cédula o PIN incorrectos», sin revelar cuál dato falló

### Requirement: Formato de las credenciales
El sistema SHALL exigir una cédula de 5 a 15 dígitos numéricos (sin contar espacios alrededor) y un PIN de exactamente 4 dígitos numéricos antes de consultar al usuario.

| Entrada | Resultado |
|---|---|
| cédula vacía | «La cédula es obligatoria» |
| cédula `12a45`, `1234`, 16 dígitos | «La cédula debe tener entre 5 y 15 dígitos» |
| PIN `123`, `12345`, `12a4` | «El PIN debe tener 4 dígitos» |
| PIN `0000` … `9999` | ✅ válido |

#### Scenario: Cédula vacía
- **WHEN** se inicia sesión con cédula vacía o solo espacios
- **THEN** el sistema rechaza con el mensaje «La cédula es obligatoria»

#### Scenario: Cédula mal formada
- **WHEN** se inicia sesión con una cédula con letras, de 4 dígitos o de 16 dígitos
- **THEN** el sistema rechaza con el mensaje «La cédula debe tener entre 5 y 15 dígitos» sin consultar la base

#### Scenario: PIN mal formado
- **WHEN** se inicia sesión con un PIN de 3 dígitos, de 5 dígitos o con letras
- **THEN** el sistema rechaza con el mensaje «El PIN debe tener 4 dígitos»

### Requirement: PIN guardado de forma segura
El sistema MUST guardar solo un hash con sal del PIN y MUST NOT devolver el PIN ni su hash al frontend.

#### Scenario: El PIN no viaja de vuelta
- **WHEN** se inicia sesión o se consulta la sesión
- **THEN** ninguna respuesta incluye el PIN ni su hash

### Requirement: Consultar la sesión vigente
El sistema SHALL devolver la sesión vigente con la misma forma que el inicio de sesión. Si no hay sesión o ya venció, SHALL rechazar con el código `AUTH_SESSION_REQUIRED`.

#### Scenario: Recarga del frontend con sesión vigente
- **GIVEN** hay una sesión vigente
- **WHEN** el frontend pide la sesión
- **THEN** recibe el mismo usuario, los permisos y el tiempo de inactividad

#### Scenario: Sin sesión
- **GIVEN** nadie ha iniciado sesión
- **WHEN** el frontend pide la sesión
- **THEN** el sistema rechaza con el código `AUTH_SESSION_REQUIRED` y el mensaje «La sesión expiró, inicia sesión»

### Requirement: Cerrar sesión manualmente
El sistema SHALL permitir cerrar la sesión vigente. Después del cierre, toda operación que requiera usuario SHALL rechazarse con `AUTH_SESSION_REQUIRED`.

#### Scenario: Botón Bloquear
- **GIVEN** hay una sesión vigente
- **WHEN** el usuario pulsa «Bloquear» en el encabezado
- **THEN** la sesión se cierra y aparece la pantalla de login

### Requirement: Operaciones a nombre del usuario en sesión
El sistema SHALL registrar al usuario en sesión como autor de cada venta, movimiento de caja, devolución, apertura de turno y cierre de turno. Sin sesión vigente, SHALL rechazar la operación con `AUTH_SESSION_REQUIRED` y no guardar nada.

| Operación | Queda registrado |
|---|---|
| 🧾 Venta | `sale.user_id` |
| 💸 Movimiento | `cash_movement.user_id` |
| ↩️ Devolución | `sale_return.user_id` |
| 🔓 Abrir turno | `shift.opened_by_user_id` |
| 🔒 Cerrar turno | `shift.closed_by_user_id` |

#### Scenario: Venta a nombre de quien cobra
- **GIVEN** el usuario A abrió el turno y luego inició sesión el usuario B
- **WHEN** B registra una venta
- **THEN** la venta queda con el `user_id` de B y el turno sigue abierto a nombre de A

#### Scenario: Operación sin sesión
- **GIVEN** la sesión venció por inactividad
- **WHEN** llega una petición para registrar una venta, un movimiento o una devolución
- **THEN** el sistema rechaza con `AUTH_SESSION_REQUIRED` y no guarda nada

### Requirement: Límite de intentos fallidos
Tras 5 intentos fallidos seguidos con la misma cédula, el sistema SHALL rechazar los inicios de sesión con esa cédula durante 5 minutos, con el código `AUTH_TOO_MANY_ATTEMPTS` y el mensaje «Demasiados intentos, espera 5 minutos», aunque el PIN sea correcto. Un inicio de sesión correcto SHALL reiniciar el conteo de esa cédula. El conteo vive en memoria y se reinicia al reiniciar la app.

#### Scenario: Quinto intento fallido
- **GIVEN** la cédula `1000000001` lleva 4 intentos fallidos seguidos
- **WHEN** se inicia sesión con un PIN incorrecto por quinta vez
- **THEN** el sistema rechaza con «Cédula o PIN incorrectos» y la cédula queda bloqueada 5 minutos

#### Scenario: PIN correcto durante el bloqueo
- **GIVEN** la cédula `1000000001` está bloqueada desde hace 2 minutos
- **WHEN** se inicia sesión con el PIN correcto
- **THEN** el sistema rechaza con `AUTH_TOO_MANY_ATTEMPTS` y no hay sesión

#### Scenario: Fin del bloqueo
- **GIVEN** la cédula `1000000001` se bloqueó hace 5 minutos
- **WHEN** se inicia sesión con el PIN correcto
- **THEN** la sesión inicia y el conteo de intentos de esa cédula vuelve a cero

#### Scenario: Otra cédula no se afecta
- **GIVEN** la cédula `1000000001` está bloqueada
- **WHEN** otro usuario inicia sesión con su cédula y su PIN correctos
- **THEN** la sesión inicia normalmente

### Requirement: Tiempo de respuesta uniforme
El sistema MUST hacer la misma verificación de PIN, con el mismo costo, cuando la cédula no existe o es de un usuario inactivo que cuando existe, para que el tiempo de respuesta no revele qué cédulas son válidas.

#### Scenario: Cédula inexistente
- **WHEN** se inicia sesión con una cédula que no existe y un PIN bien formado
- **THEN** el sistema hace una comparación de PIN del mismo costo que con un usuario real y rechaza con «Cédula o PIN incorrectos»

### Requirement: Cédula enmascarada en el login
El campo de cédula del login SHALL mostrar cada dígito como «•», salvo los últimos 4, mientras se escribe y también cuando viene precargado con la última cédula usada. Un botón con ícono de ojo SHALL mostrar la cédula completa solo mientras se mantiene presionado (mouse, toque o teclado), y volver a enmascararla al soltarlo o al salir del botón. El valor enviado al backend SHALL ser siempre la cédula completa.

#### Scenario: Cédula precargada
- **GIVEN** la última cédula usada fue `1000000001`
- **WHEN** aparece la pantalla de login
- **THEN** el campo muestra `••••••0001`

#### Scenario: Escribir la cédula
- **WHEN** el usuario escribe `12345678`
- **THEN** el campo muestra `••••5678`, y con 4 dígitos o menos los muestra todos

#### Scenario: Ver mientras se presiona el ojo
- **GIVEN** el campo muestra `••••••0001`
- **WHEN** el usuario mantiene presionado el botón del ojo
- **THEN** el campo muestra `1000000001`, y al soltarlo vuelve a `••••••0001`

#### Scenario: Soltar fuera del botón
- **GIVEN** el usuario mantiene presionado el ojo y la cédula se ve completa
- **WHEN** arrastra el puntero fuera del botón
- **THEN** la cédula vuelve a enmascararse

#### Scenario: Envío con la cédula real
- **GIVEN** el campo muestra `••••••0001`
- **WHEN** el usuario ingresa su PIN
- **THEN** el inicio de sesión se hace con `1000000001`
