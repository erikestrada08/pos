# Backend Go

Antes de escribir, revisar o refactorizar código en esta carpeta, carga la skill
**`go-wails-coding-standards`** (herramienta Skill) y cumple su checklist antes de
entregar. Las tablas salen de `docs/data-model.md`, los flujos de
`docs/use-cases.md` y el contrato con el frontend de
`frontend/src/services/backend.js`.

## Reglas que no cubre la skill

- **Transacciones:** dentro de una transacción, toda consulta usa el `*sql.Tx`
  (o un `database.Querier` que lo recibe), nunca el `*sql.DB`. La base tiene una
  sola conexión (`SetMaxOpenConns(1)`): consultar con el `*sql.DB` mientras la
  transacción está abierta bloquea la app.
- **Escrituras de dinero:** el encabezado se inserta con
  `INSERT … SELECT … WHERE shift.status = 'open'` y se revisa `RowsAffected`, para
  que nada entre en un turno que se cerró en el camino.
- **SQL armado:** `fmt.Sprintf` en un `store.go` solo puede interpolar
  `database.Placeholders` o `database.ValueGroups`. `scripts/security-check.sh` lo
  revisa.
- **`hardware`:**
  - nunca ejecutar comandos con `sh -c` ni armar líneas de comando con datos;
  - los dispositivos (impresora, cajón, lector) salen de una lista blanca que
    define el backend, nunca de una ruta que mande el frontend;
  - el cajón monedero solo se abre como efecto de una operación ya grabada (venta en
    efectivo, movimiento o devolución), nunca por un método expuesto suelto.
