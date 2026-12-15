# Contrato: componentes del sistema de diseño

Todos viven en `frontend/src/diseno/`, se exportan desde `src/diseno/index.ts` y son la única
forma de construir pantallas (RI-001, RI-009). Cada uno tiene prueba unitaria con axe
(`vitest-axe` sobre jsdom) y una historia en la página «Sistema de diseño» (`/diseno`, solo en
desarrollo). Un componente nuevo se añade aquí antes de usarse.

| Componente | Propiedades principales | Accesibilidad y comportamiento |
|---|---|---|
| `Boton` | `variante`: `primario` \| `secundario` \| `peligro` \| `fantasma`; `icono?`; `cargando?`; `tamano`: `normal` \| `grande` | `<button>` nativo; con `cargando` queda `aria-busy` y deshabilitado; mínimo 44 × 44 px (FR-019) |
| `BotonEnlace` | igual que `Boton` + `a` | `<a>` con apariencia de botón para navegación |
| `Campo` | `etiqueta`, `ayuda?`, `error?`, `tipo` | `<label>` asociado, `aria-describedby` a ayuda y error, `aria-invalid` |
| `Lista` | `etiqueta`, `opciones`, `valor`, `alCambiar`, `activo?` | Patrón «select-only combobox» de APG (R-08); `activo` pinta el resaltado celeste |
| `Casilla` | `etiqueta`, `marcada`, `alCambiar` | `<input type="checkbox">` nativo con estilo |
| `SubirArchivo` | `etiqueta`, `aceptar`, `tamanoMaximo`, `alElegir` | Arrastrar o elegir; anuncia el archivo elegido; mismas validaciones de 001 |
| `Tabla<T>` | `titulo`, `columnas` (`titulo`, `celda`, `numerica?`, `ancho?`, `ordenable?`), `filas`, `clave`, `vacio`, `porPagina?` | `<caption>`, `scope="col"`, `aria-sort`; más de 25 filas → `Paginacion` debajo (FR-021a, R-07); la página va en `?pagina=` y el tamaño en la preferencia `serums.por-pagina`; ordenar o filtrar vuelve a la página 1 y se anuncia; densidad de la preferencia; números a la derecha con `tabular-nums` |
| `TablaLigera<T>` | `titulo`, `columnas` (`titulo`, `celda`, `numerica?`, `tituloOculto?`, `principal?`), `filas`, `clave`, `desplazable?` | Tabla corta sin orden ni paginación propia (tablero, totales, páginas que trae el servidor junto con `Paginacion`); `<caption>` para lectores; con `desplazable` la caja es `role="region"` con nombre y `tabindex="0"` |
| `Dialogo` | `titulo`, `abierto`, `alCerrar`, `acciones` | `<dialog>` modal nativo, foco atrapado y devuelto, Esc cierra |
| `Aviso` | `tono`: `info` \| `exito` \| `error`; `titulo`; `vivo?` | Ícono + texto (nunca solo color); `vivo` usa `role="status"` o `role="alert"` según el tono |
| `Estado` | `tipo`: `cargando` \| `vacio` \| `error`; `mensaje`; `accion?` | Ilustración decorativa + texto; `cargando` con `aria-busy` |
| `Insignia` | `estado` (estados de 001) | Píldora sólida con punto; texto siempre visible |
| `Pestanas` | `pestanas`, `activa`, `alCambiar` | `role="tablist"`, flechas izquierda/derecha |
| `Menu` | `disparador`, `elementos` | Patrón «menu button» de APG |
| `Migas` | `pares: [texto, ruta][]` | `<nav aria-label="Migas de pan">`, una línea, último con `aria-current="page"`, píldora azul |
| `Tarjeta` | `titulo?`, `vidrio?`, `acciones?` | `<section aria-labelledby>`; `vidrio` según RI-013 |
| `TarjetaCifra` | `titulo`, `valor`, `tono`, `enlace` | Cifra grande con enlace descriptivo |
| `Paginacion` | `pagina`, `total`, `porPagina`, `alCambiar`, `alCambiarTamano` | `<nav aria-label="Paginación">`; «Filas 26 a 50 de 15 000»; primera, anterior, siguiente y última con nombre accesible; selector de 25, 50 o 100 filas (FR-021a) |
| `Pasos` | `pasos` (`titulo`, `estado`: `completo`/`actual`/`bloqueado`, `motivo?`, `ruta`), `actual` | `<nav aria-label="Pasos del proceso">` con `<ol>`; el paso visto lleva `aria-current="step"`; estado en texto e ícono, no solo color; «Anterior» y «Siguiente» al pie; un paso bloqueado se puede ver y sus acciones muestran el motivo (FR-023a) |
| `Icono` | `nombre`, `etiqueta?` \| `decorativo` | Exige uno de los dos (FR-005) |
| `Logo` | `variante`: `normal` \| `carga` | SVG propio SIGAP; `carga` dibuja el trazo (R-10); texto alternativo con el nombre completo |
| `FondoVideo` | `escena`: `acceso` \| `personal` | `aria-hidden`; póster primero; pausa por preferencia o movimiento reducido; no se monta en alto contraste |
| `AvisoPrototipo` | — | Texto fijo «Prototipo académico: no es un servicio oficial del Estado» (FR-006) |

## Armazón (`src/app`)

- `Armazon`: enlace «Saltar al contenido», `BarraLateral`, cabecera (migas, tema, pausa del fondo,
  usuario con rol e institución, cerrar sesión), `<main id="contenido">` y `AvisoPrototipo`.
- `BarraLateral`: secciones de `secciones.ts` filtradas por rol; desplegada o contraída (nombre
  como `aria-label` y tooltip al pasar o enfocar); en menos de 768 px es un menú que se abre con un
  botón y se cierra al elegir (FR-013).
- `Entrada`: pantalla con `Logo variante="carga"` mientras vuelve OIDC y responde `/me` (R-10).

## Reglas de uso (verificadas por ESLint, R-11)

- En `src/features/**` no se usan `<button>`, `<input>`, `<select>`, `<table>` ni `<dialog>`
  sueltos, ni `style` con colores o tamaños.
- Ninguna pantalla importa `*.module.css` de `src/diseno`.
