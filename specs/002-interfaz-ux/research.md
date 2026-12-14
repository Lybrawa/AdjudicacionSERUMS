# Research: Sistema de diseño e interfaz del sistema SERUMS (002)

Cada decisión sigue el formato Decisión · Razón · Alternativas. La referencia visual es el
prototipo aprobado (etapa 1, versión 9 del artefacto privado, 2026-12-13) en `prototipo/`.

## R-01 · Tokens de diseño en propiedades CSS

- **Decisión**: un único archivo `frontend/src/diseno/tokens.css` define colores, tipografía,
  espacios, radios, sombras, vidrio y duraciones como propiedades personalizadas de CSS, con un
  bloque por tema (`:root[data-tema="claro"|"oscuro"|"alto"]`). Los valores se toman del
  prototipo aprobado (`prototipo/estilos.css`), consolidando sus capas de ajustes en un solo
  valor por token. Ningún otro archivo escribe un color, un tamaño de letra o un espacio literal.
- **Razón**: CSS nativo no añade dependencias (principio V), funciona igual en la web y en el
  tema de Keycloak (R-09), y el cambio de tema es solo un atributo en `<html>`.
- **Alternativas**: Tailwind (otra herramienta y otra sintaxis para el equipo); CSS-in-JS
  (costo en tiempo de ejecución y no sirve para Keycloak); copiar `prototipo/estilos.css` tal cual
  (tiene 1 566 líneas con reglas que se pisan unas a otras; no se puede verificar).

## R-02 · Estilos de los componentes con CSS Modules

- **Decisión**: cada componente del sistema de diseño tiene su `*.module.css`, que solo usa
  `var(--…)` de `tokens.css`. Las pantallas no tienen CSS propio salvo maquetación con las
  utilidades de `diseno/maqueta.css` (pila, rejilla, separación).
- **Razón**: Vite trae CSS Modules sin dependencias; los nombres quedan aislados, y una pantalla
  no puede cambiar cómo se ve un botón (RI-001, US1-4).
- **Alternativas**: un CSS global único (los nombres chocan y las funcionalidades futuras lo
  romperían); componentes de una biblioteca (MUI, Chakra): su apariencia no es la aprobada y pesa.

## R-03 · Tipografía Inter alojada en el propio sitio

- **Decisión**: `@fontsource-variable/inter` (licencia OFL), importado una vez en `main.tsx`, con
  `font-variant-numeric: tabular-nums` en tablas y cifras.
- **Razón**: el prototipo la carga de Google Fonts; en el sistema se evita pedirla a un tercero
  (privacidad, principio VII) y funciona sin conexión externa. Costo USD 0.
- **Alternativas**: Google Fonts (petición a un tercero con la IP del usuario); fuente del sistema
  (no cumple FR-002).

## R-04 · Íconos Tabler

- **Decisión**: `@tabler/icons-react` (MIT), el mismo juego de líneas del prototipo, envuelto en
  un componente `Icono` que exige `etiqueta` o `decorativo` (FR-005, FR-027).
- **Razón**: mantiene el aspecto aprobado; se importan solo los íconos usados.
- **Alternativas**: copiar los SVG a mano (más mantenimiento); Lucide (otro trazo, cambia el
  aspecto aprobado).

## R-05 · Temas y preferencias por dispositivo

- **Decisión**: un guion mínimo (`public/tema-previo.js`, cargado en `<head>` sin `defer`, no en línea), antes de pintar, lee `localStorage`
  (`serums.tema`) o, si no hay elección, `prefers-color-scheme` y `prefers-contrast: more`, y pone
  `data-tema` en `<html>`. Un hook `usePreferencias` mantiene tema, densidad y barra, y escucha
  `matchMedia` para cambiar sin recargar mientras no haya elección (caso borde del spec).
- **Razón**: evita el destello del tema equivocado; no guarda nada en el servidor (RI-007).
- **Alternativas**: guardar la preferencia en la cuenta (exige API y base nuevas, fuera del
  alcance).

## R-06 · Vidrio y fondos en video según el prototipo aprobado

- **Decisión**: la superficie de vidrio (`--vidrio`, `backdrop-filter`) se usa en el inicio de
  sesión, los tableros y todas las pantallas del personal, sobre el fondo de video del valle
  andino (día y noche), como en el prototipo aprobado. El vidrio del personal es más opaco
  (0,62 claro; 0,70 oscuro) para que las tablas cumplan SC-002. Pasa a superficie sólida con
  `data-tema="alto"`, con `prefers-reduced-transparency: reduce` y sin soporte de
  `backdrop-filter` (`@supports`). El video se carga después del contenido principal
  (`preload="none"` y póster WebP), se pausa con `prefers-reduced-motion`, y la cabecera ofrece
  un botón «Pausar fondo» (WCAG 2.2.2). La sala de adjudicación (005) no lleva video ni vidrio
  (FR-028).
- **Razón**: RI-013 permite ampliar dónde se usa el vidrio si se aprueba primero en el
  prototipo; el responsable aprobó la versión 9 con vidrio en todas las pantallas del personal.
  La enmienda se registra en el spec (RI-013 y FR-003a, 2026-12-13).
- **Alternativas**: superficies sólidas en tablas y formularios, como decía RI-013 original
  (contradice el prototipo aprobado); fondo estático sin video (rechazado por el responsable).

## R-07 · Tablas grandes: paginación (antes desplazamiento virtual)

- **Cambio (2026-12-14)**: al revisar el MVP, el responsable pidió paginar (FR-021a, RI-015).
  `Tabla` pasa a paginar en el cliente toda lista de más de 25 filas (25, 50 o 100 por página);
  buscar, filtrar y ordenar trabajan sobre todas las filas ya cargadas, y solo se dibuja la página
  visible, así que 40 000 filas siguen respondiendo en menos de 200 ms (FR-022). Se quita
  `@tanstack/react-virtual` cuando ninguna tabla lo use. La decisión original queda abajo como
  registro.
- **Decisión original**: el componente `Tabla` usa `@tanstack/react-virtual` (MIT) para listas de más de
  200 filas, con cabecera fija, `table-layout: fixed`, columnas numéricas a la derecha y densidad
  cómoda o compacta (`data-densidad`). Las filas que pasan bajo la cabecera transparente se
  recortan como en el prototipo. Para menos filas se mantiene la paginación local de 001.
- **Razón**: 15 000 a 40 000 filas sin trabarse (FR-022); la biblioteca es de la misma familia
  que TanStack Query, ya usada, y está probada.
- **Alternativas**: virtualización propia como en el prototipo (más código que probar y cubrir al
  90 %); paginar siempre (no permite desplazarse sin perder el lugar, FR-021).

## R-08 · Listas desplegables propias accesibles

- **Decisión**: el componente `Lista` sigue el patrón «select-only combobox» de WAI-ARIA APG
  (`role="combobox"` + `role="listbox"`, flechas, Inicio/Fin, escribir para buscar, Esc), con la
  apariencia de Calendarios aprobada, el resaltado celeste cuando el filtro está activo y un
  `<select>` nativo oculto solo para formularios. Se prueba con Testing Library y axe.
- **Razón**: el prototipo aprobado reemplaza todos los `<select>` (petición del responsable); el
  patrón APG mantiene teclado y lector de pantalla (FR-016).
- **Alternativas**: `<select>` nativo con estilos (no permite el menú aprobado);
  `appearance: base-select` (aún no está en todos los navegadores).

## R-09 · Inicio de sesión: tema propio de Keycloak

- **Decisión**: un tema de inicio de sesión `sigap` en `deploy/keycloak/temas/sigap/login/`
  (padre `base`), con plantillas FreeMarker propias (`template.ftl`, `login.ftl`), mensajes en
  español con trato de «usted» (`messages_es.properties`), el video del acceso y los mismos
  tokens. Un guion de construcción (`frontend/scripts/copiar-tokens.mjs`) copia `tokens.css` y los
  medios al tema, para que haya una sola fuente. El reino selecciona `loginTheme: "sigap"`. El
  error de credenciales usa un único mensaje que no revela si el usuario existe (US7-2).
- **Razón**: la pantalla de credenciales la sirve Keycloak; un tema propio es la vía soportada y
  gratuita. Las plantillas mínimas reducen la superficie de ataque.
- **Alternativas**: Keycloakify (construye el tema con React; añade una cadena de compilación
  Java/Maven); formulario propio que envía la contraseña a la API (rompe OIDC y la separación de
  funciones, principio VII).

## R-10 · Entrada y salida de sesión sin esperas artificiales

- **Decisión**: la animación del logo (trazo que se dibuja) es el indicador de carga mientras
  vuelve la redirección de OIDC y responde `GET /me`; no hay demoras fijas. Al terminar, el
  armazón entra con un deslizamiento de 300 ms o menos. Con `prefers-reduced-motion` se muestra
  el logo estático y no hay deslizamiento. La salida hace lo inverso antes de `POST /auth/logout`.
- **Razón**: en el prototipo la secuencia dura 3,7 s con tiempos fijos; RI-008 y FR-028 piden
  300 ms y no bloquear. Un indicador de carga no es decoración (WCAG 2.2.2 permite el progreso),
  así que se conserva el aspecto aprobado sin retrasar al usuario.
- **Alternativas**: copiar los 3,7 s (incumple RI-008); quitar la animación (pierde el diseño
  aprobado).

## R-11 · Verificación automática del sistema de diseño (FR-007, SC-004)

- **Decisión**: tres comprobaciones que fallan la integración continua:
  1. **Stylelint** con `stylelint-declaration-strict-value`: en todo CSS fuera de `tokens.css`,
     `color`, `background*`, `border-color`, `font-size`, `margin*`, `padding*`, `gap`,
     `border-radius` y `box-shadow` solo aceptan `var(--…)` o valores neutros (`0`, `inherit`,
     `transparent`, `currentColor`).
  2. **ESLint** (`no-restricted-syntax`): en `src/features/**` prohíbe `style={{…}}` con colores
     o tamaños y las etiquetas `<button>`, `<input>`, `<select>`, `<table>` y `<dialog>` sueltas;
     se usan los componentes de `src/diseno`.
  3. **`frontend/scripts/sin-amarillo.mjs`**: lee todos los colores de `tokens.css` y del tema de
     Keycloak, los pasa a HSL y falla si alguno tiene tono entre 35° y 70° con saturación mayor a
     25 % (amarillo y ámbar, RI-012). También calcula el contraste de los pares texto/fondo
     declarados y falla si no llegan a SC-002 (4,5:1; 3:1; 7:1 en alto).
- **Razón**: las reglas de RI-001, RI-009 y RI-012 quedan verificables por máquina, no por
  revisión manual.
- **Alternativas**: solo revisión de código (no cumple FR-007); una regla propia de ESLint para
  CSS (más código que mantener).

## R-12 · Regresión visual (FR-008, SC-005)

- **Decisión**: Playwright `toHaveScreenshot` sobre 12 pantallas de referencia × 3 temas ×
  2 anchos (1 280 y 360), con la API simulada de las pruebas e2e, animaciones desactivadas,
  video reemplazado por su póster y fecha fija. Las imágenes de referencia se generan y comparan
  solo en Linux dentro de la imagen oficial `mcr.microsoft.com/playwright` (mismo renderizado),
  en el CI; se actualizan con `npm run visual:actualizar` y su cambio se revisa en el PR.
- **Razón**: detecta cualquier cambio de apariencia no aprobado; sin servicios de pago.
- **Alternativas**: Chromatic o Percy (de pago o con límites); comparar en Windows (las fuentes
  cambian de un sistema a otro y dan falsos positivos).

## R-13 · Tableros por rol con los servicios existentes

- **Decisión**: los tableros se arman en la web con los endpoints de 001 (`/me`, `/procesos`,
  `/procesos/{id}/preparacion`, `/procesos/{id}/cargas`, `/avisos`, `/procesos/{id}/oferta/
  instituciones`). No se añade endpoint nuevo.
- **Razón**: hay 1–2 procesos por año, así que pocas peticiones; no se toca el servidor y se
  mantienen los permisos de 001 (US5).
- **Alternativas**: un endpoint `GET /tablero` (más código en el servidor sin necesidad, principio
  V).

## R-14 · Accesibilidad verificada en tres temas

- **Decisión**: las pruebas e2e de 001 con `@axe-core/playwright` se repiten en los tres temas
  (proyecto de Playwright por tema) y en 360 px; se esperan a que terminen las animaciones antes
  de analizar (lección del prototipo). Se añade una prueba de foco visible, del enlace «Saltar al
  contenido» y de los anuncios `aria-live`. La revisión manual con NVDA queda en el quickstart.
- **Razón**: FR-014 y SC-001 piden 0 fallas A/AA en los tres temas.
- **Alternativas**: solo tema claro (no cumple SC-001).

## R-15 · Foco y colores de estado sin amarillo

- **Decisión**: el foco pasa del amarillo actual (`#ffbf47`) a un anillo doble azul/blanco
  (`--foco`), y el aviso de 001 (`#7a4b00`, ámbar) pasa a azul informativo con ícono. Los estados
  usan el azul, el verde y el rojo sólidos del prototipo.
- **Razón**: RI-012; el CSS actual de 001 incumple la regla.
- **Alternativas**: ninguna; la regla es del responsable.

## R-16 · Imágenes, videos y rendimiento

- **Decisión**: los medios optimizados del prototipo (WebP 960/1 920 px, MP4 sin audio en bucle
  de 8,5 s, ~0,5–1,3 MB) van a `frontend/public/medios/`; `srcset` para las fotos, póster
  inmediato y video tras el evento `load`. Créditos en `frontend/public/medios/CREDITOS.md`.
- **Razón**: SC-010 (contenido principal en menos de 2 s): el póster pesa menos de 100 KB y el
  video no bloquea. Costo USD 0.
- **Alternativas**: servir los videos desde un servicio externo (dependencia y costo).

## R-17 · Enmienda de la constitución (FR-009)

- **Decisión**: se añade a «Flujo de desarrollo y puertas de calidad» la regla: «Toda
  funcionalidad MUST construir su interfaz con el sistema de diseño de la 002 y pasar sus
  verificaciones (estilo, regresión visual y accesibilidad en los tres temas)». Versión 1.2.0
  (MINOR).
- **Razón**: lo exige FR-009; el responsable la aprobó al aprobar el spec.
- **Alternativas**: dejarla solo en el spec (las funcionalidades futuras no la heredarían).
