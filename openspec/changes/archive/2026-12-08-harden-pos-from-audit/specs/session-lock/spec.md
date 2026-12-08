# Spec Delta

## ADDED Requirements

### Requirement: Duración máxima de la sesión
El sistema SHALL cerrar la sesión cuando pasan 12 horas desde que inició, aunque haya actividad constante. El backend MUST rechazar con `AUTH_SESSION_REQUIRED` toda operación que llegue después de ese plazo, y el frontend SHALL mostrar el login como en el bloqueo por inactividad.

#### Scenario: Sesión de más de 12 horas con actividad
- **GIVEN** una sesión que inició hace 12 horas y tuvo actividad hace 1 minuto
- **WHEN** llega una venta
- **THEN** el sistema la rechaza con `AUTH_SESSION_REQUIRED` y hay que volver a iniciar sesión

#### Scenario: Sesión dentro del plazo
- **GIVEN** una sesión que inició hace 11 horas y tuvo actividad hace 1 minuto
- **WHEN** llega una venta válida
- **THEN** la venta se registra
