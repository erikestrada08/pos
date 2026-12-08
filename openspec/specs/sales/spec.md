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
El sistema SHALL registrar una venta en el turno abierto a partir de `items` (`productId`, `quantity`). Precio y nombre salen del catálogo en el momento de la venta, nunca del frontend, y quedan guardados en cada línea. Total = Σ precio × cantidad. Si un producto se repite, sus cantidades se suman. El cliente es «Consumidor final».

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

### Requirement: Validar pagos según el medio
`paymentMethod` SHALL ser `cash`, `card`, `transfer` o `mixed`, y `payments` trae `cash` (neto del cambio), `card` y `transfer`, todos enteros ≥ 0. La suma de los tres SHALL ser igual al total recalculado. En un medio único, solo su campo puede ser mayor que cero. `transfer` exige una plataforma de la lista. `changeGiven` ≥ 0, y solo puede ser mayor que cero si hubo pago en efectivo.

#### Scenario: Pagos que no cuadran
- **GIVEN** el total recalculado es 24000
- **WHEN** los pagos suman 20000
- **THEN** el sistema rechaza con el mensaje «Los pagos no cuadran con el total»

#### Scenario: Pago mixto con cambio
- **GIVEN** el total es 50000
- **WHEN** se paga mixto con `cash` 20000 (neto), `card` 30000 y `changeGiven` 10000
- **THEN** la venta se registra con esos montos y la respuesta trae `changeGiven` 10000

#### Scenario: Transferencia sin plataforma válida
- **WHEN** se paga por transferencia con una plataforma vacía o desconocida
- **THEN** el sistema rechaza la venta

#### Scenario: Medio único con montos de otro medio
- **WHEN** se paga con `card` pero `payments.cash` es mayor que cero
- **THEN** el sistema rechaza la venta

### Requirement: Respuesta de la venta registrada
Al registrar la venta, el sistema SHALL responder con `invoiceNumber`, `total`, `changeGiven` y `nextInvoiceNumber`, y la venta SHALL sumarse a los totales del turno abierto.

#### Scenario: Venta registrada
- **GIVEN** la próxima factura es `FAC-00001`
- **WHEN** se registra una venta de 24000 en efectivo
- **THEN** la respuesta trae `invoiceNumber` `FAC-00001`, `total` 24000 y `nextInvoiceNumber` `FAC-00002`, y los totales del turno suben un ticket y 24000 en efectivo
