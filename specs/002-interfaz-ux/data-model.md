# Data Model: Sistema de diseño e interfaz (002)

Esta funcionalidad no cambia la base de datos ni la API. Sus «datos» son preferencias locales,
configuración del tablero y artefactos de diseño versionados en el repositorio.

## Preferencia de visualización

Se guarda en `localStorage`, por dispositivo (RI-007). No tiene datos personales. Detalle de las
claves en [contracts/preferencias.md](contracts/preferencias.md).

| Campo | Tipo | Valores | Por defecto | Regla |
|---|---|---|---|---|
| tema | texto | `claro`, `oscuro`, `alto` | ausente: sigue al dispositivo | FR-015; si está ausente, cambia en vivo con `prefers-color-scheme` y `prefers-contrast` |
| densidad | texto | `comoda`, `compacta` | `comoda` | FR-020; aplica a todas las tablas |
| barra | texto | `desplegada`, `contraida` | `desplegada` (escritorio) | FR-010; en menos de 768 px la barra es un menú y no se guarda su estado (FR-013) |
| pausaFondo | booleano | `true`, `false` | `false` | WCAG 2.2.2; con `prefers-reduced-motion` el fondo nunca se reproduce |

**Validación**: un valor desconocido o corrupto se ignora y se usa el valor por defecto; nunca
rompe la carga. Si `localStorage` no está disponible (modo privado estricto), las preferencias
viven solo durante la sesión.

## Tablero por rol

Configuración fija en el código (`src/features/tablero/configuracion.ts`), no en la base. Detalle
en [contracts/tableros.md](contracts/tableros.md).

| Campo | Tipo | Descripción |
|---|---|---|
| rol | `administrador_funcional` \| `aprobador_digep` \| `institucion_ofertante` \| `auditor` | Rol de 001 |
| saludo | texto | «Buenos días/tardes/noches, {nombre corto}.» + resumen de lo pendiente |
| cifras | lista de TarjetaCifra | Hasta 3 cifras con título, valor, tono y enlace |
| bloques | lista de Bloque | Tarjetas de contenido (mis procesos, por aprobar, avisos, oferta por proceso) |

**TarjetaCifra**: `titulo`, `valor` (número), `tono` (`neutro` \| `error` \| `acento`), `enlace`
(ruta) y `fuente` (endpoint de 001 del que sale).

**Reglas**: un rol con varios roles ve el tablero del primero en este orden: Aprobador DIGEP,
Administrador funcional, Institución ofertante, Auditor. El Auditor no ve ninguna acción que
cambie datos (US2-4). Una cifra cuyo endpoint falla muestra «No disponible» con su motivo, sin
romper el resto del tablero.

## Sección de navegación

Configuración fija en `src/app/secciones.ts`.

| Campo | Tipo | Descripción |
|---|---|---|
| clave | texto | `inicio`, `procesos`, `oferta`, `padron`, `cargas`, `correcciones`, `avisos`, `auditoria` |
| nombre | texto | Nombre visible y accesible |
| icono | nombre de ícono Tabler | Ícono de línea |
| ruta | texto | Ruta de React Router |
| roles | lista de roles | Roles que la ven (FR-010, US2-6); coincide con los permisos de 001 |
| contador | función opcional | Número pendiente que muestra la píldora azul (cargas con errores, avisos sin leer) |

**Regla**: toda sección se alcanza en 2 clics o menos desde cualquier otra (SC-008): un clic en la
barra, o dos en celular (abrir el menú y elegir).

## Pantalla de referencia

Artefacto del repositorio, no dato de la aplicación.

| Campo | Tipo | Descripción |
|---|---|---|
| clave | texto | Por ejemplo `tablero-admin`, `oferta`, `padron-comparacion`, `acceso` |
| ruta del prototipo | texto | Ruta en `prototipo/` aprobada (versión 9) |
| ruta de la web | texto | Ruta construida que debe coincidir |
| imágenes | 6 archivos PNG | 3 temas × 2 anchos (1 280 y 360), en `frontend/tests/visual/__screenshots__/` |
| estado | `aprobada` \| `pendiente` | Etapa 1 aprobada el 2026-12-13; la etapa 2 se aprueba antes de 003–005 |

**Transición**: una diferencia visual hace fallar el CI (SC-005). Para aceptarla, el cambio se
aprueba primero en el prototipo (RI-010) y luego se actualizan las imágenes en el mismo PR.

## Token de diseño

Artefacto de `frontend/src/diseno/tokens.css`. Lista completa en
[contracts/tokens.md](contracts/tokens.md).

| Campo | Tipo | Descripción |
|---|---|---|
| nombre | `--…` | Nombre de la propiedad CSS |
| grupo | color \| tipo \| espacio \| radio \| sombra \| vidrio \| tiempo \| medida | Para la verificación |
| valor por tema | claro / oscuro / alto | Los grupos sin tema tienen un solo valor |

**Reglas**: ningún color con tono entre 35° y 70° y saturación mayor a 25 % (RI-012). Cada par
texto/fondo declarado en el contrato cumple SC-002 en su tema. Lo verifica `sin-amarillo.mjs`.
