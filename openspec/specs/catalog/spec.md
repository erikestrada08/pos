# catalog Specification

## Purpose

Ofrece al punto de venta las categorías y productos vendibles, y sugiere productos
relacionados con lo que ya hay en el carrito para aumentar el ticket.

## Requirements

### Requirement: Listar categorías activas
El sistema SHALL devolver las categorías activas (sin `deleted_at`) con `id` y `name`, ordenadas por `sort_order` y luego por nombre.

#### Scenario: Categoría eliminada no aparece
- **GIVEN** una categoría con `deleted_at` asignado
- **WHEN** el frontend pide las categorías
- **THEN** la lista no incluye esa categoría

#### Scenario: Orden de las categorías
- **WHEN** el frontend pide las categorías
- **THEN** vienen ordenadas por `sort_order` ascendente y, a igual orden, por nombre

### Requirement: Listar productos activos
El sistema SHALL devolver los productos activos con `id`, `categoryId`, `barcode`, `name`, `shortName`, `price` (entero en pesos), `icon`, `tone` e `imagePath`.

#### Scenario: Producto sin imagen
- **GIVEN** un producto activo sin `image_path`
- **WHEN** el frontend pide los productos
- **THEN** ese producto trae `imagePath: null`

#### Scenario: Producto eliminado no aparece
- **GIVEN** un producto con `deleted_at` asignado
- **WHEN** el frontend pide los productos
- **THEN** la lista no lo incluye

### Requirement: Sugerir productos según el carrito
Dados los ids de los productos del carrito en el orden en que se agregaron, el sistema SHALL devolver hasta 3 productos activos sugeridos. Primero van las sugerencias del último producto agregado, en su orden de prioridad. Se excluyen los que ya están en el carrito y los repetidos.

#### Scenario: Prioridad al último agregado
- **GIVEN** el producto 10 sugiere [11, 12] y el producto 9 sugiere [6, 7]
- **WHEN** el carrito tiene [10, 9]
- **THEN** la respuesta es los productos [6, 7, 11], en ese orden

#### Scenario: Excluye lo que ya está en el carrito
- **GIVEN** el producto 1 sugiere [5, 4, 8]
- **WHEN** el carrito tiene [1, 5]
- **THEN** la respuesta no incluye el producto 5

#### Scenario: Carrito vacío
- **WHEN** el carrito está vacío
- **THEN** la respuesta es una lista vacía

#### Scenario: Máximo tres sugerencias
- **WHEN** los productos del carrito suman más de tres sugerencias posibles
- **THEN** la respuesta tiene exactamente tres productos

### Requirement: Catálogo inicial
Una base de datos nueva SHALL arrancar con un catálogo de ejemplo: 4 categorías, 12 productos con código de barras, y sus sugerencias.

#### Scenario: Primer arranque
- **WHEN** la app arranca sin un archivo de base de datos previo
- **THEN** el listado de productos devuelve los 12 productos de ejemplo
