# Proposal

## Why

La auditoría de seguridad y rendimiento (`docs/audits/2026-12-08_17-21_auditoria.md`, 2026-12-08) encontró 2 problemas críticos y 5 altos. Los principales: el backend nunca verifica los permisos del rol, las cantidades enormes desbordan los totales y permiten devolver más dinero del cobrado, y las devoluciones y el cierre de turno no son atómicos a pesar de que Wails atiende cada llamada en su propia goroutine. Este cambio aplica todas las correcciones de la auditoría antes de llevar el POS a una tienda real, donde cualquier usuario con sesión podría sacar efectivo del cajón o dejar la caja sin poder cerrarse.

## What Changes

- **Permisos en el backend (C1):** cada venta, apertura, cierre, movimiento y devolución exige el permiso del rol en el servidor. Sin el permiso, la respuesta es `AUTH_PERMISSION_DENIED` y no se graba nada.
- **Topes de dominio y aritmética segura (C2, A5, M3):** cantidad por línea ≤ 9.999, montos ≤ 1.000.000.000, máximo de líneas por venta, notas y referencias con longitud máxima, cédula de 5 a 15 dígitos. Las multiplicaciones de dinero detectan el desbordamiento. Triggers en SQLite repiten los topes como defensa.
- **Atomicidad (A1, A2, B2):**
  - Ventas, movimientos y devoluciones solo se graban si el turno sigue abierto, y en la misma sentencia que lo comprueba.
  - Una devolución no puede superar lo vendido, aunque lleguen dos a la vez.
  - El cierre calcula los totales dentro de su transacción.
  - Solo puede haber un turno abierto en el equipo.
- **Límite de intentos de PIN (A3):** tras 5 intentos fallidos con una cédula, esa cédula queda bloqueada 5 minutos. El tiempo de respuesta es el mismo exista o no la cédula.
- **Reglas de devolución (A4, B7):**
  - El reembolso puede hacerse por cualquier medio, aunque sea distinto al de la venta.
  - Nuevo medio **`exchange` (reposición)**: el cliente recibe otra unidad del mismo producto, sin mover dinero.
  - Un reembolso en efectivo no puede superar el efectivo de la caja.
  - La devolución se permite solo hasta 30 días después de la venta, y su total debe ser mayor que cero.
  - La vista de devoluciones muestra siempre la nota del plazo (los días vienen del backend), la fecha límite de cada factura y el aviso cuando ya venció.
- **Cédula enmascarada en el login:** se ven solo los últimos 4 dígitos (`••••••0001`), y un botón de ojo la muestra completa mientras se mantiene presionado.
- **Retiros sin dejar la caja en negativo (M5):** un egreso no puede superar el efectivo esperado del turno.
- **BREAKING — cambio calculado por el backend (M4):** `createSale` deja de enviar `changeGiven` y envía `cashReceived`. El backend calcula el cambio. La plataforma de transferencia se exige siempre que haya monto por transferencia, también en pagos mixtos.
- **Facturas recientes con tope (M2):** máximo 50.
- **Protección de datos locales (M1, B3):** carpeta `0700` y `pos.db` `0600`. Los errores internos llegan al frontend como un mensaje genérico, y el detalle queda en el log.
- **Sesión con duración máxima de 12 horas (B4)**, además del tiempo de inactividad.
- **La semilla de desarrollo exige una bandera explícita (B6).**
- **Mantenimiento (B1, B9):** actualizar `golang.org/x/crypto` y agregar `scripts/security-check.sh` (vet, test -race, govulncheck, gosec sin G201).
- **Rendimiento (R2–R4):**
  - El cierre guarda sus totales, así que el estado de caja no los recalcula.
  - Se quita la consulta extra después de cada venta.
  - Queda documentada la regla «dentro de una transacción, usar el `*sql.Tx`».

Fuera de alcance, con la decisión registrada en `design.md`:
- **R1:** se mantiene `synchronous=FULL`.
- **R5:** la paginación del catálogo se deja para cuando el catálogo crezca.
- **B5:** se conserva la cédula recordada, pero se muestra enmascarada.
- **B8:** `hardware` sigue vacío; solo se documentan reglas.
- **Cierre de sesión al cambiar un usuario:** todavía no existe la administración de usuarios.

## Capabilities

### New Capabilities
- `local-data-protection`: permisos del archivo de base de datos y su carpeta, y manejo de errores internos que llegan al frontend.

### Modified Capabilities
- `access-control`: el backend exige los permisos en las operaciones sensibles; la semilla de desarrollo pide confirmación explícita.
- `user-auth`: límite de intentos fallidos, tiempo de respuesta uniforme, formato de la cédula y cédula enmascarada en el login.
- `session-lock`: duración máxima de la sesión.
- `sales`: topes de cantidad, montos y líneas; cambio calculado por el backend con `cashReceived`; plataforma obligatoria con transferencia en pago mixto; venta solo en turno abierto de forma atómica.
- `sale-returns`: tope de facturas recientes; reposición (`exchange`); reembolso en efectivo limitado a la caja; plazo de 30 días visible en la vista y en la factura (`returnDeadline`, `isReturnable`); atomicidad frente a lo vendido; total mayor que cero.
- `cash-movements`: tope de monto y de nota; egreso que no supera el efectivo esperado; inserción atómica en turno abierto.
- `cash-shifts`: topes en apertura y arqueo; un solo turno abierto garantizado; cierre atómico con totales guardados.

## Impact

- **Go:**
  - `internal/domain` (topes, `MultiplyMoney`, códigos de permiso, `ErrInternal`).
  - `internal/auth` (permisos, intentos, duración máxima).
  - Stores y Services de `sales`, `returns`, `cashmovements` y `shifts`.
  - `internal/database` (permisos de archivo, `Querier`, migración `0008`).
  - `main.go` (`ErrorFormatter`).
  - `cmd/devseed`.
- **Base de datos:** migración `0008_hardening.sql`:
  - se recrea `sale_return` para admitir `exchange` y agregar `sale_id`;
  - columnas de totales en `shift`;
  - triggers de topes, de devolución y de turno único.

  El migrador desactiva las llaves foráneas mientras recrea tablas y las verifica con `foreign_key_check` antes de confirmar. Actualizar `docs/data-model.md`.
- **Frontend:**
  - `services/backend.wails.js` y `backend.js`: `createSale` con `cashReceived`.
  - `components/payment/PaymentModal.vue` y `stores/cart.js`.
  - Devoluciones: nota del plazo, fecha límite y aviso de factura vencida en `ReturnsView`/`InvoiceSearch`; opción «Reposición» en `ReturnDetailsForm.vue` y su etiqueta en `utils/format.js`.
  - Login: `components/base/MaskedInput.vue` (genérico) con el botón de ojo, usado en `LoginForm.vue`.
  - Mensajes nuevos: permiso denegado, demasiados intentos, devolución fuera de plazo, egreso o reembolso mayor que la caja.
  - Regenerar los bindings con `wails generate module`.
- **Dependencias:** `golang.org/x/crypto@latest`. Herramientas `govulncheck` y `gosec` vía `go run`.
- **Documentación:** `CLAUDE.md` (bandera de la semilla, script de seguridad), `internal/CLAUDE.md` (regla de transacciones), `docs/audits/2026-12-08_17-21_auditoria.md` (estado de cada hallazgo).
