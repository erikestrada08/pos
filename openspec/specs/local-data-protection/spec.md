# local-data-protection Specification

## Purpose

Protege los datos que el POS guarda en el equipo y lo que deja ver de su funcionamiento interno: quién puede leer el archivo de la base de datos y qué detalle de un error inesperado llega a la pantalla.

## Requirements

### Requirement: Archivo de base de datos privado
El sistema MUST guardar la base de datos en una carpeta que solo pueda abrir la cuenta del sistema operativo que ejecuta el POS, y el archivo de la base MUST poder leerlo y escribirlo solo esa cuenta. Al arrancar, el sistema SHALL corregir los permisos de una carpeta o un archivo que ya existían con permisos más abiertos.

#### Scenario: Base nueva
- **WHEN** la app arranca por primera vez en un equipo Linux
- **THEN** la carpeta de la app tiene permisos `0700` y `pos.db` tiene permisos `0600`

#### Scenario: Base existente con permisos abiertos
- **GIVEN** `pos.db` existe con permisos `0644` y su carpeta con `0755`
- **WHEN** la app arranca
- **THEN** `pos.db` queda con `0600` y la carpeta con `0700`, y los datos se conservan

### Requirement: Errores internos sin detalle técnico
Cuando una operación falla por una causa que no es una regla del negocio (fallo de la base, del disco o un error inesperado), el sistema SHALL responder al frontend con el código `INTERNAL_ERROR` y el mensaje «Ocurrió un error, intenta de nuevo», y MUST NOT incluir rutas de archivos, SQL ni mensajes del motor de base de datos. El detalle SHALL quedar en el log de la app, sin PIN ni hash de PIN. Los errores de negocio conservan su código y mensaje.

#### Scenario: Falla de la base de datos
- **GIVEN** la base de datos no se puede escribir
- **WHEN** se registra una venta
- **THEN** el frontend recibe el código `INTERNAL_ERROR` con el mensaje «Ocurrió un error, intenta de nuevo», y el log de la app trae el detalle técnico

#### Scenario: Error de negocio
- **GIVEN** no hay turno abierto
- **WHEN** se registra una venta
- **THEN** el frontend recibe el código `REGISTER_CLOSED` con el mensaje «La caja está cerrada»
