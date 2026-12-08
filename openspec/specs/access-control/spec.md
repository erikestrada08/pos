# access-control Specification

## Purpose

Define los roles de los usuarios y el catálogo de permisos del sistema, y entrega al frontend
los permisos del usuario en sesión para mostrar u ocultar acciones.

```mermaid
erDiagram
    role ||--o{ user : "tiene"
    role ||--o{ role_permission : "concede"
    permission ||--o{ role_permission : "se otorga en"
    user {
        text full_name "Juan Pérez Gómez"
        text document_number "1000000001"
    }
    role {
        text name "Cajero jefe"
    }
    permission {
        text code "sale_return.manage"
    }
```

## Requirements

### Requirement: Un rol por usuario
Cada usuario SHALL tener exactamente un rol activo. Un rol SHALL agrupar cero o más permisos, y un permiso SHALL poder estar en varios roles.

#### Scenario: Usuario con rol
- **GIVEN** el usuario «Juan Pérez Gómez» tiene el rol «Cajero jefe»
- **WHEN** inicia sesión
- **THEN** `user.roleName` es «Cajero jefe»

### Requirement: Catálogo de permisos del sistema
El sistema SHALL traer en toda base nueva este catálogo fijo de permisos, sin roles ni usuarios.

| Código | Permite |
|---|---|
| `sale.create` | 🧾 Cobrar ventas |
| `shift.open` | 🔓 Abrir caja |
| `shift.close` | 🔒 Cerrar caja |
| `cash_movement.manage` | 💸 Movimientos de caja |
| `sale_return.manage` | ↩️ Devoluciones |
| `user.manage` | 👥 Administrar usuarios y roles |

#### Scenario: Base nueva
- **WHEN** la app arranca con una base de datos nueva
- **THEN** existen los 6 permisos del catálogo, ningún rol y ningún usuario

### Requirement: Permisos en la sesión
La sesión SHALL incluir en `permissions` los códigos de todos los permisos del rol del usuario, sin repetir.

#### Scenario: Rol con todos los permisos
- **GIVEN** el rol «Cajero jefe» tiene los 6 permisos del catálogo
- **WHEN** un usuario con ese rol inicia sesión
- **THEN** `permissions` trae los 6 códigos

#### Scenario: Rol sin permisos
- **GIVEN** un rol sin permisos
- **WHEN** un usuario con ese rol inicia sesión
- **THEN** `permissions` es una lista vacía y la sesión inicia igual

### Requirement: Consulta de permisos en el frontend
El frontend SHALL poder preguntar si el usuario en sesión tiene un permiso por su código, y la respuesta SHALL ser falsa si no hay sesión. En este cambio ningún botón se oculta todavía.

#### Scenario: Permiso presente
- **GIVEN** la sesión trae `sale_return.manage`
- **WHEN** el frontend pregunta por `sale_return.manage`
- **THEN** la respuesta es verdadera

#### Scenario: Sin sesión
- **GIVEN** la pantalla está bloqueada
- **WHEN** el frontend pregunta por cualquier permiso
- **THEN** la respuesta es falsa

### Requirement: Datos de prueba para desarrollo
El proyecto SHALL incluir una semilla de desarrollo, aparte de las migraciones, que se puede correr varias veces sin duplicar datos. Crea el rol «Cajero jefe» con todos los permisos y el usuario «Juan Pérez Gómez» (cédula `1000000001`, PIN `1234`). La semilla MUST negarse a escribir si no se le pasa la bandera explícita `-dev`, para no crear por error un usuario con PIN conocido en la base de una tienda.

#### Scenario: Correr la semilla dos veces
- **WHEN** se ejecuta la semilla de desarrollo dos veces sobre la misma base con la bandera `-dev`
- **THEN** existe un solo rol «Cajero jefe» con los 6 permisos y un solo usuario con cédula `1000000001`

#### Scenario: Semilla sin bandera
- **WHEN** se ejecuta la semilla de desarrollo sin la bandera `-dev`
- **THEN** termina con un error que explica que hace falta `-dev`, y la base no cambia

### Requirement: Permisos exigidos en el backend
El backend MUST verificar en cada operación sensible que el rol del usuario en sesión tenga el permiso que exige esa operación (ver el escenario «Permiso por operación»), sin depender del frontend. Sin el permiso SHALL rechazar con `AUTH_PERMISSION_DENIED` («No tienes permiso para esta operación») y no guardar nada.

#### Scenario: Permiso por operación
- **WHEN** llega una petición de escritura
- **THEN** el backend exige `sale.create` para registrar una venta, `shift.open` para abrir turno, `shift.close` para cerrarlo, `cash_movement.manage` para registrar un movimiento de caja y `sale_return.manage` para registrar una devolución

#### Scenario: Devolución sin permiso
- **GIVEN** un usuario en sesión cuyo rol no tiene `sale_return.manage`
- **WHEN** llega una petición para registrar una devolución, aunque el botón esté oculto en la pantalla
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y no se graba la devolución ni cambian los reembolsos del turno

#### Scenario: Retiro de efectivo sin permiso
- **GIVEN** un usuario en sesión cuyo rol solo tiene `sale.create`
- **WHEN** intenta registrar un «Retiro parcial»
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y el efectivo esperado del turno no cambia

#### Scenario: Cierre sin permiso
- **GIVEN** un usuario en sesión cuyo rol no tiene `shift.close`
- **WHEN** intenta cerrar el turno abierto
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y el turno sigue abierto

#### Scenario: Rol con el permiso
- **GIVEN** un usuario en sesión con el rol «Cajero jefe», que tiene los 6 permisos
- **WHEN** registra una venta, un movimiento o una devolución válidos
- **THEN** la operación se graba a su nombre

#### Scenario: Consultas sin permiso especial
- **GIVEN** un usuario en sesión con un rol sin permisos
- **WHEN** consulta el catálogo, el estado de la caja o busca una factura
- **THEN** recibe la información normalmente
