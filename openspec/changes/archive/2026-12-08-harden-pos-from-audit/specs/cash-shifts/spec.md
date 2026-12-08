# Spec Delta

## ADDED Requirements

### Requirement: Topes del arqueo
El sistema SHALL rechazar el cierre con un mensaje de conteo inválido si una cantidad por denominación supera 9.999, o si las monedas o la base siguiente superan $1.000.000.000. Ningún cálculo del arqueo MUST desbordarse.

#### Scenario: Cantidad excesiva
- **WHEN** se cierra con 10000 billetes de 100000
- **THEN** el sistema rechaza el cierre con un mensaje de conteo inválido y el turno sigue abierto

#### Scenario: Base siguiente gigante
- **WHEN** se cierra con base siguiente 9223372036854775807
- **THEN** el sistema rechaza el cierre y el turno sigue abierto

### Requirement: Cierre atómico frente a operaciones simultáneas
El cierre MUST calcular el esperado con todas las operaciones grabadas en el turno. Ninguna venta, movimiento o devolución simultánea MUST quedar fuera del arqueo ni grabarse después en el turno cerrado.

#### Scenario: Movimiento durante el cierre
- **GIVEN** un turno abierto
- **WHEN** llegan a la vez un ingreso de 50000 y el cierre del turno
- **THEN** o el ingreso queda en el turno y suma en `cashExpected`, o se rechaza con «La caja está cerrada»

## MODIFIED Requirements

### Requirement: Abrir turno
El sistema SHALL abrir un turno en la caja indicada con la base contada (entero ≥ 0 y ≤ $1.000.000.000), una nota opcional de hasta 280 caracteres, el usuario en sesión como quien lo abre, la fecha y hora actuales y una meta de ventas de 1200000. Solo SHALL existir un turno abierto en el equipo a la vez, aunque lleguen dos aperturas simultáneas, incluso para cajas distintas. Sin sesión vigente SHALL rechazar con `AUTH_SESSION_REQUIRED`. Exige el permiso `shift.open`.

#### Scenario: Apertura correcta
- **GIVEN** no hay turno abierto
- **WHEN** se abre un turno en «Caja 01» con base 200000
- **THEN** el estado de la caja muestra ese turno con totales en cero, `openingFloat` 200000 y `salesGoal` 1200000

#### Scenario: Ya hay un turno abierto
- **GIVEN** hay un turno abierto
- **WHEN** se intenta abrir otro
- **THEN** el sistema rechaza con el mensaje «Ya hay un turno abierto»

#### Scenario: Dos aperturas simultáneas
- **GIVEN** no hay turno abierto
- **WHEN** llegan a la vez una apertura en «Caja 01» y otra en «Caja 02»
- **THEN** una abre el turno y la otra se rechaza con «Ya hay un turno abierto»

#### Scenario: Base negativa
- **WHEN** se intenta abrir con base -1
- **THEN** el sistema rechaza con el mensaje «Base inválida»

#### Scenario: Base gigante
- **WHEN** se intenta abrir con base 9223372036854775807
- **THEN** el sistema rechaza con el mensaje «Base inválida»

#### Scenario: Caja desconocida
- **WHEN** se intenta abrir en una caja que no existe
- **THEN** el sistema rechaza con el mensaje «Caja desconocida»

#### Scenario: Apertura sin sesión
- **GIVEN** la sesión venció
- **WHEN** se intenta abrir un turno
- **THEN** el sistema rechaza con `AUTH_SESSION_REQUIRED` y no abre el turno

#### Scenario: Apertura sin permiso
- **GIVEN** el rol del usuario en sesión no tiene `shift.open`
- **WHEN** se intenta abrir un turno
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y no abre el turno

### Requirement: Cerrar turno con arqueo ciego
El sistema SHALL cerrar el turno abierto con la cantidad contada por denominación, el valor en monedas, la base del siguiente turno y el usuario en sesión como quien lo cierra. El esperado SHALL calcularse en el backend; el frontend no lo envía. Contado = Σ denominación × cantidad + monedas. Esperado = base + efectivo de ventas + ingresos − egresos − devoluciones en efectivo. Diferencia = contado − esperado. El conteo y los totales del arqueo quedan guardados y no se modifican después.

#### Scenario: Cuadre exacto
- **GIVEN** un turno con base 200000, 300000 de ventas en efectivo, 50000 de ingresos, 45000 de egresos y 5000 devueltos en efectivo
- **WHEN** se cierra contando 500000
- **THEN** la auditoría trae `cashExpected` 500000, `cashCounted` 500000 y `cashDifference` 0

#### Scenario: Faltante
- **GIVEN** el esperado es 500000
- **WHEN** se cierra contando 490000
- **THEN** `cashDifference` es -10000

#### Scenario: Caja ya cerrada
- **GIVEN** no hay turno abierto
- **WHEN** se intenta cerrar
- **THEN** el sistema rechaza con el mensaje «La caja ya está cerrada»

#### Scenario: Conteo inválido
- **WHEN** se envía una cantidad negativa, monedas negativas, una base siguiente negativa o una denominación que no está en la lista
- **THEN** el sistema rechaza el cierre con un mensaje de conteo inválido y el turno sigue abierto

#### Scenario: Cierra un usuario distinto al que abrió
- **GIVEN** el usuario A abrió el turno y el usuario B está en sesión
- **WHEN** B cierra el turno
- **THEN** el turno queda abierto por A y cerrado por B

#### Scenario: Cierre sin permiso
- **GIVEN** el rol del usuario en sesión no tiene `shift.close`
- **WHEN** se intenta cerrar el turno
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y el turno sigue abierto

#### Scenario: Auditoría estable del último cierre
- **GIVEN** un turno cerrado con `cashExpected` 500000
- **WHEN** después se registra en el turno siguiente una devolución de una factura de ese turno cerrado
- **THEN** `lastClosing` sigue mostrando `cashExpected` 500000 y los mismos totales del arqueo
