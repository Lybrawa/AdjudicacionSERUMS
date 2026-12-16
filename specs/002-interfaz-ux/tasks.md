---

description: "Lista de tareas de la 002: sistema de diseño e interfaz"
---

# Tasks: Sistema de diseño e interfaz del sistema SERUMS

**Input**: documentos de diseño en `specs/002-interfaz-ux/`
(plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md)

**Prerequisites**: prototipo etapa 1 aprobado (versión 9, 2026-12-13); checklist `ux.md` 40/40.

**Tests**: obligatorios. La constitución (principio VI) pide pruebas primero y 90 % de cobertura
en total y en cada carpeta. En cada historia, las pruebas se escriben antes y deben fallar antes
de implementar.

**Organización**: por historia de usuario (US1 a US9 del spec), para implementar y probar cada una
por separado.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: se puede hacer en paralelo (otro archivo, sin depender de tareas pendientes).
- **[Story]**: historia del spec a la que pertenece (US1…US9).
- Rutas relativas a la raíz del repositorio.

## Convenciones de rutas

- Web: `frontend/src/`, `frontend/tests/`, `frontend/scripts/`, `frontend/public/`
- Tema de inicio de sesión: `deploy/keycloak/temas/sigap/login/`
- Valores de referencia: `prototipo/estilos.css` y `prototipo/app.js` (versión 9 aprobada)

---

## Phase 1: Setup (infraestructura compartida)

**Purpose**: dependencias, configuración y scripts que usan todas las historias.

- [X] T001 Agregar dependencias `@tanstack/react-virtual`, `@fontsource-variable/inter` y `@tabler/icons-react`, y de desarrollo `stylelint`, `stylelint-config-standard`, `stylelint-declaration-strict-value` y `vitest-axe`, con versiones fijadas en `frontend/package.json` y `frontend/package-lock.json`; comprobar `npm audit` sin altas ni críticas (RNF-21)
- [X] T002 [P] Agregar en `frontend/package.json` los scripts `verificar:diseno` (stylelint + eslint + `node scripts/sin-amarillo.mjs`), `visual`, `visual:actualizar` y `tokens:copiar` (`node scripts/copiar-tokens.mjs`) según quickstart.md
- [X] T003 [P] Crear `frontend/.stylelintrc.json`: en todo CSS salvo `src/diseno/tokens.css`, `color`, `background*`, `border-color`, `font-size`, `margin*`, `padding*`, `gap`, `border-radius` y `box-shadow` solo aceptan `var(--…)`, `0`, `inherit`, `transparent` o `currentColor` (R-11)
- [X] T004 [P] Ampliar los umbrales de cobertura de Vitest en `frontend/vite.config.ts` a 90 % por carpeta para `src/diseno/**`, `src/app/**` y `src/features/tablero/**`, y registrar `vitest-axe` en `frontend/tests/unit/setup.ts`
- [X] T005 [P] Configurar en `frontend/playwright.config.ts` un proyecto por tema (`claro`, `oscuro`, `alto`) × ancho (1 280 y 360) que fija `serums.tema` en `localStorage` antes de cada prueba, y un proyecto `visual` aparte para `frontend/tests/visual/` (R-12, R-14)
- [X] T006 [P] Copiar los medios optimizados del prototipo (`prototipo/imagenes/optimizadas/`, videos del valle día y noche, pósteres WebP < 100 KB) a `frontend/public/medios/` con `frontend/public/medios/CREDITOS.md` copiado de `prototipo/imagenes/CREDITOS.md` (R-16)
- [X] T007 [P] Importar `@fontsource-variable/inter` una sola vez en `frontend/src/main.tsx` y quitar cualquier fuente externa (R-03)

---

## Phase 2: Foundational (bloquea todas las historias)

**Purpose**: tokens, base, preferencias y verificaciones de las que dependen todas las pantallas.

**⚠️ CRITICAL**: ninguna historia empieza antes de terminar esta fase.

### Pruebas de la base (escribir primero; deben fallar)

- [X] T008 [P] Prueba de `usePreferencias` en `frontend/tests/unit/diseno/preferencias.test.ts`: claves `serums.tema` (`claro`|`oscuro`|`alto`), `serums.densidad` (`comoda`|`compacta`, por defecto `comoda`), `serums.barra` (`desplegada`|`contraida`, por defecto `desplegada`) y `serums.fondo-pausa` (`1`|ausente); «un valor que no está en la tabla se ignora»; si `localStorage` lanza un error se trabaja en memoria sin mostrar error; sin tema elegido sigue `prefers-contrast: more` → `alto`, si no `prefers-color-scheme`, y cambia en vivo con `matchMedia`; pone `data-tema`, `data-densidad` y `data-tema-elegido` en `<html>` (contracts/preferencias.md)
- [X] T009 [P] Prueba de `public/tema-previo.js` en `frontend/tests/unit/diseno/tema-previo.test.ts`: con y sin `serums.tema`, con valor corrupto y con `localStorage` bloqueado, siempre deja `data-tema` válido
- [X] T010 [P] Prueba de `sin-amarillo.mjs` en `frontend/tests/unit/scripts/sin-amarillo.test.ts`: falla con un color de tono 35°–70° y saturación > 25 %, falla con un par texto/fondo bajo 4,5:1 (7:1 en alto), y pasa con `tokens.css` real
- [X] T011 [P] Pruebas de `Icono` y `AvisoPrototipo` con axe en `frontend/tests/unit/diseno/icono.test.tsx`: `Icono` exige `etiqueta` o `decorativo` (FR-005, FR-027); `AvisoPrototipo` muestra «Prototipo académico: no es un servicio oficial del Estado» (FR-006)

### Implementación de la base

- [X] T012 Crear `frontend/src/diseno/tokens.css` con los valores de contracts/tokens.md, un bloque por tema (`:root[data-tema="claro"|"oscuro"|"alto"]`): colores (`#0D1A2E`, `#2B62D6`, `#0F2A66` y estados azul/verde/rojo), escala de texto Inter, 7 espacios de 4 a 48 px, radios, sombras, vidrio (0,62 claro; 0,70 oscuro; sólido en alto), duraciones ≤ 300 ms, `--toque: 44px`, `--toque-tabla: 24px`, `--foco` azul/blanco y `--respaldo-fondo` (R-01, R-15)
- [X] T013 Crear `frontend/src/diseno/base.css`: reinicio, tipografía Inter, foco de 2 px + 2 px de separación con contraste 3:1 que nunca queda tapado (FR-016, WCAG 2.4.11), `@media (prefers-reduced-motion: reduce)` sin animaciones, `prefers-reduced-transparency` y `@supports not (backdrop-filter)` que pasan el vidrio a sólido, espaciado de texto ampliable sin perder contenido (FR-014, 1.4.12)
- [X] T014 [P] Crear `frontend/src/diseno/maqueta.css` con utilidades de pila, rejilla y separación que solo usan tokens (R-02)
- [X] T015 [P] Crear `frontend/public/tema-previo.js` y cargarlo en `<head>` de `frontend/index.html` sin `defer` ni código en línea (R-05)
- [X] T016 Implementar `usePreferencias` en `frontend/src/diseno/preferencias.ts` según T008
- [X] T017 [P] Implementar `frontend/src/diseno/Icono.tsx` sobre `@tabler/icons-react` (solo íconos usados) y `frontend/src/diseno/AvisoPrototipo.tsx`
- [X] T018 [P] Crear `frontend/scripts/sin-amarillo.mjs`: lee los colores de `frontend/src/diseno/tokens.css` y de `deploy/keycloak/temas/sigap/login/resources/css/`, falla con tono 35°–70° y saturación > 25 % y con pares texto/fondo bajo SC-002 (4,5:1 texto; 3:1 texto grande, bordes e íconos; 4,5:1 bordes, íconos y foco en alto) (R-11, RI-012); los pares sobre vidrio se miden sobre el video en T098
- [X] T019 Crear `frontend/src/diseno/index.ts` que exporta los componentes y `usePreferencias`; importar `tokens.css` y `base.css` en `frontend/src/main.tsx` y retirar `frontend/src/app/estilos.css` (con el foco amarillo `#ffbf47` y el ámbar `#7a4b00`, R-15)

**Checkpoint**: la base está lista; `npm run verificar:diseno` corre y las pruebas T008–T011 pasan.

---

## Phase 3: User Story 1 - Una identidad visual común para todo el sistema (Priority: P1) 🎯 MVP

**Goal**: todos los componentes de contracts/componentes.md existen, se ven igual en cualquier
pantalla y la verificación automática rechaza lo ajeno al sistema de diseño.

**Independent Test**: `npm run verificar:diseno` pasa; con un color literal o un `<button>` suelto
en `src/features` falla; la página `/diseno` muestra cada componente en los tres temas con el aviso
de prototipo.

### Tests for User Story 1 (escribir primero)

Cada prueba de componente comprueba sus estados de FR-004: reposo, puntero encima, foco, activo,
deshabilitado y cargando (cuando aplica).

- [X] T020 [P] [US1] Pruebas con axe de `Boton` y `BotonEnlace` en `frontend/tests/unit/diseno/boton.test.tsx`: variantes `primario`|`secundario`|`peligro`|`fantasma`, `cargando` → `aria-busy` y deshabilitado, clase de mínimo 44 × 44 px (FR-019)
- [X] T021 [P] [US1] Pruebas con axe de `Campo` y `Casilla` en `frontend/tests/unit/diseno/campo.test.tsx`: `<label>` asociado, `aria-describedby` a ayuda y error, `aria-invalid`, estados normal/foco/error/deshabilitado (FR-004)
- [X] T022 [P] [US1] Pruebas de `Lista` en `frontend/tests/unit/diseno/lista.test.tsx`: patrón APG «select-only combobox» (flechas, Inicio/Fin, escribir para buscar, Esc, Enter), `activo` pinta el resaltado celeste, `<select>` oculto para formularios, axe sin fallas (R-08)
- [X] T023 [P] [US1] Pruebas de `SubirArchivo` en `frontend/tests/unit/diseno/subir-archivo.test.tsx`: botón «Elegir archivo» además de arrastrar (WCAG 2.5.7), anuncia el archivo elegido, mismas validaciones de tamaño y tipo que `frontend/src/components/SubirArchivo.tsx`
- [X] T024 [P] [US1] Pruebas de `Dialogo` en `frontend/tests/unit/diseno/dialogo.test.tsx`: `<dialog>` modal, foco atrapado y devuelto, Esc cierra
- [X] T025 [P] [US1] Pruebas de `Aviso`, `Estado` e `Insignia` en `frontend/tests/unit/diseno/avisos.test.tsx`: ícono + texto (nunca solo color, RI-012), `vivo` → `role="status"` o `role="alert"` según tono, `Estado` `cargando` con `aria-busy`, `Insignia` con texto visible y recorte con «…» y texto completo disponible
- [X] T026 [P] [US1] Pruebas de `Pestanas`, `Menu`, `Migas`, `Paginacion` en `frontend/tests/unit/diseno/navegacion.test.tsx`: `role="tablist"` con flechas, patrón APG «menu button», `<nav aria-label="Migas de pan">` en una línea con `aria-current="page"` en el último y texto largo recortado con «…» con el completo disponible al pasar el puntero o al enfocar, `<nav aria-label="Paginación">`
- [X] T027 [P] [US1] Pruebas de `Tarjeta`, `TarjetaCifra` y `Logo` en `frontend/tests/unit/diseno/tarjetas.test.tsx`: `<section aria-labelledby>`, `vidrio` opcional, cifra con enlace descriptivo, logo SIGAP con texto alternativo del nombre completo
- [X] T028 [P] [US1] Prueba de las reglas de ESLint en `frontend/tests/unit/scripts/eslint-diseno.test.ts`: un archivo de ejemplo en `src/features` con `<button>`, `<input>`, `<select>`, `<table>`, `<dialog>`, `style` con color o import de `src/diseno/*.module.css` produce error

### Implementation for User Story 1

- [X] T029 [P] [US1] Implementar `frontend/src/diseno/Boton.tsx` (+ `BotonEnlace`) y `Boton.module.css`
- [X] T030 [P] [US1] Implementar `frontend/src/diseno/Campo.tsx`, `Casilla.tsx` y sus `*.module.css`
- [X] T031 [P] [US1] Implementar `frontend/src/diseno/Lista.tsx` y `Lista.module.css` con la apariencia de Calendarios del prototipo
- [X] T032 [P] [US1] Implementar `frontend/src/diseno/SubirArchivo.tsx` y `SubirArchivo.module.css` reusando la validación de `frontend/src/components/SubirArchivo.tsx`
- [X] T033 [P] [US1] Implementar `frontend/src/diseno/Dialogo.tsx` y `Dialogo.module.css`
- [X] T034 [P] [US1] Implementar `frontend/src/diseno/Aviso.tsx`, `Estado.tsx`, `Insignia.tsx` y sus `*.module.css` (insignias: píldora sólida con punto por estado de 001)
- [X] T035 [P] [US1] Implementar `frontend/src/diseno/Pestanas.tsx`, `Menu.tsx`, `Migas.tsx`, `Paginacion.tsx` y sus `*.module.css` (migas en píldora azul: `--az-fondo`, `--az-borde`, `--az-suave`, `--az`, FR-011)
- [X] T036 [P] [US1] Implementar `frontend/src/diseno/Tarjeta.tsx`, `TarjetaCifra.tsx`, `Logo.tsx` (variantes `normal` y `carga`, SVG propio de `prototipo/`; blanco en tema oscuro y azul marino en claro, RI-014) y sus `*.module.css`
- [X] T037 [US1] Agregar a `frontend/eslint.config.js` la regla `no-restricted-syntax` para `src/features/**` (sin etiquetas nativas sueltas, sin `style` con colores o tamaños, sin importar `*.module.css` de `src/diseno`) (R-11)
- [X] T038 [US1] Crear la página «Sistema de diseño» `frontend/src/app/PaginaDiseno.tsx`, montada en `/diseno` solo con `import.meta.env.DEV`, con cada componente y sus estados (contracts/componentes.md)
- [X] T039 [US1] Ejecutar `npm run verificar:diseno` y dejar en 0 los hallazgos en `frontend/src/diseno/` (SC-004)

**Checkpoint**: el sistema de diseño completo existe, probado y verificado.

---

## Phase 4: User Story 6 - Tablas grandes legibles con densidad elegible (Priority: P2)

> Se adelanta a US2–US5: los anuncios de orden y filtro (US3), el modo de celular (US4) y las
> pantallas de 001 (US5) usan esta `Tabla`.

**Goal**: tablas de hasta 40 000 filas con cabecera fija, números alineados y densidad recordada.

**Independent Test**: abrir la oferta de 15 000 plazas, pasar a compacta, filtrar, ordenar y
recargar: sigue compacta y no se traba.

### Tests for User Story 6

- [X] T040 [P] [US6] Pruebas de `Tabla` en `frontend/tests/unit/diseno/tabla.test.tsx`: `<caption>`, `scope="col"`, `aria-sort`, virtual desde 200 filas, columnas `numerica` a la derecha con `tabular-nums`, densidad tomada de `data-densidad`, estado vacío que explica que no hay coincidencias y cómo quitar el filtro (US6-4); buscar, filtrar u ordenar mantiene la fila enfocada a la vista (FR-021); axe sin fallas
- [X] T041 [P] [US6] Prueba e2e de rendimiento en `frontend/tests/e2e/tabla-grande.spec.ts`: 40 000 filas simuladas, desplazamiento a ≥ 50 cuadros por segundo medido con `requestAnimationFrame`, cabecera visible, densidad compacta persiste tras recargar (FR-022)

### Implementation for User Story 6

- [X] T042 [US6] Implementar `frontend/src/diseno/Tabla.tsx` y `Tabla.module.css` con `@tanstack/react-virtual`, `table-layout: fixed`, cabecera fija con recorte de filas como el prototipo y paginación local de 001 bajo 200 filas (R-07)
- [X] T043 [US6] Agregar el control de densidad (cómoda/compacta) que guarda `serums.densidad` vía `usePreferencias`, en `frontend/src/diseno/Tabla.tsx`

**Checkpoint**: la tabla está lista para las pantallas de 001.

---

## Phase 5: User Story 2 - Navegación del personal con barra lateral y tablero por rol (Priority: P1)

**Goal**: armazón con barra lateral por rol, cabecera con migas, avatar y contadores, y tablero
propio de cada rol de 001 como inicio.

**Independent Test**: entrar con cada rol de 001: el tablero muestra lo propio del rol, la barra
solo tiene secciones permitidas, contraerla y recargar la deja contraída, y toda sección está a
2 clics o menos.

### Tests for User Story 2 (escribir primero)

- [X] T044 [P] [US2] Prueba de `secciones.ts` en `frontend/tests/unit/app/secciones.test.ts`: claves `inicio`, `procesos`, `oferta`, `padron`, `cargas`, `correcciones`, `avisos`, `auditoria`; cada rol ve solo las de sus permisos de 001 (US2-6)
- [X] T045 [P] [US2] Prueba de `BarraLateral` y `Armazon` en `frontend/tests/unit/app/armazon.test.tsx`: enlace «Saltar al contenido», contraer guarda `serums.barra=contraida`, en contraída cada ícono conserva su nombre como `aria-label` y tooltip al pasar o enfocar, contador en píldora azul, cabecera con nombre, rol, institución, tema, «Pausar fondo» y cerrar sesión, `<main id="contenido">`, aviso de prototipo; axe sin fallas
- [X] T046 [P] [US2] Pruebas del tablero en `frontend/tests/unit/tablero/tablero.test.tsx`: un caso por rol según contracts/tableros.md; con varios roles usa el orden «Aprobador DIGEP, Administrador funcional, Institución ofertante, Auditor»; el Auditor no ve botones que cambien datos, salvo marcar avisos como leídos (US2-4); si falla una fuente solo ese bloque dice «No disponible» con reintentar; saludo «Buenos días» hasta 12:00, «Buenas tardes» hasta 19:00, «Buenas noches» después
- [X] T047 [P] [US2] Prueba e2e en `frontend/tests/e2e/tablero.spec.ts`: inicio en `/tablero` para cada rol, barra contraída tras recargar, cualquier sección alcanzable en ≤ 2 clics (SC-008)

### Implementation for User Story 2

- [X] T048 [P] [US2] Crear `frontend/src/app/secciones.ts` con clave, nombre, ícono Tabler, ruta, roles y contador opcional (data-model.md, Sección de navegación)
- [X] T049 [US2] Implementar `frontend/src/app/BarraLateral.tsx` y `BarraLateral.module.css`: desplegada/contraída desde 768 px, íconos blancos o transparentes sobre la barra (FR-010)
- [X] T050 [US2] Implementar `frontend/src/app/Armazon.tsx` y `Armazon.module.css` reemplazando `frontend/src/app/Layout.tsx`: migas en píldora, avatar azul degradado `#3567d9`→`#1d4fc4`, contadores `#2b62d6` (FR-011)
- [X] T051 [US2] Implementar `frontend/src/app/Entrada.tsx`: `Logo variante="carga"` mientras vuelve OIDC y responde `GET /me`, sin demoras fijas; entrada del armazón ≤ 300 ms; salida inversa antes de `POST /auth/logout` (R-10); si Keycloak no responde, muestra «El servicio de inicio de sesión no está disponible. Intente de nuevo en unos minutos.» (US7-5)
- [X] T052 [P] [US2] Crear `frontend/src/features/tablero/configuracion.ts` con rol, saludo, cifras (`titulo`, `valor`, `tono`: `neutro`|`error`|`acento`, `enlace`, `fuente`; hasta 3) y bloques por rol (data-model.md)
- [X] T053 [P] [US2] Crear `frontend/src/features/tablero/consultas.ts` con TanStack Query en paralelo sobre `/me`, `/procesos`, `/procesos/{id}/preparacion`, `/procesos/{id}/cargas`, `/avisos`, `/procesos/{id}/reaperturas` y `/procesos/{id}/oferta/instituciones`, sin endpoint nuevo (R-13)
- [X] T054 [P] [US2] Implementar `frontend/src/features/tablero/TableroAdministrador.tsx`: saludo, 3 cifras, proceso destacado con «N de 6» y «Continuar», mis procesos
- [X] T055 [P] [US2] Implementar `frontend/src/features/tablero/TableroAprobador.tsx`: «Por aprobar» primero (ofertas, padrones, reaperturas) y avisos de integridad
- [X] T056 [P] [US2] Implementar `frontend/src/features/tablero/TableroInstitucion.tsx`: «Su oferta en cada proceso»
- [X] T057 [P] [US2] Implementar `frontend/src/features/tablero/TableroAuditor.tsx`: avisos y acceso a `/auditoria`, sin acciones de cambio salvo marcar avisos como leídos (`POST /avisos/{avisoId}/leer`, permitido en 001)
- [X] T058 [US2] Implementar `frontend/src/features/tablero/Tablero.tsx` (elige el tablero por el orden de roles) y en `frontend/src/app/rutas.tsx` poner `/tablero` como inicio del personal, dentro de `Armazon`

**Checkpoint**: US1 + US2 dan el armazón y los tableros funcionando con los datos de 001.

---

## Phase 6: User Story 3 - Temas claro, oscuro y alto contraste accesibles (Priority: P1)

**Goal**: tres temas elegibles y recordados, WCAG 2.2 AA en todos, uso completo con teclado y
lector de pantalla.

**Independent Test**: las pruebas e2e con axe pasan en los tres temas; con el dispositivo en
oscuro la primera visita entra en oscuro; la elección persiste tras recargar.

### Tests for User Story 3 (escribir primero)

- [X] T059 [P] [US3] Prueba del selector de tema en `frontend/tests/unit/app/selector-tema.test.tsx`: cambia `data-tema` y guarda `serums.tema`; sin elección sigue `matchMedia` en vivo; cambiar de tema con un `Dialogo` abierto lo deja abierto y con una carga de archivo en curso la deja seguir
- [X] T060 [P] [US3] Prueba e2e de accesibilidad en `frontend/tests/e2e/accesibilidad.spec.ts` para los proyectos `claro`, `oscuro` y `alto`: axe 0 fallas A/AA en armazón y tableros tras terminar animaciones; foco visible y no tapado; «Saltar al contenido» lleva a `#contenido`; los errores y avisos se anuncian por `aria-live`; ordenar o filtrar una tabla se anuncia (FR-016)
- [X] T061 [P] [US3] Prueba e2e de preferencia del dispositivo en `frontend/tests/e2e/temas.spec.ts`: `colorScheme: 'dark'` → oscuro en la primera visita; `forcedColors`/`prefers-contrast: more` → alto; elección de alto persiste tras cerrar y abrir

### Implementation for User Story 3

- [X] T062 [US3] Implementar el selector de tema en la cabecera, `frontend/src/app/SelectorTema.tsx`, con `Menu` y opciones claro, oscuro y alto contraste
- [X] T063 [US3] Revisar `frontend/src/diseno/tokens.css` en tema `alto`: superficies sólidas, 7:1 en texto y 4,5:1 en bordes, íconos y foco (SC-002); correr `sin-amarillo.mjs`
- [X] T064 [US3] Agregar región `aria-live` común en `frontend/src/app/Armazon.tsx` y usarla desde `Aviso vivo` y los cambios de orden y filtro de `Tabla`

**Checkpoint**: las tres historias P1 están completas: sistema de diseño, armazón y accesibilidad.

---

## Phase 6b: Paridad visual con el prototipo aprobado (v9)

**Por qué**: al revisar el MVP, el armazón y los tableros no se parecían al prototipo v9 (`prototipo/`). Se igualan antes de las fases 7 y 8, que construyen sobre ellos. El video de fondo, el botón «Pausar fondo» y las ilustraciones siguen en la fase 11 (T093, T094); aquí va solo la foto fija, que es el póster del video.

- [X] T108 [US2] Fondo de foto fija del personal en `frontend/src/app/Armazon.tsx`: `personal-dia.webp` en claro, `personal-noche.webp` en oscuro, sin foto en alto; color de respaldo si la foto no carga (FR-003a)
- [X] T109 [US2] Armazón como en el prototipo: barra de vidrio flotante con bordes de 24 px, «Cerrar sesión» rojo al pie de la barra, cabecera transparente con migas «Inicio / Tablero», botón de tema redondo, avatar e identidad; contenido con relleno del prototipo
- [X] T110 [P] [US2] Componentes `FranjaCifras`, `TablaLigera` y `EnlaceCirculo` en `frontend/src/diseno/` con sus pruebas (axe sin fallas en los 3 temas)
- [X] T111 [US2] Tableros por rol con la composición del prototipo: saludo grande con acción, franja de cifras con enlaces, tarjeta del proceso con foto, «Paso N de 6» y barra de avance, y tabla ligera con botón circular por fila
- [X] T112 [US2] Comparar captura contra captura con `prototipo/` a 1 280 px en claro, oscuro y alto; actualizar pruebas unitarias y e2e
- [X] T113 [US2] Tablas como en el prototipo v9: `Tabla` y `TablaLigera` en vidrio, cabecera en versalitas de 11 px con línea fina, sin filas alternas; la tabla virtual sin desenfoque para seguir a ≥ 50 cuadros/s (FR-022); las tablas de la 001 (clase `.tabla`) toman el mismo aspecto hasta que la fase 8 las rehaga

---

## Phase 7: User Story 4 - Pantallas adaptadas a cada dispositivo (Priority: P2)

**Goal**: el personal funciona en celular y tableta; reglas móviles primero fijadas para el
postulante.

**Independent Test**: las pantallas de 001 en 360, 768 y 1 280 px no tienen desplazamiento
horizontal ni contenido cortado.

### Tests for User Story 4

- [X] T065 [P] [US4] Prueba e2e en `frontend/tests/e2e/adaptable.spec.ts`: en 360 px sin desplazamiento horizontal en ninguna pantalla de 001; la barra es un menú que se abre con un botón y se cierra al elegir; en 768–1 279 px la barra empieza contraída; en horizontal de celular usa el diseño de celular; botones de al menos 44 × 44 px (24 × 24 solo en controles secundarios de tabla con 24 px de separación, FR-019)
- [X] T066 [P] [US4] Prueba e2e de zoom en `frontend/tests/e2e/zoom.spec.ts`: texto al 200 % y vista a 400 % (1 280 → 320 px CSS) sin pérdida de contenido ni funciones (FR-018, WCAG 1.4.4 y 1.4.10); con espaciado de texto aumentado (interlineado 1,5, párrafos 2 em, letras 0,12 em, palabras 0,16 em) no se pierde ni se monta contenido (FR-014, WCAG 1.4.12)

### Implementation for User Story 4

- [X] T067 [US4] Implementar el menú de celular en `frontend/src/app/BarraLateral.tsx` (< 768 px, sin guardar `serums.barra`) y la barra contraída por defecto en tableta (FR-013, US4-5)
- [X] T068 [US4] Agregar a `frontend/src/diseno/Tabla.tsx` el modo de celular: desplazamiento dentro de la tabla o tarjetas por fila (US4-3)
- [X] T069 [US4] Ajustar `frontend/src/diseno/maqueta.css` y los módulos del armazón para 360, 768 y 1 280 px hasta que pasen T065 y T066

**Checkpoint**: armazón y pantallas usables en celular, tableta y escritorio.

---

## Phase 8: User Story 5 - Pantallas de 001 rediseñadas sin cambiar su comportamiento (Priority: P2)

**Goal**: toda pantalla de 001 usa solo `src/diseno` dentro del armazón y hace exactamente lo
mismo que antes.

**Independent Test**: todas las pruebas unitarias y e2e de 001 pasan sin cambiar lo que comprueban,
y los 40 escenarios manuales de 001 dan el mismo resultado.

### Tests for User Story 5

- [X] T070 [US5] Ejecutar `frontend/tests/unit/*.test.tsx` y `frontend/tests/e2e/*.spec.ts` de 001 antes de tocar pantallas y guardar el resultado como línea base en `specs/002-interfaz-ux/checklists/linea-base-001.md`; solo se permite cambiar selectores, nunca lo que se comprueba (SC-003)
- [X] T071 [P] [US5] Prueba de mensajes en `frontend/tests/unit/diseno/mensaje-problema.test.tsx`: cada error de la API se muestra con qué pasó y qué hacer, en trato de «usted» y sin términos técnicos (FR-024)
- [X] T114 [P] [US6] Pruebas de la paginación en `frontend/tests/unit/diseno/tabla.test.tsx` y `paginacion.test.tsx` (FR-021a, RI-015): más de 25 filas → `Paginacion`; 25, 50 o 100 por página con `serums.por-pagina` recordado; `?pagina=` en la dirección; «Filas 26 a 50 de N»; primera, anterior, siguiente y última con nombre accesible y deshabilitadas en los bordes; filtrar u ordenar vuelve a la página 1 y lo anuncia; axe sin fallas en los 3 temas
- [X] T115 [P] [US6] Reescribir `frontend/tests/e2e/tabla-grande.spec.ts` (reemplaza T041): 40 000 filas en `/diseno`, cambiar de página, ordenar y filtrar en 200 ms o menos (FR-022); recargar conserva la página y el tamaño; «Atrás» vuelve a la página anterior
- [X] T116 [P] [US5] Pruebas de `Pasos` en `frontend/tests/unit/diseno/pasos.test.tsx` y e2e en `frontend/tests/e2e/pasos-proceso.spec.ts` (FR-023a): seis pasos con estado en texto e ícono; abre en el paso en curso; `aria-current="step"`; «Anterior» y «Siguiente»; volver a un paso completo; un paso bloqueado se ve, sus acciones están deshabilitadas y dicen el motivo; el foco va al contenido del paso y se anuncia «Paso N de 6»

### Implementation for User Story 5

- [X] T117 [US6] Paginación en `frontend/src/diseno/Tabla.tsx` y `Paginacion.tsx` según `contracts/componentes.md` hasta que pase T114 y T115; quitar el modo virtual y `@tanstack/react-virtual` cuando nada lo use; agregar `serums.por-pagina` a `preferencias.ts` y a `contracts/preferencias.md`
- [X] T118 [US5] Componente `frontend/src/diseno/Pasos.tsx` (+ `Pasos.module.css`, exportado en `index.ts` y en `/diseno`) según `contracts/componentes.md` hasta que pase la parte unitaria de T116
- [X] T072 [P] [US5] Rehacer `frontend/src/features/procesos/*.tsx` (ListaProcesos, CrearProceso, DetalleProceso, ConfiguracionForm, HistorialConfiguracion, Huellas, Preparacion) solo con `src/diseno`; `DetalleProceso` en los seis pasos de FR-023a con `Pasos` (ruta `/procesos/:id/paso/:n`, historial y auditoría como enlaces del encabezado), hasta que pase la parte e2e de T116
- [X] T073 [P] [US5] Rehacer `frontend/src/features/oferta/*.tsx` (CargarOferta, ResultadoCarga, RevisarOferta, OfertaVigente, HistorialOferta, AvanceInstituciones, CargaInstitucion, TablaTotales)
- [X] T074 [P] [US5] Rehacer `frontend/src/features/padron/*.tsx` (CargarPadron, ComparacionPadron, DecisionPadron, EstadoPadron)
- [X] T075 [P] [US5] Rehacer `frontend/src/features/cargas/RegistroArchivos.tsx` y `frontend/src/features/correccion/*.tsx` (Correccion, RegistrarResolucion, VistaPreviaCambios, ConfirmarReapertura, HistorialReaperturas)
- [X] T076 [P] [US5] Rehacer `frontend/src/features/integridad/*.tsx` (BandejaAvisos, Incidentes, DetalleIncidente) y `frontend/src/features/auditoria/ConsultaAuditoria.tsx`
- [X] T077 [US5] Mover `MensajeProblema` a `frontend/src/diseno/MensajeProblema.tsx` con los textos de FR-024, y conservar el aviso de sesión cerrada de 001 (`frontend/src/app/actividad.ts`) con la nueva identidad: en un formulario se muestra en `Dialogo` sin perder lo escrito (RNF-22)
- [X] T078 [US5] Borrar `frontend/src/components/` una vez que nada lo importe, y actualizar `frontend/tests/unit/componentes.test.tsx` hacia las pruebas de `tests/unit/diseno/`
- [X] T079 [US5] Ejecutar las pruebas de 001 y comparar con la línea base de T070; ejecutar los 40 escenarios manuales de 001 y anotar el resultado en `specs/002-interfaz-ux/checklists/linea-base-001.md`

**Checkpoint**: 001 completo en la nueva interfaz y sin regresiones.

---

## Phase 8b: Ajustes de la segunda revisión (2026-12-15)

**Por qué**: el responsable revisó la web en el navegador y la aprobó con estos cambios (spec,
Session 2026-12-15). Ya están hechos y vistos en Chrome; sus pruebas van en T102 y T107.

- [X] T119 [US5] Módulos del menú por proceso (`frontend/src/app/SeccionPorProceso.tsx`): selector de proceso sin etiqueta visible (`Lista` con `etiquetaOculta`), y en Oferta de plazas la tabla completa `features/oferta/OfertaPlazas.tsx` con `Buscador`, filtros de región y profesión, orden por columna y densidad; título «Oferta {proceso}» con la insignia de la versión; sin oferta, estado vacío en vidrio. API: hasta 50 000 plazas por página
- [X] T120 [US5] Detalle de una carga en `/cargas/:cargaId?proceso=` (`features/cargas/DetalleCarga.tsx`): cifras, errores fila por fila paginados, «Descargar errores», «Subir archivo corregido» hacia el paso o la página de la institución, bloqueado cuando ya hay una carga corregida (`features/cargas/correccion.ts`). API: `GET /cargas/{id}/errores` y `?carga=`
- [X] T121 [US5] Auditoría sin recuadro de filtros: buscador por usuario y lista de acciones que da el servidor (`acciones`); API: filtro `usuario`
- [X] T122 [US5] El administrador ve los avisos de integridad (los del auditor); bandeja vacía en un recuadro
- [X] T123 [US5] Recuadros por título en procesos, oferta, padrón, huellas, historial y correcciones: insignia junto al título (`Tarjeta` con `insignia`), densidad en la cabecera (`acciones`), tabla con `tituloOculto` y columnas a la izquierda; vista Historial con configuración, oferta y padrón (`features/padron/HistorialPadron.tsx`); avance por institución con barra total y estado «Cargó»/«Falta»
- [X] T124 [US5] Componentes `Huella` (recuadro celeste claro), `Cifra` y `Buscador` en `frontend/src/diseno/`
- [X] T125 [US2] Números del menú con destino (`frontend/src/app/pendientes.ts`, `BarraLateral` con `destinos`): procesos inconclusos, oferta, padrón, correcciones, cargas sin corregir y avisos; el número es un enlace aparte del de la sección
- [X] T126 [US5] Botones del encabezado del proceso (registro, corrección, auditoría) hacia sus módulos si el rol los ve; si no, la vista dentro del proceso
- [X] T127 [US3] Tema como el prototipo en `frontend/src/app/SelectorTema.tsx`: pausa del fondo, sol/luna y alto contraste aparte; revelado circular con View Transitions en los tres temas (excepción de FR-028)
- [X] T128 Dato sintético para ver la corrección: comando de desarrollo `backend/cmd/demo-correccion` (proceso 2025-II en corrección, una reapertura rechazada y otra confirmada)

---

## Phase 9: User Story 7 - Inicio de sesión con la misma identidad (Priority: P2)

**Goal**: la pantalla de credenciales de Keycloak usa el tema `sigap`, con los mensajes en español
y trato de «usted».

**Independent Test**: cerrar sesión, pulsar «Iniciar sesión»: se ve la identidad y el aviso; con
credenciales malas sale el mensaje único; axe sin fallas en los tres temas.

### Tests for User Story 7

- [X] T080 [P] [US7] Prueba e2e en `frontend/tests/e2e/acceso.spec.ts` contra Keycloak local: identidad, aviso de prototipo, botón sol/luna y botón de alto contraste que cambian y guardan `serums.tema`, «El usuario o la contraseña no son correctos. Revíselos e intente de nuevo.» para usuario inexistente y para contraseña mala, cuenta bloqueada tras intentos fallidos, página vencida, pegar la contraseña permitido (WCAG 3.3.8), axe 0 fallas en los tres temas

### Implementation for User Story 7

- [X] T081 [P] [US7] Crear `deploy/keycloak/temas/sigap/login/theme.properties` (`parent=base`, `locales=es`, `styles=css/tokens.css css/acceso.css`, `scripts=js/tema.js`)
- [X] T082 [P] [US7] Crear `deploy/keycloak/temas/sigap/login/template.ftl` (`<html lang="es" data-tema>`, video de fondo, panel de vidrio, logo SIGAP, botón sol/luna y botón de alto contraste accesibles con el revelado circular de la web (T127), aviso de prototipo e ilustración SVG propia en el error de acceso, FR-025, FR-026) y `login.ftl` (formulario con el aspecto de `Campo` y `Boton`), escapando todo valor con `?html` o `kcSanitize`
- [X] T083 [P] [US7] Crear `deploy/keycloak/temas/sigap/login/messages/messages_es.properties` con `loginAccountTitle`, `invalidUserMessage`, `accountTemporarilyDisabledMessage` y `expiredActionMessage` según contracts/tema-keycloak.md
- [X] T084 [P] [US7] Crear `deploy/keycloak/temas/sigap/login/resources/css/acceso.css` (solo tokens) y `resources/js/tema.js` (misma lógica que `tema-previo.js`, más el cambio de tema desde los botones con el revelado circular de `SelectorTema.tsx`)
- [X] T085 [US7] Crear `frontend/scripts/copiar-tokens.mjs` que copia `tokens.css` y los medios de acceso (`acceso-dia.mp4`, `acceso-noche.mp4` y pósteres) a `deploy/keycloak/temas/sigap/login/resources/`
- [X] T086 [US7] Poner `"loginTheme": "sigap"` en `deploy/keycloak/realm-dev.json`, montar `deploy/keycloak/temas` en `/opt/keycloak/themes` en `deploy/docker-compose.dev.yml` y mantener el bloqueo por intentos fallidos (RNF-19)

**Checkpoint**: la primera pantalla tiene la misma identidad que el sistema.

---

## Phase 10: User Story 8 - Prototipo navegable del sistema completo (Priority: P2)

**Goal**: completar la etapa 2 del prototipo (flujos de 003 a 005). No bloquea el cierre de la 002
(FR-031).

**Independent Test**: el responsable recorre la etapa 2 en escritorio y celular, en los tres
temas, y aprueba cada pantalla.

- [X] T087 [P] [US8] Agregar a `prototipo/app.js` y `prototipo/datos.js` la inscripción y la subsanación del postulante (003), móvil primero, con datos sintéticos
- [X] T088 [P] [US8] Agregar a `prototipo/app.js` la revisión documental (003) y el orden de mérito (004) para el personal
- [X] T089 [US8] Agregar a `prototipo/app.js` la sala de adjudicación (005): turno y cuenta regresiva grande arriba, buscador y lista de plazas con filtros abajo, confirmación en diálogo; sin vidrio, video ni animación decorativa; turno anunciado por `aria-live` (US8-2, FR-028)
- [X] T090 [US8] Verificar la etapa 2 con `prototipo/revision/verificar.cjs --roles` en tres temas y 360/1 280 px, publicar una versión nueva del artefacto privado y registrar la aprobación en `specs/002-interfaz-ux/spec.md` (FR-030, FR-031, SC-012). Avance del 2026-12-15: verificador escrito y corrido (0 fallas en la etapa 2) y versión 10 del artefacto publicada. 2026-12-16: el responsable pidió cambios; se agregaron el saludo con foto del tablero y la barra inferior en celular para el postulante; el resto queda como antes (0 fallas en 318 vistas). Aprobada por el responsable el 2026-12-16; publicada como versión 12 del artefacto privado

---

## Phase 11: User Story 9 - Movimiento, fotos e ilustraciones con mesura (Priority: P3)

**Goal**: transiciones cortas, fondo en video pausable, ilustraciones propias; nada estorba.

**Independent Test**: con reducir movimiento activo no hay ninguna animación; el contenido principal
aparece antes que el video; una imagen que falla no deja ícono roto.

### Tests for User Story 9

- [X] T091 [P] [US9] Pruebas de `FondoVideo` en `frontend/tests/unit/diseno/fondo-video.test.tsx`: `aria-hidden`, póster primero y video tras `load`, pausa con `serums.fondo-pausa=1` y con `prefers-reduced-motion`, cambia de video al pasar de claro a oscuro sin desmontarse, no se monta en alto contraste, si el video falla queda `--respaldo-fondo`
- [X] T092 [P] [US9] Prueba e2e en `frontend/tests/e2e/movimiento.spec.ts`: con `reducedMotion: 'reduce'` no hay animaciones ni transiciones (`getAnimations()` vacío); sin ella, toda transición ≤ 300 ms salvo el revelado del tema y el paso (FR-028) y ninguna bloquea clics; el botón «Pausar la animación del fondo» detiene el video (WCAG 2.2.2, SC-011)

### Implementation for User Story 9

- [X] T093 [US9] Implementar `frontend/src/diseno/FondoVideo.tsx` y `FondoVideo.module.css` (`escena`: `acceso`|`personal`, el mismo elemento persiste entre rutas, póster de respaldo) y montarlo en `Armazon` con el botón «Pausar la animación del fondo» de la cabecera (FR-003a). Hecho el 2026-12-15 con `preload="auto"`, como el prototipo
- [X] T094 [P] [US9] Crear las ilustraciones SVG de línea propias con colores del tema en `frontend/src/diseno/ilustraciones/` y usarlas en `Estado` (vacío, error) y en los tableros, marcadas como decorativas (FR-026, FR-027)
- [X] T095 [P] [US9] Agregar las transiciones de 300 ms o menos (abrir `Dialogo`, contraer la barra, cambiar de sección) en los `*.module.css` correspondientes, usando solo tokens de duración; sin tocar el revelado del tema ni el deslizamiento de `Pasos`, ya aprobados. Adaptada el 2026-12-15: la web ya las tenía (`Dialogo` y la barra con `--t-media`, la entrada de página del prototipo v9); sus duraciones mayores quedan como excepciones de FR-028
- [X] T096 [US9] Reservar el espacio de cada foto e ilustración (`aspect-ratio`) y ocultar la imagen si falla, sin ícono roto (caso borde). Las fotos son fondos CSS con color de respaldo y las ilustraciones son SVG en línea con `aspect-ratio`; el video que falla se quita y deja la foto o `--respaldo-fondo`

**Checkpoint**: todas las historias completas.

---

## Phase 12: Polish & Cross-Cutting Concerns

- [X] T097 Crear `frontend/tests/visual/referencia.spec.ts` con las 12 pantallas de referencia de FR-008 (acceso, sesión cerrada, 4 tableros, procesos, detalle de proceso, oferta, resultado de carga, comparación de padrón, auditoría; la oferta es el módulo `/oferta` y el resultado de carga es `/cargas/:id`) × 3 temas × 1 280 y 360 px, API simulada, animaciones desactivadas, video reemplazado por su póster y fecha fija; umbral 0,1 % de píxeles (SC-005); generar las imágenes en la imagen `mcr.microsoft.com/playwright` en `frontend/tests/visual/__screenshots__/` — 72 imágenes en Linux; cómo regenerar en `frontend/tests/visual/LEEME.md`
- [X] T098 Crear `frontend/tests/e2e/contraste-vidrio.spec.ts`: congelar los videos del personal y del acceso en su fotograma más claro y en el más oscuro, más el color de respaldo, y medir con axe el contraste del texto, los bordes y el foco sobre el vidrio en claro y oscuro (en alto no hay video); falla si no llega a SC-002 (FR-003a) — también mide con el póster quitado; arregló el azul de enlaces en claro y el foco de la cabecera del acceso (ver quickstart, T107)
- [X] T099 Agregar a `.github/workflows/ci.yml` los pasos `npm run verificar:diseno`, pruebas e2e por tema y la regresión visual en el contenedor de Playwright; todos fallan el CI (FR-007, FR-008) — trabajo `visual` en la imagen de Playwright y e2e por proyecto de tema
- [X] T100 [P] Enmendar `.specify/memory/constitution.md` a 1.2.0 con la regla de R-17 en «Flujo de desarrollo y puertas de calidad» y actualizar el informe de sincronía (FR-009)
- [X] T101 [P] Agregar el tema de Keycloak al análisis de ZAP del CI y confirmar 0 alertas altas (principio VII) — corrida local: 0 alertas altas en el acceso de Keycloak
- [X] T102 Ejecutar `npm run test:cobertura` y subir a 90 % cualquier carpeta que no llegue, en total y por carpeta (constitución VI); incluye las pruebas de T119–T127 (`OfertaPlazas`, `DetalleCarga`, `correccion.ts`, `pendientes.ts`, `HistorialPadron`, `Huella`, `Buscador`, `Cifra`, `FondoVideo`, `SelectorTema` nuevo) y las del backend (errores de carga, filtro de usuario y acciones de auditoría, avisos para el administrador)
- [X] T103 [P] Medir con Lighthouse, con 10 Mbps y 40 ms de latencia, el contenido principal del tablero y de la oferta (personal): menos de 2 s (SC-010); anotar en `specs/002-interfaz-ux/checklists/medidas.md` — tablero 1,24 s y oferta 1,07 s
- [X] T104 [P] Medir con Lighthouse en el perfil Slow 4G la pantalla de acceso (Keycloak), la única del postulante que construye la 002: menos de 3 s con su póster (SC-010); anotar en `specs/002-interfaz-ux/checklists/medidas.md` — día 2,92 s y noche 2,79 s con el póster, tras usar el póster de 960 px y diferir el video
- [ ] T105 Revisión manual con NVDA y solo teclado de armazón, tableros, una tabla y el acceso, según quickstart.md; anotar hallazgos en `specs/002-interfaz-ux/checklists/medidas.md`
- [ ] T106 Prueba con personas en dos momentos, con el prototipo aprobado (si no se hizo antes de construir, se hace ahora con la versión 9) y con la web al cerrar la 002: 5 personas sin formación técnica, 3 tareas por rol (encontrar lo pendiente, revisar una carga con errores, aprobar una oferta), SUS ≥ el umbral de SC-007 y ≥ 90 % encuentra lo pendiente desde el tablero (SC-006); anotar en `specs/002-interfaz-ux/checklists/medidas.md`
- [X] T107 Ejecutar los 29 escenarios de `specs/002-interfaz-ux/quickstart.md` y marcar el resultado de cada uno — 26 pasan, 2 parciales (NVDA, T105) y 1 pendiente (T106)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Fase 1)**: sin dependencias.
- **Foundational (Fase 2)**: depende de Setup; bloquea todas las historias.
- **US1 (Fase 3)**: depende de la base. Todas las demás usan sus componentes.
- **US6 (Fase 4)**: depende de US1; va antes de US2 a US5 porque todas usan la `Tabla` (T042).
- **US2 (Fase 5)**: depende de US1 y US6.
- **US3 (Fase 6)**: depende de US1 y US6; sus pruebas pueden empezar en paralelo con US2, pero
  T064 toca `Armazon.tsx` y va después de T050.
- **US4 (Fase 7)**: depende de US2 (barra) y de la `Tabla` (T042) para T068.
- **US5 (Fase 8)**: depende de US1, US2 y US6. T117 (paginación) y T118 (`Pasos`) van antes de T072–T076 (cambio del 2026-12-14, RI-015).
- **Fase 8b**: hecha sobre la fase 8 tras la revisión del 2026-12-15; las fases 9 a 12 parten de ella (tema con botones y revelado circular, `FondoVideo`, recuadros por título, módulos por proceso y números del menú).
- **US7 (Fase 9)**: depende solo de la base (tokens) y del logo (T036); puede ir en paralelo con
  US6, US2, US3, US4 y US5.
- **US8 (Fase 10)**: solo toca `prototipo/`; puede ir en paralelo con todo y no bloquea el cierre.
- **US9 (Fase 11)**: depende de US2 (armazón) y US1 (`Estado`).
- **Polish (Fase 12)**: depende de todas las historias que se cierren en la 002 (US8 no bloquea).
  T098 (contraste sobre vidrio) necesita T093 (`FondoVideo`) y T082 (tema de Keycloak).

### Within Each User Story

- Pruebas primero y en rojo; luego componentes, luego integración en el armazón o las rutas.
- Cada historia termina con su checkpoint antes de pasar a la siguiente prioridad.

### Parallel Opportunities

- Setup: T002–T007 en paralelo tras T001.
- Base: T008–T011 en paralelo; luego T014, T015, T017 y T018 en paralelo.
- US1: T020–T028 en paralelo; T029–T036 en paralelo (un archivo por componente).
- US6: T040 y T041 en paralelo.
- US2: T052–T057 en paralelo tras T048.
- US5: T114–T116 en paralelo; luego T117 y T118; luego T072–T076 en paralelo (una carpeta de `features` por tarea).
- US7 y US8 enteros en paralelo con el resto.

---

## Parallel Example: User Story 1

```text
# Pruebas de componentes a la vez:
T020 boton.test.tsx · T021 campo.test.tsx · T022 lista.test.tsx · T023 subir-archivo.test.tsx
T024 dialogo.test.tsx · T025 avisos.test.tsx · T026 navegacion.test.tsx · T027 tarjetas.test.tsx

# Luego los componentes a la vez:
T029 Boton · T030 Campo/Casilla · T031 Lista · T032 SubirArchivo · T033 Dialogo
T034 Aviso/Estado/Insignia · T035 Pestanas/Menu/Migas/Paginacion · T036 Tarjeta/TarjetaCifra/Logo
```

## Parallel Example: User Story 5

```text
T072 procesos · T073 oferta · T074 padron · T075 cargas + correccion · T076 integridad + auditoria
```

---

## Implementation Strategy

### MVP primero (US1 + US2 + US3, las P1, más la `Tabla` de US6)

1. Fase 1 y Fase 2.
2. US1: sistema de diseño completo y verificación automática.
3. US6: la `Tabla` (la usan US2 a US5).
4. US2: armazón y tableros.
5. US3: temas y accesibilidad.
6. **Parar y validar**: tableros en los tres temas con axe; demo al responsable.

### Entrega incremental

1. MVP (P1) → demo.
2. US5: pantallas de 001 rehechas (001 sigue verde).
3. US4: celular y tableta.
4. US7: inicio de sesión con la identidad.
5. US9: fondo en video, ilustraciones y movimiento.
6. Polish: regresión visual, CI, constitución 1.2.0, medidas con personas.
7. US8 (etapa 2 del prototipo) corre aparte y se aprueba antes de especificar 003.

---

## Notes

- [P] = otro archivo, sin dependencia pendiente.
- Cada cambio de apariencia se aprueba primero en el prototipo (RI-010).
- Hacer commit al cerrar cada tarea o grupo lógico, solo cuando el responsable lo pida.
- Solo datos sintéticos y costo USD 0.
