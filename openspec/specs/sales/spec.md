# sales Specification

## Purpose

Registra las ventas del turno abierto con precios del catálogo, el medio de pago, los montos
y facturas con numeración consecutiva.

## Requirements

### Requirement: Número de la próxima factura
El sistema SHALL devolver el número de la próxima factura con el formato `FAC-` seguido del consecutivo con 5 dígitos. En una base de datos sin ventas, el primero es `FAC-00001`.

#### Scenario: Sin ventas
- **GIVEN** no hay ventas registradas
- **WHEN** el frontend pide el número de la próxima factura
- **THEN** recibe `FAC-00001`

#### Scenario: Consecutivo
- **GIVEN** la última venta fue `FAC-00007`
- **WHEN** el frontend pide el número de la próxima factura
- **THEN** recibe `FAC-00008`

### Requirement: Plataformas de transferencia
El sistema SHALL devolver las plataformas de transferencia aceptadas: Nequi, Daviplata, Bancolombia y Otra.

#### Scenario: Listado
- **WHEN** el frontend pide las plataformas
- **THEN** recibe `["Nequi", "Daviplata", "Bancolombia", "Otra"]`

### Requirement: Registrar venta con precios del backend
El sistema SHALL registrar una venta en el turno abierto a partir de `items` (`productId`, `quantity`). Precio y nombre salen del catálogo en el momento de la venta, nunca del frontend, y quedan guardados en cada línea. Total = Σ precio × cantidad. Si un producto se repite, sus cantidades se suman. El cliente es «Consumidor final». Exige el permiso `sale.create`.

#### Scenario: Precio recalculado
- **GIVEN** el producto 1 cuesta 12000 en el catálogo
- **WHEN** se vende 2 del producto 1 y el frontend envía cualquier otro precio
- **THEN** la venta queda con total 24000

#### Scenario: Caja cerrada
- **GIVEN** no hay turno abierto
- **WHEN** se intenta registrar una venta
- **THEN** el sistema rechaza con el mensaje «La caja está cerrada»

#### Scenario: Venta vacía
- **WHEN** se envía una venta sin productos
- **THEN** el sistema rechaza con el mensaje «La venta no tiene productos»

#### Scenario: Producto inválido
- **WHEN** se envía un producto que no existe o está eliminado, o una cantidad ≤ 0
- **THEN** el sistema rechaza la venta y no guarda nada

#### Scenario: Sin permiso de venta
- **GIVEN** el rol del usuario en sesión no tiene `sale.create`
- **WHEN** se intenta registrar una venta
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y no guarda nada

### Requirement: Validar pagos según el medio
`paymentMethod` SHALL ser `cash`, `card`, `transfer` o `mixed`, y `payments` trae `cash` (neto del cambio), `card` y `transfer`, todos enteros ≥ 0. La suma de los tres SHALL ser igual al total recalculado. En un medio único, solo su campo puede ser mayor que cero. Siempre que `payments.transfer` sea mayor que cero SHALL exigirse una plataforma de la lista, también en `mixed`. El cambio lo calcula el backend a partir de `cashReceived`.

#### Scenario: Pagos que no cuadran
- **GIVEN** el total recalculado es 24000
- **WHEN** los pagos suman 20000
- **THEN** el sistema rechaza con el mensaje «Los pagos no cuadran con el total»

#### Scenario: Pago mixto con cambio
- **GIVEN** el total es 50000
- **WHEN** se paga mixto con `cash` 20000 (neto), `card` 30000 y `cashReceived` 30000
- **THEN** la venta se registra con esos montos y la respuesta trae `changeGiven` 10000, calculado por el backend

#### Scenario: Efectivo con cambio
- **GIVEN** el total es 24000
- **WHEN** se paga en efectivo con `cash` 24000 y `cashReceived` 50000
- **THEN** la venta se registra con `changeGiven` 26000

#### Scenario: Efectivo recibido insuficiente
- **GIVEN** el total es 24000
- **WHEN** se paga en efectivo con `cash` 24000 y `cashReceived` 20000
- **THEN** el sistema rechaza la venta con el mensaje de pago inválido

#### Scenario: Transferencia sin plataforma válida
- **WHEN** se paga por transferencia con una plataforma vacía o desconocida
- **THEN** el sistema rechaza la venta

#### Scenario: Mixto con transferencia sin plataforma
- **GIVEN** el total es 50000
- **WHEN** se paga mixto con `cash` 20000, `transfer` 30000, `cashReceived` 20000 y plataforma vacía
- **THEN** el sistema rechaza la venta

#### Scenario: Medio único con montos de otro medio
- **WHEN** se paga con `card` pero `payments.cash` es mayor que cero
- **THEN** el sistema rechaza la venta

#### Scenario: Efectivo recibido con tarjeta
- **WHEN** se paga con `card` y `cashReceived` es mayor que cero
- **THEN** el sistema rechaza la venta

#### Scenario: Referencia de pago demasiado larga
- **WHEN** la referencia de pago tiene más de 64 caracteres
- **THEN** el sistema rechaza la venta

### Requirement: Respuesta de la venta registrada
Al registrar la venta, el sistema SHALL responder con `invoiceNumber`, `total`, `changeGiven` y `nextInvoiceNumber`, y la venta SHALL sumarse a los totales del turno abierto.

#### Scenario: Venta registrada
- **GIVEN** la próxima factura es `FAC-00001`
- **WHEN** se registra una venta de 24000 en efectivo
- **THEN** la respuesta trae `invoiceNumber` `FAC-00001`, `total` 24000 y `nextInvoiceNumber` `FAC-00002`, y los totales del turno suben un ticket y 24000 en efectivo

### Requirement: Topes de la venta
El sistema SHALL rechazar con el mensaje «Producto o cantidad inválidos» una venta con más de 200 líneas, o con algún producto cuya cantidad (sumando sus repeticiones) supere 9.999. SHALL rechazar con el mensaje «El valor está fuera del rango permitido» una venta cuyo total, algún pago o el efectivo recibido supere $1.000.000.000. Ningún cálculo de dinero MUST desbordarse.

#### Scenario: Cantidad gigante
- **GIVEN** el producto 1 cuesta 12000
- **WHEN** se intenta vender 576460752303423489 unidades del producto 1
- **THEN** el sistema rechaza la venta y no guarda nada

#### Scenario: Cantidad repartida en varias líneas
- **WHEN** se envía el producto 1 en dos líneas de 6000 unidades cada una
- **THEN** el sistema rechaza la venta, porque la cantidad sumada es 12000

#### Scenario: Cantidad en el límite
- **GIVEN** el producto 11 cuesta 2500
- **WHEN** se venden 9999 unidades del producto 11 pagando 24997500
- **THEN** la venta se registra

### Requirement: Venta solo en un turno abierto, también con llamadas simultáneas
El sistema MUST grabar la venta solo si el turno al que se asigna sigue abierto en el momento de grabarla. Si el turno se cerró entre la validación y la grabación, SHALL rechazar con «La caja está cerrada» y no guardar nada. Una venta grabada MUST contarse en el arqueo de ese turno.

#### Scenario: Venta y cierre al mismo tiempo
- **GIVEN** un turno abierto
- **WHEN** llegan a la vez una venta de 10000 en efectivo y el cierre del turno
- **THEN** o la venta queda en el turno y su efectivo entra en `cashExpected` del cierre, o la venta se rechaza con «La caja está cerrada»; nunca queda una venta en un turno cerrado sin contar en su arqueo

### Requirement: Cambio calculado por el backend
La petición de venta SHALL traer `cashReceived` (efectivo entregado, entero ≥ 0) y ya no `changeGiven`. El backend SHALL calcular `changeGiven` = `cashReceived` − `payments.cash`. `cashReceived` SHALL ser ≥ `payments.cash` y SHALL ser 0 si el medio es `card` o `transfer`; si no, la venta se rechaza como pago inválido.

#### Scenario: Cambio en efectivo
- **GIVEN** el total es 24000
- **WHEN** se paga en efectivo con `cash` 24000 y `cashReceived` 50000
- **THEN** la respuesta trae `changeGiven` 26000

#### Scenario: El frontend no fija el cambio
- **WHEN** la petición trae además un `changeGiven` de 500000
- **THEN** el valor se ignora y el cambio es el calculado por el backend
