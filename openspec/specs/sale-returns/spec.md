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
El sistema SHALL devolver las últimas facturas registradas, de la más reciente a la más antigua, con `invoiceNumber` y `createdAt`, hasta el límite pedido. Un límite ≤ 0 SHALL tratarse como 5 y un límite mayor que 50 SHALL tratarse como 50.

#### Scenario: Límite
- **GIVEN** hay 8 ventas registradas
- **WHEN** el frontend pide las facturas recientes con límite 5
- **THEN** recibe las 5 más recientes

#### Scenario: Límite excesivo
- **GIVEN** hay 80 ventas registradas
- **WHEN** el frontend pide las facturas recientes con límite 100000000
- **THEN** recibe las 50 más recientes

### Requirement: Buscar factura
El sistema SHALL aceptar `FAC-00984`, `fac-984` o `984`, con espacios alrededor, y devolver la factura o `null` si no existe. La factura trae `id`, `invoiceNumber`, `createdAt`, `paymentMethod`, `customerName`, `paymentReference`, `transferPlatform`, `total`, `returnDeadline` (fecha límite de devolución, ISO-8601), `isReturnable` e `items`. Cada ítem trae `id`, `productId`, `productName`, `icon`, `tone`, `unitPrice`, `quantity` y `returnedQuantity`.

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

#### Scenario: Fecha límite
- **GIVEN** la factura se registró el 2026-12-01T15:00:00.000Z
- **WHEN** se busca la factura
- **THEN** trae `returnDeadline` 2026-12-31T15:00:00.000Z, e `isReturnable` es verdadero mientras no haya pasado esa fecha

### Requirement: Registrar devolución
El sistema SHALL registrar en el turno abierto una devolución de `items` (`saleItemId`, `quantity`) con `reason` de la lista, `itemCondition` (`restock` | `waste`) y `refundMethod` (`cash` | `card` | `transfer` | `exchange`). El total sale del precio guardado en la venta. La devolución cuenta en el turno donde ocurre, aunque la venta sea de otro turno. Exige el permiso `sale_return.manage`, y la devolución MUST grabarse solo si el turno sigue abierto en ese momento.

#### Scenario: Devolución parcial
- **GIVEN** una línea vendida con 2 unidades a 12000
- **WHEN** se devuelve 1 unidad en efectivo
- **THEN** la respuesta trae `total` 12000, el `invoiceNumber` de la factura, `reason`, `itemCondition` y `refundMethod`, y los reembolsos en efectivo del turno suben 12000

#### Scenario: Venta de un turno anterior
- **GIVEN** una factura de un turno ya cerrado, registrada hace menos de 30 días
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

#### Scenario: Sin permiso de devolución
- **GIVEN** el rol del usuario en sesión no tiene `sale_return.manage`
- **WHEN** se intenta registrar una devolución
- **THEN** el sistema rechaza con `AUTH_PERMISSION_DENIED` y no guarda nada

### Requirement: Listar devoluciones del turno
El sistema SHALL devolver las devoluciones del turno abierto con `id`, `createdAt`, `invoiceNumber`, `total`, `reason`, `itemCondition` y `refundMethod`. Si no hay turno abierto, la lista SHALL estar vacía.

#### Scenario: Turno nuevo
- **GIVEN** se acaba de abrir un turno
- **WHEN** el frontend pide las devoluciones
- **THEN** la lista está vacía

### Requirement: Reposición del mismo producto
El sistema SHALL aceptar `refundMethod` `exchange` (reposición): el cliente entrega el producto y recibe otra unidad del mismo producto, sin devolución de dinero. La devolución queda registrada con su total y su motivo, pero MUST NOT sumar a los reembolsos en efectivo, tarjeta ni transferencia del turno, ni cambiar el efectivo esperado.

#### Scenario: Reposición de un producto defectuoso
- **GIVEN** una línea vendida con 2 unidades a 12000
- **WHEN** se devuelve 1 unidad con `refundMethod` `exchange` y motivo «Producto defectuoso»
- **THEN** la devolución se registra con `total` 12000 y `refundMethod` `exchange`, la línea queda con `returnedQuantity` 1 y los reembolsos del turno no cambian

#### Scenario: Reposición en la lista del turno
- **GIVEN** se registró una reposición en el turno abierto
- **WHEN** el frontend pide las devoluciones del turno
- **THEN** la reposición aparece con `refundMethod` `exchange` y la vista la muestra como «Reposición»

### Requirement: Reembolso en efectivo limitado a la caja
Un reembolso con `refundMethod` `cash` MUST NOT superar el efectivo esperado del turno en ese momento. Si lo supera, el sistema SHALL rechazar con el mensaje «El reembolso supera el efectivo en caja» y no guardar nada. El medio de reembolso puede ser distinto al medio con que se pagó la venta.

#### Scenario: Venta con tarjeta reembolsada en efectivo
- **GIVEN** una factura de 24000 pagada con `card` y un turno con efectivo esperado de 200000
- **WHEN** se devuelve 1 unidad de 12000 en efectivo
- **THEN** la devolución se registra y el efectivo esperado baja a 188000

#### Scenario: Caja sin efectivo suficiente
- **GIVEN** un turno con efectivo esperado de 5000
- **WHEN** se devuelve 1 unidad de 12000 en efectivo
- **THEN** el sistema rechaza con «El reembolso supera el efectivo en caja»

### Requirement: Plazo de devolución
El sistema SHALL aceptar devoluciones solo hasta 30 días después de la fecha de la venta. Pasado ese plazo SHALL rechazar con el mensaje «La factura superó el plazo de devolución de 30 días».

#### Scenario: Factura de hace 31 días
- **GIVEN** una factura registrada hace 31 días
- **WHEN** se intenta devolver uno de sus productos
- **THEN** el sistema rechaza con «La factura superó el plazo de devolución de 30 días»

#### Scenario: Factura de hace 29 días
- **GIVEN** una factura registrada hace 29 días
- **WHEN** se devuelve uno de sus productos
- **THEN** la devolución se registra

### Requirement: Plazo visible en la vista de devoluciones
El sistema SHALL entregar al frontend los días del plazo de devolución, y la vista de devoluciones SHALL mostrar siempre la nota «Se aceptan devoluciones hasta N días después de la venta», con N tomado del backend y no escrito en el frontend. Al mostrar una factura, la vista SHALL indicar la fecha límite. Si la factura está fuera de plazo, SHALL avisarlo y no permitir registrar la devolución.

#### Scenario: Nota del plazo
- **WHEN** el usuario abre la vista de devoluciones
- **THEN** ve la nota «Se aceptan devoluciones hasta 30 días después de la venta»

#### Scenario: Factura dentro del plazo
- **GIVEN** una factura registrada hace 10 días
- **WHEN** se busca la factura
- **THEN** la vista muestra hasta qué fecha se puede devolver y permite seleccionar productos

#### Scenario: Factura fuera del plazo
- **GIVEN** una factura registrada hace 31 días
- **WHEN** se busca la factura
- **THEN** la vista muestra «Esta factura superó el plazo de devolución» y el botón de devolver queda deshabilitado

### Requirement: Devoluciones simultáneas no superan lo vendido
El sistema MUST garantizar que, para cada línea vendida, la suma de las unidades devueltas nunca supere las unidades vendidas, incluso si llegan varias devoluciones al mismo tiempo. La devolución que superaría lo vendido SHALL rechazarse con «Cantidad a devolver inválida» sin guardar ninguna de sus líneas.

#### Scenario: Doble clic en Devolver
- **GIVEN** una línea con 1 unidad vendida y ninguna devuelta
- **WHEN** llegan a la vez dos devoluciones de esa unidad
- **THEN** una se registra y la otra se rechaza con «Cantidad a devolver inválida», y la línea queda con `returnedQuantity` 1

### Requirement: Devolución con total mayor que cero
El sistema SHALL rechazar con el mensaje «El total de la devolución debe ser mayor a cero» una devolución cuyo total, calculado con los precios guardados en la venta, sea 0.

#### Scenario: Producto vendido a precio 0
- **GIVEN** una línea vendida a precio unitario 0
- **WHEN** se intenta devolver solo esa línea
- **THEN** el sistema rechaza con «El total de la devolución debe ser mayor a cero»
