# Implementation Plan: Sistema de diseño e interfaz del sistema SERUMS

**Branch**: `002-interfaz-ux` | **Date**: 2026-12-13 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/002-interfaz-ux/spec.md`

## Summary

Se lleva a la aplicación web real el prototipo aprobado (etapa 1, versión 9): un sistema de diseño
con tokens CSS por tema (claro, oscuro y alto contraste), componentes React propios, la tipografía
Inter y los íconos Tabler; el armazón del personal con barra lateral, migas en píldora y tablero por
rol; el vidrio sobre el fondo en video del valle andino; tablas paginadas con densidad elegible (R-07, cambio del 2026-12-14); y
un tema propio de Keycloak para el inicio de sesión. Las pantallas de 001 se rehacen con esas
piezas sin cambiar su comportamiento. Tres verificaciones automáticas (estilo, regresión visual y
accesibilidad en los tres temas) impiden que las funcionalidades futuras rompan la interfaz. No se
cambia el servidor ni la base de datos.

## Technical Context

**Language/Version**: TypeScript 5.9 con React 19 (web); FreeMarker de Keycloak 26 (tema de inicio
de sesión). El servidor Go 1.26 no cambia.

**Primary Dependencies**: las de 001 (React 19, Vite 8, React Router 7, TanStack Query 5) más
`@tanstack/react-virtual` (tablas grandes, R-07; se retira al paginar), `@fontsource-variable/inter` (R-03) y
`@tabler/icons-react` (R-04). Desarrollo: `stylelint` con `stylelint-declaration-strict-value`
y `vitest-axe` (axe en las pruebas de componentes) (R-11). Todas con licencia libre (MIT, MPL u OFL), costo USD 0.

**Storage**: `localStorage` del navegador para las preferencias de visualización (tema, densidad,
barra, pausa del fondo), por dispositivo (RI-007). Sin cambios en PostgreSQL.

**Testing**: Vitest + Testing Library para componentes y pantallas (cobertura de 90 % en el total y
en cada carpeta, incluidas las nuevas `src/diseno` y `src/features/tablero`); Playwright con
`@axe-core/playwright` en los tres temas y en 360 y 1 280 px (R-14); regresión visual con
`toHaveScreenshot` en Linux (R-12); Stylelint, ESLint y `sin-amarillo.mjs` (R-11). Las pruebas e2e
de 001 se mantienen sin cambiar lo que comprueban (SC-003).

**Target Platform**: navegadores actuales de escritorio y de celular (Chrome, Edge, Firefox,
Safari); Keycloak 26 en contenedor.

**Project Type**: aplicación web (API existente + aplicación de una sola página) y tema de
Keycloak.

**Performance Goals**: contenido principal del personal en menos de 2 s y del postulante en menos
de 3 s con 4G (SC-010); cambiar de página, filtrar u ordenar 40 000 filas en 200 ms o menos (FR-022); animaciones de 300 ms o menos
(RI-008).

**Constraints**: WCAG 2.2 AA en los tres temas (RNF-14); sin amarillo ni ámbar (RI-012); sin marca
del Estado y con aviso de prototipo académico (principio IV); USD 0 (RNF-16); el video de fondo no
bloquea la carga y se puede pausar (WCAG 2.2.2).

**Scale/Scope**: unas 20 pantallas de 001, 4 tableros por rol, el armazón, la pantalla de
credenciales y unos 20 componentes del sistema de diseño.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Cumplimiento | Estado |
|---|---|---|
| I. Integridad de la adjudicación | No toca la adjudicación ni el servidor. La sala (005) no lleva vidrio, video ni animación decorativa (FR-028). | Cumple |
| II. Alta disponibilidad | Sin componentes nuevos en la ruta crítica. Si falla el video o la foto, el vidrio cae sobre el color liso del tema (`--respaldo-fondo`) y el contenido sigue usable. Si falla el tema de Keycloak, Keycloak usa su tema base y el inicio de sesión sigue funcionando. | Cumple |
| III. Cumplimiento normativo | Los roles y permisos de 001 no cambian; la barra solo muestra lo que el rol puede usar (FR-010). | Cumple |
| IV. Protección de datos | Solo datos sintéticos; las fotos y los videos son generados y sin personas reales identificables (RI-011). Logo propio SIGAP, aviso de prototipo académico en toda pantalla y sin marca del Estado (FR-006). Las preferencias no tienen datos personales. | Cumple |
| V. Costo USD 0 y simplicidad | Tres dependencias pequeñas y libres, justificadas en R-03, R-04 y R-07. Sin servicios de pago (R-12). Sin endpoint nuevo (R-13). | Cumple |
| VI. Pruebas primero y 90 % | Cada componente tiene su prueba antes de usarse en una pantalla (RI-009). Las carpetas nuevas entran a los umbrales de Vitest. Las verificaciones de estilo y visuales fallan el CI. | Cumple |
| VII. Seguridad por diseño | Las contraseñas siguen en Keycloak (R-09). El tema usa plantillas mínimas y escapa todo texto. El error de credenciales no revela si el usuario existe. Sin estilos ni guiones de terceros: Inter y los íconos se sirven desde el propio sitio (R-03). El guion previo al pintado va como archivo propio (`/tema-previo.js`), no en línea, para admitir una CSP estricta. Las dependencias nuevas pasan `npm audit` sin altas ni críticas (RNF-21). | Cumple |
| RNF-14 Accesibilidad | axe en los tres temas y dos anchos, foco visible, saltar al contenido, anuncios `aria-live`, lista desplegable con patrón APG y revisión manual con NVDA (R-08, R-14). | Cumple |
| RNF-15 Usabilidad | Textos de «usted» y errores con qué pasó y qué hacer (FR-024). SUS y tiempo hasta lo pendiente medidos con personas (SC-006, SC-007). | Cumple |
| RNF-22 Control de sesión | El aviso de sesión cerrada de 001 se conserva con la nueva identidad. | Cumple |

**Riesgos de seguridad y mitigación (principio VII)**:

- **Tema de Keycloak manipulado o con XSS**: las plantillas usan el escape de FreeMarker (`?html`)
  y no muestran datos del usuario fuera de los campos de Keycloak. Se prueban con ZAP en el CI.
- **Fuga del usuario en mensajes**: un solo mensaje para usuario o contraseña incorrectos.
- **Dependencias nuevas**: versiones fijadas en `package-lock.json` y `npm audit` en el CI.
- **Medios externos**: ningún recurso se pide a otro dominio.

**Desvíos del spec aprobados en el prototipo** (RI-010 y RI-013 los permiten si se aprueban en el
prototipo):

- **Vidrio y video en todas las pantallas del personal**, no solo en los tableros. Se registran
  en el spec (RI-013 y FR-003a, 2026-12-13), con el vidrio más opaco que cumple SC-002 (R-06).
- **Transición de entrada y salida**: se conserva el aspecto aprobado, pero como indicador de
  carga y sin demoras fijas, para cumplir RI-008 (R-10).

**Resultado de la puerta (antes de la fase 0)**: aprobada, sin violaciones.

**Re-evaluación tras el diseño (fase 1)**: aprobada. El modelo de datos solo añade preferencias
locales. Los contratos describen componentes, tokens y el tema de Keycloak, sin API nueva. El
quickstart cubre cada criterio medible.

## Project Structure

### Documentation (this feature)

```text
specs/002-interfaz-ux/
├── plan.md              # Este archivo
├── research.md          # Fase 0: decisiones R-01 a R-17
├── data-model.md        # Fase 1: preferencias, tableros, pantallas de referencia, tokens
├── quickstart.md        # Fase 1: escenarios de validación
├── contracts/
│   ├── tokens.md                 # Nombres y valores de los tokens por tema
│   ├── componentes.md            # Catálogo y API de los componentes del sistema de diseño
│   ├── preferencias.md           # Claves de localStorage y reglas
│   ├── tableros.md               # Tarjetas de cada rol y de qué endpoint salen
│   └── tema-keycloak.md          # Plantillas, mensajes y recursos del tema de inicio de sesión
├── checklists/
│   └── requirements.md
└── tasks.md             # Fase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
frontend/
├── index.html                    # carga public/tema-previo.js antes de pintar (R-05)
├── public/medios/                # videos y fotos optimizados + CREDITOS.md (R-16)
├── scripts/
│   ├── copiar-tokens.mjs         # copia tokens y medios al tema de Keycloak (R-09)
│   └── sin-amarillo.mjs          # tonos prohibidos y contraste de pares (R-11)
├── .stylelintrc.json             # solo var(--…) fuera de tokens.css (R-11)
├── src/
│   ├── diseno/                   # NUEVO: sistema de diseño
│   │   ├── tokens.css            # única fuente de colores, tipos, espacios, vidrio, tiempos
│   │   ├── base.css              # reinicio, foco, tipografía, reducir movimiento/transparencia
│   │   ├── maqueta.css           # utilidades de maquetación
│   │   ├── preferencias.ts       # usePreferencias: tema, densidad, barra, pausa
│   │   ├── Icono.tsx  Logo.tsx  Boton.tsx  Campo.tsx  Lista.tsx  Casilla.tsx
│   │   ├── SubirArchivo.tsx  Tabla.tsx  Dialogo.tsx  Aviso.tsx  Estado.tsx
│   │   ├── Insignia.tsx  Pestanas.tsx  Menu.tsx  Migas.tsx  Tarjeta.tsx
│   │   ├── TarjetaCifra.tsx  Paginacion.tsx  FondoVideo.tsx  Carga.tsx
│   │   └── *.module.css          # un módulo por componente
│   ├── app/
│   │   ├── Armazon.tsx           # barra lateral, cabecera, migas, aviso de prototipo
│   │   ├── BarraLateral.tsx      # secciones por rol, contraída/desplegada, menú en celular
│   │   ├── Entrada.tsx           # logo como indicador de carga (R-10)
│   │   └── rutas.tsx             # + /tablero como inicio
│   ├── components/               # se vacía: sus piezas pasan a src/diseno
│   └── features/
│       ├── tablero/              # NUEVO: tableros por rol (R-13)
│       └── …                     # pantallas de 001 rehechas con src/diseno
└── tests/
    ├── unit/diseno/              # pruebas de cada componente
    ├── e2e/                      # 001 en tres temas + accesibilidad
    └── visual/                   # pantallas de referencia (R-12)

deploy/keycloak/
├── realm-dev.json                # loginTheme: "sigap"
└── temas/sigap/login/            # NUEVO: tema de inicio de sesión (R-09)
    ├── theme.properties
    ├── template.ftl  login.ftl
    ├── messages/messages_es.properties
    └── resources/{css,medios}/   # copiados por copiar-tokens.mjs

.specify/memory/constitution.md   # enmienda 1.2.0 (R-17)
.github/workflows/ci.yml          # + estilo, sin-amarillo y regresión visual
```

**Structure Decision**: se mantiene la aplicación web de 001. El sistema de diseño vive en
`frontend/src/diseno` y reemplaza a `frontend/src/components`; las pantallas de cada funcionalidad
solo componen piezas de `diseno`. El tema de inicio de sesión vive junto a la configuración de
Keycloak en `deploy/keycloak`. El prototipo (`prototipo/`) queda como referencia aprobada y no se
compila con la web.

## Complexity Tracking

Sin violaciones de la constitución que justificar.
