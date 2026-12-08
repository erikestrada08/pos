# POS de escritorio — Go + Wails v2

Punto de venta de escritorio para una tienda (Colombia). Frontend en Vue,
backend en Go, base de datos local SQLite. La referencia de diseño es
`prototipo/pos.html`.

## Entorno

Desarrollo local, sin Docker. Requiere Go, Node (nvm) y la CLI de Wails v2.

En Linux Mint 22 / Ubuntu 24.04 solo existe WebKitGTK 4.1, así que el proyecto
compila con el tag `webkit2_41`. Ya está puesto en `wails.json`
(`"build:tags": "webkit2_41"`), por eso `wails dev` y `wails build` no necesitan
flags. `wails doctor` seguirá diciendo "libwebkit Not Found" porque solo busca
la 4.0: se puede ignorar.

### Comandos del día a día

```bash
wails dev                       # app de escritorio con recarga en caliente (Go + Vite)
wails build                     # binario de producción en build/bin/pos
./build/bin/pos                 # ejecutar el binario compilado

cd frontend && npm install      # instalar dependencias del frontend
cd frontend && npm run build    # compilar solo el frontend a frontend/dist

go run ./cmd/devseed -dev       # crear el rol «Cajero jefe» y el usuario de prueba (idempotente)
go vet ./...                    # revisar el código Go
go test ./...                   # pruebas de Go
./scripts/security-check.sh     # vet, test -race, govulncheck, gosec y control de SQL armado (antes de entregar)
wails generate module           # regenerar los bindings de frontend/wailsjs tras cambiar métodos expuestos
```

Mientras corre `wails dev`, el frontend también se puede abrir desde un
navegador en http://localhost:34115 (sirve para usar las DevTools). El frontend
ya no funciona solo con `npm run dev`: necesita los servicios de Go.

### Base de datos

El archivo SQLite vive en `~/.config/pos/pos.db` (en Linux; en general
`os.UserConfigDir()/pos/pos.db`). Las migraciones de `internal/database/migrations`
se aplican solas al arrancar; una base nueva trae el catálogo de ejemplo, las cajas,
las categorías de movimiento, el catálogo de permisos y la configuración de sesión,
pero **ningún rol ni usuario**. Para empezar de cero, cerrar la app y
borrar `pos.db` (y `pos.db-wal` / `pos.db-shm` si existen).

### Usuarios de prueba

Las migraciones no crean usuarios. Para poder entrar en desarrollo:

```bash
rm -f ~/.config/pos/pos.db ~/.config/pos/pos.db-wal ~/.config/pos/pos.db-shm   # solo una vez tras la migración 0007
go run ./cmd/devseed -dev       # aplica las migraciones y crea el rol y el usuario de prueba
wails dev                       # entrar con cédula 1000000001 y PIN 1234 (Juan Pérez Gómez)
```

La migración `0007_auth.sql` reemplaza la tabla `cashier` por `user`: una base de
desarrollo que ya tenga turnos no migra y hay que borrarla una vez.
`go run ./cmd/devseed -dev` se puede correr varias veces sin duplicar datos (`cmd/devseed/dev_seed.sql`).
Sin `-dev` no escribe nada: crea un usuario con PIN conocido y no debe correrse en la base de la tienda.
La sesión vence tras `session_setting.idle_timeout_minutes` (5 por defecto) sin actividad
o al suspender el equipo (`session_setting.lock_on_suspend`).

## Stack

- **Go + Wails v2** (rama estable v2, no v3).
- **SQLite con `modernc.org/sqlite`** (Go puro, sin CGO). No usar `mattn/go-sqlite3`.
- **Vue 3 con Options API en JavaScript** (sin TypeScript).
- **Pinia** con stores en estilo opciones.
- **Vue Router** con `createWebHashHistory` (la app se sirve desde el asset server de Wails).
- **Tailwind CSS v4** compilado con Vite (`@tailwindcss/vite`). El modo oscuro va por clase:
  `@custom-variant dark` en `src/style.css` y la clase `dark` en `<html>`.
- Fuente Inter servida localmente (`@fontsource-variable/inter`): la app funciona sin internet.

## Backend (Go)

> **REGLA OBLIGATORIA:** antes de escribir, revisar o refactorizar cualquier
> código Go de este proyecto (`main.go`, `internal/**`, migraciones), carga la
> skill **`go-wails-coding-standards`** con la herramienta Skill y síguela al pie
> de la letra. Si algo de este archivo contradice la skill, manda la skill.

```
main.go                  el ÚNICO lugar que conecta todo (abre la BD, crea servicios, SetContext, Bind)
internal/
  domain/                DomainError, UserID e InitialsOf compartidos
  auth/                  user, role, permission, session_setting; sesión en memoria y bloqueo por suspensión
  catalog/               category, product, product_suggestion
  shifts/                register, shift, shift_cash_count
  sales/                 sale, sale_item
  cashmovements/         cash_movement_category, cash_movement
  returns/               sale_return, sale_return_item
  hardware/              impresora, cajón monedero, lector de códigos
  database/              conexión SQLite, migraciones y utilidades para `IN (...)`
  database/migrations/   archivos .sql embebidos (NNNN_nombre.sql, uno por módulo + semilla)
  database/databasetest/ helper de pruebas: base temporal ya migrada
cmd/devseed/             semilla de desarrollo (rol «Cajero jefe» + usuario de prueba); no es una migración
docs/
  data-model.md          diagrama entidad-relación (fuente de verdad de las tablas)
  use-cases.md           casos de uso
```

- Cada módulo sigue la estructura de la skill: `models.go`, `requests.go`,
  `resources.go`, `errors.go`, `services.go` y `store.go`, más `readers.go` si
  entrega datos a otros módulos.
- Hay un Service bindeado por entidad (`catalog.ProductService`,
  `shifts.ShiftService`, …) con verbos `Index`/`Show`/`Store`/`Update`.
- Lo que un módulo le da a otro sale por un **Reader** (`catalog.ProductReader`,
  `shifts.OpenShiftReader`, `sales.SaleReader`, `*.ShiftTotalsReader`,
  `auth.ActingUserReader`) que no se bindea; el consumidor declara una interfaz
  con lo que necesita. `shifts` no importa a nadie: declara las interfaces de totales que implementan `sales`,
  `cashmovements` y `returns`.
- Las tablas, columnas, restricciones e índices salen de `docs/data-model.md`.
- Un módulo no importa el `Store` de otro. Si necesita algo de otro módulo, lo
  recibe ya construido desde `main.go`.
- El backend es la autoridad: recalcula precios y totales, no confía en lo que
  manda el frontend.
- Toda operación que escribe (venta, movimiento, devolución, abrir y cerrar turno)
  pide el usuario a un `ActingUserFinder` (implementado por `auth.ActingUserReader`)
  y falla con `AUTH_SESSION_REQUIRED` si no hay sesión vigente.
- El contrato con el frontend son las funciones de `frontend/src/services/backend.js`:
  los Requests y Resources de Go usan los mismos nombres de campo (tags `json` en camelCase).

## Frontend

```
frontend/src/
  layouts/      AppLayout (todo), LoginLayout (capa de login encima), SaleLayout (catálogo + carrito), PageLayout (páginas con «Volver a venta»)
  views/        SaleView, MovementsView, ReturnsView
  components/   base/ (genéricos, sin negocio) y header/ login/ sale/ payment/ shift/ movements/ returns/
  stores/       session, shift, cart, catalog, movements, returns, ui
  services/     backend.js (fachada) y backend.wails.js (bindings de Go)
  utils/        money.js, hotkeys.js, idle.js (inactividad), format.js (formatTime, etiquetas), styles.js
  router/       / (venta), /movimientos, /devoluciones
```

- **Los componentes nunca llaman al backend.** Componentes → stores → `services/backend.js`.
- `backend.js` reexporta `backend.wails.js`, que llama a los bindings generados
  en `frontend/wailsjs/go/<paquete>/<Servicio>` y convierte los errores de dominio
  de Go (JSON con `code` y `message`) en `Error(message)` con `code`. Si se
  agrega o cambia un método expuesto: `wails generate module` y actualizar
  `backend.wails.js` y la lista de `backend.js`.
- Nada de datos quemados en componentes: productos, categorías, cajas,
  denominaciones, motivos, etc. vienen del backend a través de un store.
  En los componentes solo van textos de la interfaz y opciones fijas de la UI.
- Atajos globales (F2 buscar, F9 cobrar, Esc cerrar/volver): se registran y
  quitan en `AppLayout` con `utils/hotkeys.js`.
- Los componentes se comunican entre sí a través de los stores (p. ej. F2 pide
  foco al buscador con `ui.requestSearchFocus()`), no con eventos globales.

## Convenciones

- **Dinero en enteros**: pesos colombianos sin decimales (`int64` en Go,
  `Number` entero en JS). Nunca floats para dinero. Formatear solo al mostrar
  con `formatMoney` / `formatCompact`; leer campos con `parseMoney`.
- **Todo el código en inglés**: paquetes y tipos de Go, tablas y columnas,
  funciones de `backend.js`, campos de los datos (`price`, `quantity`,
  `invoiceNumber`), stores, componentes, props y métodos. Los textos que ve el
  usuario siguen en español.
- **Nombres claros**: cada variable dice qué contiene, con palabras sencillas
  (`customer`, `total`, `quantityBySaleItemId`). Nada de `x`, `n`, `i`, `tmp` ni
  abreviaturas (`qty`, `amt`). Solo se permiten `ctx`, `err` e `id`. Aplica
  también al frontend.
- **Valores de dominio en inglés**: `cash | card | transfer | mixed`,
  `in | out`, `restock | waste`, `open | closed`.
- **Fechas** como timestamps ISO-8601; se formatean al mostrar con `formatTime`.
- Diseño: zinc neutro + verde esmeralda solo para acciones de dinero; iconos de
  línea (`AppIcon`); cifras con la clase `num` (tabulares).
- Tailwind: escribir clases completas (nada de `bg-${color}-50`); usar mapas
  de clases literales como en `utils/format.js` y `Badge.vue`.

## Alcance de v1

- Sin sincronización con la nube: todo es local (SQLite en el equipo).
- Una sesión a la vez por equipo (cédula + PIN de 4 dígitos); varios usuarios pueden turnarse.

## REGLA ESTRICTA DE VUE: todo con Options API

- Cada componente usa `<script>` con
  `export default { name, props, emits, data, computed, watch, methods, mounted, beforeUnmount }`
  (solo las opciones que necesite).
- **Prohibido**: `<script setup>`, `setup()`, `ref()`, `reactive()`, `computed()`
  importado de `vue`, `watch()` importado de `vue` y composables `useX`
  propios.
- Pinia en estilo opciones:
  `defineStore('cart', { state, getters, actions })`. En los componentes se
  usa `mapState`, `mapActions` o `mapStores`; nunca se llama `useXStore()`
  dentro de un componente.
- Lógica reutilizable: funciones puras en `utils/` o mixins. No composables.
- Los componentes declaran siempre `name` y `emits`.
