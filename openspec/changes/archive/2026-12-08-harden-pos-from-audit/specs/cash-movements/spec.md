# Spec Delta

## ADDED Requirements

### Requirement: Un egreso no supera el efectivo de la caja
El sistema SHALL rechazar un movimiento de tipo `out` cuyo monto supere el efectivo esperado del turno en ese momento (base + efectivo de ventas + ingresos − egresos − devoluciones en efectivo), con el mensaje «El egreso supera el efectivo en caja». La comprobación y la grabación MUST ser atómicas frente a otras operaciones simultáneas.

#### Scenario: Retiro mayor que la caja
- **GIVEN** un turno con efectivo esperado de 250000
- **WHEN** se registra un «Retiro parcial» de 300000
- **THEN** el sistema rechaza con «El egreso supera el efectivo en caja» y no guarda nada

#### Scenario: Retiro de todo el efectivo
- **GIVEN** un turno con efectivo esperado de 250000
- **WHEN** se registra un «Retiro parcial» de 250000
- **THEN** el movimiento se registra y el efectivo esperado queda en 0

#### Scenario: Ingreso sin límite de caja
- **GIVEN** un turno con efectivo esperado de 0
- **WHEN** se registra un «Ajuste de sencillo» de 50000
- **THEN** el movimiento se registra

## MODIFIED Requirements

### Requirement: Registrar movimiento
El sistema SHALL registrar un movimiento en el turno abierto con categoría, monto entero > 0 y ≤ $1.000.000.000, y nota opcional sin espacios sobrantes de hasta 280 caracteres. El `type` sale de la categoría. Exige el permiso `cash_movement.manage`, y el movimiento MUST grabarse solo si el turno sigue abierto en ese momento.

#### Scenario: Egreso registrado
- **GIVEN** un turno con efectivo esperado de 200000
- **WHEN** se registra 45000 en «Pago a proveedor» con la nota « Fact #1042 »
- **THEN** la respuesta trae `type` `out`, `categoryName` «Pago a proveedor», `amount` 45000 y `note` «Fact #1042»

#### Scenario: Monto inválido
- **WHEN** el monto es 0 o negativo
- **THEN** el sistema rechaza con el mensaje «El monto debe ser mayor a cero»

#### Scenario: Monto gigante
- **WHEN** el monto es 9223372036854775807
- **THEN** el sistema rechaza con el mensaje «El valor está fuera del rango permitido», y el estado de la caja y el cierre del turno siguen funcionando

#### Scenario: Nota demasiado larga
- **WHEN** la nota tiene más de 280 caracteres
- **THEN** el sistema rechaza con el mensaje «La nota es demasiado larga»

#### Scenario: Categoría desconocida
- **WHEN** la categoría no existe o está eliminada
- **THEN** el sistema rechaza con el mensaje «Categoría desconocida»

#### Scenario: Caja cerrada
- **GIVEN** no hay turno abierto
- **WHEN** se intenta registrar un movimiento
- **THEN** el sistema rechaza con el mensaje «La caja está cerrada»

#### Scenario: Sin permiso de movimientos
- **GIVEN** el rol del usuario en sesión no tiene `cash_movement.manage`
- **WHEN** se intenta registrar un movimiento
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y no guarda nada
