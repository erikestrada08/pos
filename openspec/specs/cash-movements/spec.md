# cash-movements Specification

## Purpose

Registra las entradas y salidas de efectivo del turno que no son ventas, como pagos a
proveedores o ajustes de sencillo, para que entren en el cálculo del efectivo esperado.

## Requirements

### Requirement: Categorías de movimiento
El sistema SHALL devolver las categorías activas de movimiento con `id`, `type` (`in` | `out`) y `name`. Una base de datos nueva arranca con 4 categorías de ingreso y 5 de egreso.

#### Scenario: Categorías iniciales
- **WHEN** el frontend pide las categorías con una base de datos nueva
- **THEN** recibe «Ajuste de sencillo», «Abono de cliente», «Reintegro» y «Otro ingreso» como `in`, y «Pago a proveedor», «Gastos de aseo», «Transporte», «Retiro parcial» y «Otro egreso» como `out`

### Requirement: Listar movimientos del turno
El sistema SHALL devolver los movimientos del turno abierto, del más antiguo al más reciente, con `id`, `createdAt`, `type`, `categoryId`, `categoryName`, `amount` y `note`. Si no hay turno abierto, la lista SHALL estar vacía.

#### Scenario: Turno nuevo
- **GIVEN** se acaba de abrir un turno
- **WHEN** el frontend pide los movimientos
- **THEN** la lista está vacía

#### Scenario: Movimientos de un turno anterior
- **GIVEN** un turno anterior tuvo movimientos y ya se cerró
- **WHEN** se abre un turno nuevo y se piden los movimientos
- **THEN** no aparecen los del turno anterior

### Requirement: Registrar movimiento
El sistema SHALL registrar un movimiento en el turno abierto con categoría, monto entero > 0 y nota opcional sin espacios sobrantes. El `type` sale de la categoría.

#### Scenario: Egreso registrado
- **WHEN** se registra 45000 en «Pago a proveedor» con la nota « Fact #1042 »
- **THEN** la respuesta trae `type` `out`, `categoryName` «Pago a proveedor», `amount` 45000 y `note` «Fact #1042»

#### Scenario: Monto inválido
- **WHEN** el monto es 0 o negativo
- **THEN** el sistema rechaza con el mensaje «El monto debe ser mayor a cero»

#### Scenario: Categoría desconocida
- **WHEN** la categoría no existe o está eliminada
- **THEN** el sistema rechaza con el mensaje «Categoría desconocida»

#### Scenario: Caja cerrada
- **GIVEN** no hay turno abierto
- **WHEN** se intenta registrar un movimiento
- **THEN** el sistema rechaza con el mensaje «La caja está cerrada»
