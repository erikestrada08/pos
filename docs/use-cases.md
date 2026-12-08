# Casos de uso

**Actor:** Cajero: un usuario con cédula, PIN y rol. Varios pueden turnarse en el
mismo equipo, pero hay una sola sesión a la vez. **Apoyo:** lector de códigos de barras
(teclado), datáfono (externo; el cajero confirma el cobro a mano).
**Sistema:** el temporizador de inactividad y la suspensión del equipo, que bloquean la sesión.

```mermaid
flowchart LR
    cajero(["👤 Cajero"])
    sistema(["⏱️ Sistema"])

    subgraph Sesión
        CU00(["CU-00 Iniciar sesión y bloquear"])
    end
    subgraph Turno
        CU01(["CU-01 Abrir caja"])
        CU07(["CU-07 Cerrar caja"])
        CU08(["CU-08 Ver indicadores del turno"])
    end
    subgraph Venta
        CU02(["CU-02 Buscar producto"])
        CU03(["CU-03 Armar carrito"])
        CU04(["CU-04 Cobrar venta"])
    end
    subgraph Caja
        CU05(["CU-05 Registrar movimiento"])
        CU06(["CU-06 Registrar devolución"])
    end

    cajero --- CU00 & CU01 & CU02 & CU03 & CU04 & CU05 & CU06 & CU07 & CU08
    sistema --- CU00
    CU04 -. incluye .-> CU03
    CU02 -. extiende .-> CU03
```

Todos los casos **requieren una sesión iniciada** (CU-00): cada venta, movimiento,
devolución, apertura y cierre queda a nombre del usuario en sesión. Todos, salvo CU-00 y
CU-01, **requieren un turno abierto**. Con la caja cerrada la venta, los movimientos y
las devoluciones quedan bloqueados.

---

## CU-00 Iniciar sesión y bloquear

```mermaid
stateDiagram-v2
    direction LR
    [*] --> SinSesion: Arranque
    SinSesion --> Activa: Cédula + PIN correctos
    Activa --> Activa: Actividad (renueva el plazo)
    Activa --> Bloqueada: N min sin actividad
    Activa --> Bloqueada: Equipo suspendido
    Activa --> Bloqueada: Botón «Bloquear»
    Bloqueada --> Activa: Cualquier usuario entra (carrito y vista intactos)

    SinSesion: Sin sesión
    Activa: Sesión activa
    Bloqueada: Bloqueada
```

| | |
|---|---|
| **Pre** | Existe un usuario activo con rol (en desarrollo: `go run ./cmd/devseed`, cédula `1000000001`, PIN `1234`). |
| **Flujo** | 1. Al arrancar se ve la pantalla de login encima del POS. 2. Escribe la cédula. 3. Escribe el PIN de 4 dígitos (solo números). 4. **Enter** o **Ingresar** (también envía al completar el PIN). 5. Entra al POS: el encabezado muestra sus iniciales y su nombre. |
| **Bloqueo** | La sesión se bloquea tras `session_setting.idle_timeout_minutes` (5 por defecto) sin teclado, mouse, toque ni lector; al suspender el equipo si `lock_on_suspend` = 1; o con el botón **Bloquear** del encabezado. El login muestra el motivo: «Sesión bloqueada por inactividad», «Sesión bloqueada por suspensión del equipo», «Sesión bloqueada» o «La sesión expiró, inicia sesión». |
| **Post** | Al bloquear, el carrito, la pantalla y el turno siguen intactos; quien vuelva a entrar continúa donde quedó y lo que haga queda a su nombre. Al desbloquear solo se recarga el estado de la caja. |
| **Reglas** | El backend es la autoridad: rechaza con `AUTH_SESSION_REQUIRED` toda operación que llegue sin sesión vigente, aunque el frontend no se haya bloqueado. Mientras está bloqueado, F2, F9 y Esc no actúan. El PIN se guarda como hash bcrypt y nunca vuelve al frontend. La sesión trae los permisos del rol (todavía no ocultan botones). |
| **Errores** | Cédula vacía · PIN que no tiene 4 dígitos · «Cédula o PIN incorrectos» (el mismo mensaje si la cédula no existe, el usuario está inactivo o el PIN no coincide); el PIN se limpia. |
| **Datos** | `user`, `role`, `permission`, `role_permission`, `session_setting` |

## CU-01 Abrir caja

| | |
|---|---|
| **Pre** | La caja elegida no tiene turno abierto. |
| **Flujo** | 1. Clic en **Abrir caja** → panel lateral. 2. Elige la caja. 3. Ve la base sugerida (base del último cierre, o $200.000). 4. Escribe la base real contada y una nota opcional. 5. Confirma. |
| **Post** | Turno nuevo (número consecutivo) con hora de apertura, base, meta y el usuario en sesión como quien lo abre. Movimientos y devoluciones del turno empiezan vacíos. Vuelve a la venta con la búsqueda enfocada. |
| **Errores** | Ya hay un turno abierto en esa caja · base negativa. |
| **Datos** | `shift` |

## CU-02 Buscar producto

| | |
|---|---|
| **Flujo** | 1. **F2** o clic en la búsqueda. 2. Escribe nombre o código → la cuadrícula se filtra al instante. 3. Opcional: filtra por categoría. **Esc** limpia la búsqueda. |
| **Alterno** | Lector de barras: el código exacto + **Enter** agrega el producto al carrito (CU-03) y limpia la búsqueda. |
| **Datos** | `product`, `category` |

## CU-03 Armar carrito

| | |
|---|---|
| **Flujo** | 1. Clic en una tarjeta → se agrega 1 unidad (o suma si ya está). 2. Ajusta la cantidad con − / +; en 0 la línea se quita. 3. Puede quitar una línea o vaciar el carrito. |
| **Alterno** | Agregar desde **Sugerencias** (hasta 3 productos relacionados con lo que hay en el carrito). |
| **Reglas** | La línea guarda nombre y precio del momento. Total = Σ precio × cantidad. |
| **Datos** | `product_suggestion` (solo lectura) |

## CU-04 Cobrar venta

| | |
|---|---|
| **Pre** | Carrito con al menos un producto. |
| **Flujo** | 1. **F9** o **Cobrar** → modal con total y número de factura. 2. Elige el medio (por defecto efectivo). 3. Completa los datos del medio. 4. **Enter** / **F9** / **Confirmar pago**. |
| **Medios** | **Efectivo:** recibido = total por defecto; botones rápidos (exacto y redondeos a $10k, $50k, $100k); muestra **Cambio** o **Falta**. · **Datáfono:** n.º de aprobación opcional. · **Transferencia:** plataforma (Nequi, Daviplata, Bancolombia, Otra) y referencia opcional. · **Mixto:** reparte entre los tres; el sobrante solo puede salir del efectivo y se entrega como cambio. |
| **Post** | Factura `FAC-#####` consecutiva, aviso con el cambio, carrito vacío, indicadores actualizados. |
| **Reglas** | El backend recalcula precios. Efectivo neto + datáfono + transferencia = total. No se confirma si falta dinero. |
| **Datos** | `sale`, `sale_item` |

## CU-05 Registrar movimiento de caja

| | |
|---|---|
| **Flujo** | 1. **Ingresos/Egresos**. 2. Elige el tipo (ingreso / egreso) → las categorías cambian. 3. Categoría, monto y nota opcional. 4. **Guardar movimiento**. |
| **Post** | Aparece en el historial del turno con sus totales de ingresos y egresos. |
| **Reglas** | Monto entero > 0. Ejemplos: *Ingreso:* ajuste de sencillo, abono de cliente. *Egreso:* pago a proveedor, retiro parcial. |
| **Datos** | `cash_movement`, `cash_movement_category` |

## CU-06 Registrar devolución

| | |
|---|---|
| **Flujo** | 1. **Devolución**. 2. Busca la factura (`FAC-00984` o `984`) o elige una reciente. 3. Marca los productos y la cantidad a devolver. 4. Motivo, estado del producto (vuelve a stock / merma) y medio de reembolso. 5. **Confirmar devolución**. |
| **Post** | La devolución queda en la lista del turno; la factura muestra lo ya devuelto. Las ventas netas bajan y, si el reembolso fue en efectivo, se descuenta del efectivo esperado. |
| **Reglas** | Cantidad ≤ comprado − ya devuelto. Puede hacerse en un turno distinto al de la venta; cuenta en el turno donde ocurre. |
| **Errores** | Factura no encontrada · nada seleccionado. |
| **Datos** | `sale_return`, `sale_return_item` |

## CU-07 Cerrar caja

| | |
|---|---|
| **Flujo** | 1. **Cerrar caja** → panel con **arqueo ciego** (no muestra el esperado). 2. Cuenta billetes por denominación ($100.000 … $1.000) y monedas → total contado. 3. Revisa datáfono y transferencias del turno. 4. Fija la base para el próximo turno → ve el efectivo a entregar. 5. **Cerrar caja** → pide confirmación → **Confirmar cierre**. |
| **Post** | El turno guarda al usuario en sesión como quien lo cierra (puede ser distinto de quien lo abrió). Muestra la **auditoría**: esperado, contado y diferencia (**Cuadre exacto / Faltante / Sobrante**) con el desglose. La caja queda cerrada y el último cierre se ve en la pantalla de venta. |
| **Reglas** | Esperado = base + ventas en efectivo + ingresos − egresos − devoluciones en efectivo. Diferencia = contado − esperado. Si cambia el conteo después de pedir confirmación, debe volver a confirmar. El conteo no se modifica después de cerrar. |
| **Datos** | `shift`, `shift_cash_count` |

## CU-08 Ver indicadores del turno

| | |
|---|---|
| **Flujo** | Siempre visible bajo el encabezado: avance de la meta (%), ventas netas / meta, tickets y promedio por ticket. |
| **Reglas** | Ventas netas = ventas − devoluciones. Promedio = ventas netas / tickets. Con la caja cerrada: "Meta del turno: inactiva". |

---

## Atajos

| Tecla | Acción |
|---|---|
| **F2** | Ir a la venta y enfocar la búsqueda |
| **F9** | Abrir el cobro; dentro del cobro, confirmarlo |
| **Enter** | Confirmar el cobro · agregar por código de barras |
| **Esc** | Cerrar modal o panel → volver a la venta → limpiar la búsqueda |

Con la sesión bloqueada (CU-00) ningún atajo actúa sobre la venta.

## Fuera de alcance en v1

Sincronización con la nube · pantalla para administrar usuarios y roles · ocultar
botones según permisos · recuperar el PIN · bloqueo por intentos fallidos · inventario y existencias
(«vuelve a stock» solo se registra) · impresión de tickets y cajón monedero
(`internal/hardware`, más adelante) · edición del catálogo desde la app.
