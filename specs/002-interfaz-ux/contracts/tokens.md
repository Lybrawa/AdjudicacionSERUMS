# Contrato: tokens de diseño

Fuente única: `frontend/src/diseno/tokens.css`. Los valores vienen del prototipo aprobado
(versión 9), ya consolidados. Ningún otro CSS escribe colores, tamaños de letra, espacios, radios
ni sombras literales (R-11). Renombrar o quitar un token es un cambio que rompe y exige aprobar
el prototipo primero.

## Color por tema

Valores finales medidos en el prototipo aprobado (estilos calculados en el navegador, versión 9).

| Token | Claro | Oscuro | Alto contraste | Uso |
|---|---|---|---|---|
| `--fondo` | `#eaf1f7` | `#0a1220` | `#000000` | Fondo de página sin foto |
| `--sup` | `#ffffff` | `#111c2e` | `#000000` | Superficie sólida |
| `--sup-2` | `#f4f6f9` | `#17243a` | `#000000` | Superficie secundaria |
| `--sup-3` | `#e7ecf3` | `#1e2d47` | `#000000` | Superficie terciaria |
| `--texto` | `#0d1a2e` | `#e8eef7` | `#ffffff` | Texto principal |
| `--texto-2` | `#475467` | `#a9b6ca` | `#ffffff` | Texto secundario |
| `--acento` | `#183c94` | `#8cb0ff` | `#7fe3ff` | Enlaces y resaltados |
| `--prim` | `#0f2a66` | `#1a55da` | `#ffffff` | Botón primario |
| `--prim-hover` | `#1b3a80` | `#a8c3ff` | `#7fe3ff` | Botón primario al pasar |
| `--sobre-prim` | `#ffffff` | `#ffffff` | `#000000` | Texto sobre `--prim` |
| `--borde` | `#8794a6` | `#5b6b85` | `#ffffff` | Bordes de campos (3:1) |
| `--linea` | `#dde3ec` | `#253553` | `#ffffff` | Separadores |
| `--error` / `--error-fondo` | `#930e22` / `#fdf0f2` | `#ff9aa9` / `#2a1416` | `#ff8c8c` / `#000000` | Errores y peligro |
| `--exito` / `--exito-fondo` | `#2f6a45` / `#eef8f1` | `#6fd394` / `#0f2a20` | `#8cffc1` / `#000000` | Éxito |
| `--info-fondo` | `#e3eefa` | `#13213d` | `#000000` | Avisos informativos (no hay «advertencia» amarilla) |
| `--foco` | `#2b62d6` | `#8cb0ff` | `#7fe3ff` | Anillo de foco (doble, con `--sup`) |
| `--azul-solido` | `#0f2a66` | `#1a55da` | borde blanco | Insignia informativa (texto blanco) |
| `--verde-solido` | `#3d7a52` | `#2f6342` | borde blanco | Insignia de éxito |
| `--gris-solido` | `#5b6474` | `#4a5160` | borde blanco | Insignia neutra |
| `--rojo` / `--rojo-hover` | `#a33a48` / `#8a2f3c` | `#7a2e38` / `#93404b` | borde blanco | Insignia de error, botón «Cerrar sesión» |
| `--az` / `--az-suave` | `#2b62d6` / `#2f5fc4` | `#8cb0ff` / `#a8c3ff` | — | Migas en píldora |
| `--az-fondo` / `--az-borde` | `#e3edff` / `#b9cdf5` | `rgba(56,120,255,.22)` / `rgba(140,176,255,.45)` | — | Píldora de migas y filtro activo |
| `--contador` | `#2b62d6` | `#2b62d6` | `#000000` con borde blanco | Píldora de números del menú |
| `--avatar` | degradado `#3567d9 → #1d4fc4` | igual | `#000000` con borde blanco | Avatar del usuario |
| `--barra` | `#0c2a63` | `#07101d` | `#000000` | Fondo de la barra sin vidrio |
| `--respaldo-fondo` | `#c9d9e6` | `#0b1220` | `#000000` | Color si no carga el fondo |

## Vidrio

| Token | Claro | Oscuro | Alto |
|---|---|---|---|
| `--vidrio` (acceso) | `rgba(255,255,255,.86)` | `rgba(17,28,46,.84)` | `#000000` |
| `--vidrio` (personal) | `rgba(255,255,255,.62)` | `rgba(22,22,24,.70)` | `#000000` |
| `--vidrio-borde` | `transparent` | `rgba(255,255,255,.10)` | `#ffffff` |
| `--vidrio-desenfoque` | `blur(24px) saturate(1.4)` | igual | `none` |

Con `prefers-reduced-transparency: reduce` o sin soporte de `backdrop-filter`, `--vidrio` toma
`--sup` (FR-003a).

## Escalas sin tema

| Grupo | Tokens |
|---|---|
| Tipo (Inter) | `--f-xs` 13 px · `--f-s` 14 · `--f-m` 16 · `--f-l` 20 · `--f-xl` 26 · `--f-xxl` 36; título de página `clamp(2.25rem, 4vw, 3.25rem)` como `--f-titulo` |
| Espacio | `--e-1` 4 px · `--e-2` 8 · `--e-3` 12 · `--e-4` 16 · `--e-5` 24 · `--e-6` 32 · `--e-7` 48 |
| Radio | `--r-s` 8 px · `--r-m` 14 · `--r-l` 28 · `--r-pildora` 999 px |
| Sombra | `--sombra` (por tema; `none` en alto) |
| Tiempo | `--t-rapida` 150 ms · `--t-media` 220 ms · `--t-entrada` 300 ms; todos 0 ms con `prefers-reduced-motion` |
| Medidas | `--barra-ancho` 264 px · `--barra-contraida` 76 px · `--fila` 48 px (compacta 34 px) · `--toque` 44 px (controles principales, todas las pantallas) · `--toque-tabla` 24 px (controles secundarios en tablas, FR-019) |

## Pares de contraste verificados

`sin-amarillo.mjs` comprueba en cada tema: `--texto`/`--sup`, `--texto-2`/`--sup`,
`--texto`/`--vidrio` sobre `--respaldo-fondo`, `--sobre-prim`/`--prim`, `--acento`/`--sup`,
`--az-suave`/`--az-fondo`, `#fff`/`--contador`, `#fff`/`--azul-solido`, `--error`/`--error-fondo`,
`--exito`/`--exito-fondo`; 4,5:1 en claro y oscuro, 7:1 en alto. `--borde` y `--foco` contra
`--sup`: 3:1 en claro y oscuro, 4,5:1 en alto (SC-002).
