# sale-returns Specification

## Purpose

Permite buscar una factura y devolver parte o todos sus productos, con motivo, estado del
producto y medio de reembolso. El reembolso descuenta de las ventas netas del turno donde
ocurre la devolución.

## Requirements

### Requirement: Motivos de devolución
El sistema SHALL devolver los motivos aceptados: «Producto defectuoso», «Producto vencido», «Error en la venta», «Cliente insatisfecho» y «Otro».

#### Scenario: Listado
- **WHEN** el frontend pide los motivos
- **THEN** recibe esos cinco motivos en ese orden

### Requirement: Facturas recientes
El sistema SHALL devolver las últimas facturas registradas, de la más reciente a la más antigua, con `invoiceNumber` y `createdAt`, hasta el límite pedido.

#### Scenario: Límite
- **GIVEN** hay 8 ventas registradas
- **WHEN** el frontend pide las facturas recientes con límite 5
- **THEN** recibe las 5 más recientes

### Requirement: Buscar factura
El sistema SHALL aceptar `FAC-00984`, `fac-984` o `984`, con espacios alrededor, y devolver la factura o `null` si no existe. La factura trae `id`, `invoiceNumber`, `createdAt`, `paymentMethod`, `customerName`, `paymentReference`, `transferPlatform`, `total` e `items`. Cada ítem trae `id`, `productId`, `productName`, `icon`, `tone`, `unitPrice`, `quantity` y `returnedQuantity`.

#### Scenario: Formatos equivalentes
- **GIVEN** existe la factura `FAC-00984`
- **WHEN** se busca `FAC-00984`, `fac-984` o ` 984 `
- **THEN** las tres búsquedas devuelven la misma factura

#### Scenario: Factura inexistente
- **WHEN** se busca un número que no existe
- **THEN** la respuesta es `null`

#### Scenario: Ya devuelto
- **GIVEN** de una línea con 3 unidades ya se devolvió 1
- **WHEN** se busca la factura
- **THEN** esa línea trae `quantity` 3 y `returnedQuantity` 1

### Requirement: Registrar devolución
El sistema SHALL registrar en el turno abierto una devolución de `items` (`saleItemId`, `quantity`) con `reason` de la lista, `itemCondition` (`restock` | `waste`) y `refundMethod` (`cash` | `card` | `transfer`). El total sale del precio guardado en la venta. La devolución cuenta en el turno donde ocurre, aunque la venta sea de otro turno.

#### Scenario: Devolución parcial
- **GIVEN** una línea vendida con 2 unidades a 12000
- **WHEN** se devuelve 1 unidad en efectivo
- **THEN** la respuesta trae `total` 12000, el `invoiceNumber` de la factura, `reason`, `itemCondition` y `refundMethod`, y los reembolsos en efectivo del turno suben 12000

#### Scenario: Venta de un turno anterior
- **GIVEN** una factura de un turno ya cerrado
- **WHEN** se devuelve un producto en el turno actual
- **THEN** la devolución aparece en la lista del turno actual y descuenta de sus totales

#### Scenario: Cantidad mayor a la disponible
- **GIVEN** una línea con 3 unidades compradas y 2 ya devueltas
- **WHEN** se intenta devolver 2
- **THEN** el sistema rechaza con el mensaje «Cantidad a devolver inválida»

#### Scenario: Productos de facturas distintas
- **WHEN** los ítems pertenecen a dos facturas diferentes
- **THEN** el sistema rechaza con el mensaje «Todos los productos deben ser de la misma factura»

#### Scenario: Nada seleccionado
- **WHEN** la devolución no trae ítems
- **THEN** el sistema rechaza con el mensaje «No hay productos seleccionados»

#### Scenario: Caja cerrada
- **GIVEN** no hay turno abierto
- **WHEN** se intenta registrar una devolución
- **THEN** el sistema rechaza con el mensaje «La caja está cerrada»

### Requirement: Listar devoluciones del turno
El sistema SHALL devolver las devoluciones del turno abierto con `id`, `createdAt`, `invoiceNumber`, `total`, `reason`, `itemCondition` y `refundMethod`. Si no hay turno abierto, la lista SHALL estar vacía.

#### Scenario: Turno nuevo
- **GIVEN** se acaba de abrir un turno
- **WHEN** el frontend pide las devoluciones
- **THEN** la lista está vacía
