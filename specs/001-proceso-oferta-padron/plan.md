# Implementation Plan: Proceso, oferta de plazas y padrón de postulantes

**Branch**: `001-proceso-oferta-padron` | **Date**: 2026-11-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-proceso-oferta-padron/spec.md`

**Estado**: Aprobado por el responsable del proyecto (2026-11-20), con las cinco clarificaciones de
la especificación y las correcciones del análisis de consistencia (R-24, R-25).

**Cambios durante la implementación**:

| Fecha | Cambio | Decisión |
|---|---|---|
| 2026-11-21 | El cronograma usa el catálogo `hito_catalogo` con las 26 actividades del cronograma oficial 2026-II (RN-048, FR-005). Nueva ruta `GET /hitos-cronograma`. | R-04 |
| 2026-12-05 | Análisis de consistencia: antivirus ClamAV de los archivos subidos antes de descargarlos (FR-083, RNF-10) y cierre de la sesión tras 15 minutos de inactividad (RNF-22). Tareas T178 a T183. | R-07, R-02 |
| 2026-12-05 | Ruta `POST /avisos/{avisoId}/leer`, permitida también al Auditor porque solo cambia su propio estado de lectura (FR-074, RN-040). | Contrato |
| 2026-12-05 | Respuestas 422 al aprobar y devolver la oferta y al resolver un incidente, y 409 al verificar sin huellas. | Contrato |
| 2026-12-05 | La comparación del padrón devuelve el valor de cada carga (`valores_a`, `valores_b`) para cumplir FR-040; `sha256_archivo` puede ser nulo en archivos de más de 20 MB. | Contrato |
| 2026-11-21 | Revisión de requisitos con el checklist: RN-049 a RN-058, FR-079 a FR-082, institución dueña del establecimiento (`INSTITUCION_NO_CORRESPONDE`), `PERSONA_INCONSISTENTE` y la ruta para cancelar una corrección (estado `CANCELADA`). | spec.md, contrato |
| 2026-11-21 | Se quita `sqlc`. Las consultas SQL se escriben a mano con `pgx` dentro de cada paquete y se prueban contra PostgreSQL real. Desaparece `backend/db/queries/`. | R-03 |

## Summary

El Administrador funcional crea un proceso SERUMS con sus reglas versionadas y carga la oferta de
plazas, que aprueba el Aprobador de la DIGEP. El padrón de habilitados lo suben por separado dos
administradores distintos; el sistema compara ambas copias y el Aprobador solo puede aprobarlo si
coinciden. Completo todo, el proceso se congela con una huella de integridad que se publica,
firmada, en una página pública. Un proceso congelado solo se corrige con una resolución de la
DIGEP cuyo alcance detallado el sistema hace cumplir exactamente. Las huellas se verifican cada
15 minutos y antes de cada paso de no retorno; si no coinciden, el proceso se bloquea y se abre un
incidente. Todo archivo subido queda registrado, y un rol Auditor de solo lectura revisa todo.

Enfoque técnico: una API en Go, sin estado, que también actúa como intermediario de sesión (BFF)
para una aplicación web en React. Todo el estado vive en PostgreSQL. Cada carga se analiza y se
valida en memoria y se guarda en una sola transacción: entra completa o no entra nada. La identidad
la provee Keycloak. La página pública es un sitio estático en un repositorio público de GitHub,
servido por Cloudflare Pages, al que la API envía las filas firmadas sin depender de él para
operar. Esta funcionalidad es la primera que se construye, así que también deja la base del
repositorio, las pruebas y el análisis de seguridad que heredan las demás.

## Technical Context

**Language/Version**: Go 1.26 (API); TypeScript 5 con React 19 (aplicación web)

**Primary Dependencies**: Go: biblioteca estándar `net/http`, `pgx` v5 (SQL escrito a mano, R-03), `goose`,
`excelize` v2, `go-oidc` v3, `golang.org/x/text`, `golang.org/x/time/rate` (límite de
peticiones, R-25); firma con `crypto/ed25519` y cifrado con `crypto/aes` + `crypto/cipher` (GCM) de
la biblioteca estándar (R-24). Web: React 19, Vite, React Router, TanStack Query. Identidad: Keycloak 26 (OIDC).
Publicación: API de contenidos de GitHub y Cloudflare Pages (R-21).

**Storage**: PostgreSQL 17. Los archivos cargados y los documentos de las resoluciones se guardan
en la misma base (ver research R-06). La página pública vive en un repositorio público de GitHub.

**Testing**: `go test` con `testcontainers-go` (PostgreSQL real), pruebas de contrato contra
OpenAPI con `kin-openapi`; Vitest para la web; Playwright con `axe-core` para flujos y
accesibilidad. Cobertura mínima de sentencias de 90 % (constitución VI, v1.1.0), en el total y en
cada paquete de `backend/internal` y cada carpeta de `frontend/src`: el servidor la mide con
`go test -coverpkg=./internal/...` sobre todas sus pruebas y la comprueba
`backend/scripts/cobertura.go`; la web la exige con los umbrales de Vitest. Ambas fallan la
integración continua si no se cumple.

**Target Platform**: servidores Linux (ARM64) en capas gratuitas; navegadores de escritorio
actuales. Desarrollo local con Docker Compose.

**Project Type**: aplicación web (API + aplicación de una sola página).

**Performance Goals**: validar 15 000 filas de oferta en < 1 min (SC-002) y 40 000 registros de
padrón en < 2 min (SC-003); objetivo interno: < 10 s en ambos casos, más < 5 s para comparar las dos
copias del padrón. Detectar una alteración en < 1 h (SC-016): verificación cada 15 min.

**Constraints**: USD 0 (RNF-16); carga todo o nada (RN-014); nada se borra (RN-015); archivos de
hasta 20 MB y 100 000 filas (RN-024); interfaz en español y WCAG 2.2 AA (RNF-14, RNF-15).

**Scale/Scope**: pocos usuarios internos a la vez (administradores, aprobadores, auditores, una
treintena de instituciones); 1–2 procesos por año; 15 000 plazas y 40 000 habilitados por proceso
(80 000 registros con la doble carga); unas 20 pantallas. La página pública puede recibir muchas
visitas, pero es estática y no pasa por la API.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Cómo lo cumple esta funcionalidad | Resultado |
|---|---|---|
| I. Integridad de la adjudicación | No adjudica. Aporta su base: oferta y padrón congelados con huella publicada y firmada (R-12, R-21), doble carga del padrón (R-17) y verificación obligatoria antes de cada paso de no retorno, que la 003–005 deben llamar (R-22). Las operaciones que cambian estado aceptan una clave de idempotencia (R-09). | Cumple |
| II. Alta disponibilidad demostrable | API sin estado y todo el estado en PostgreSQL, por lo que se replica con la base. La publicación usa *outbox* con reintentos: si GitHub o Cloudflare fallan, el sistema sigue operando (R-21). El verificador periódico corre en una sola instancia por bloqueo consultivo y lo retoma otra si esa cae (R-22). Si Keycloak cae, fallan los inicios de sesión nuevos pero las sesiones abiertas siguen, porque se validan contra la tabla `sesion` de PostgreSQL; se recupera al volver Keycloak, sin pérdida de datos. La demostración con pruebas de falla se hace en el plan de la 005. | Cumple, con evidencia diferida |
| III. Cumplimiento normativo trazable | Cada regla del proceso es un parámetro con su norma (R-04). La corrección exige una resolución de la DIGEP (DS 005-97-SA, Novena Disp. Final; TUO Ley 27444 art. 212 [NV]); las adjudicaciones afectadas por una alteración solo se tocan por resolución (art. 213 [NV]). | Cumple |
| IV. Protección de datos personales | Padrón sintético. Sin datos de salud ni discapacidad (RN-018). Lo público son solo huellas de conjuntos completos, que no permiten deducir datos (RN-042, SR-13). Los archivos del padrón solo los descargan el Aprobador y el Auditor, y cada descarga se audita (R-18). | Cumple |
| V. Costo USD 0 y simplicidad | Cinco piezas propias, gratuitas y ya previstas: API, web, PostgreSQL, Keycloak y ClamAV. ClamAV se añade porque RNF-10 exige antivirus antes de descargar un archivo, ya figura en la arquitectura y queda fuera de la ruta crítica: si cae, las cargas siguen y solo se retiene la descarga (R-07). Se añaden dos servicios gratuitos sin servidor que mantener: un repositorio público de GitHub y Cloudflare Pages (este último ya previsto en la arquitectura). Sin colas, sin caché y sin almacenamiento de objetos: el *outbox* y el verificador periódico corren dentro de la API. | Cumple |
| VI. Pruebas primero y evidencia | Cada regla RN-001 a RN-058 tiene su prueba antes de implementarse y T159 lo comprueba; SC-002 a SC-017 se miden en pruebas de integración o de carga; el quickstart lista la evidencia. Cobertura mínima de 90 % en el total y por paquete o carpeta, comprobada en la integración continua (T184, T185). | Cumple |
| VII. Seguridad informática por diseño | Riesgos SR-01 a SR-14 mitigados en R-07, R-08, R-10, R-11 y R-17 a R-22. Separación de funciones en cargas, aprobaciones y reaperturas; rol Auditor de solo lectura forzado en el middleware; clave de firma y clave de cifrado como secretos del entorno; archivos, snapshots, evidencia y documentos cifrados (R-24); bloqueo de cuenta y límite de peticiones (R-25); reino de desarrollo sin contraseñas ni secretos versionados; página pública estática y separada; análisis de código, dependencias y secretos en cada cambio. | Cumple, con una excepción justificada (ver Complexity Tracking) |

Requisitos no funcionales que aplican aquí: RNF-07, RNF-09 (parcial: el doble factor lo completa la
002), RNF-10 (antivirus de los archivos subidos antes de descargarlos, R-07), RNF-11, RNF-12,
RNF-13, RNF-14, RNF-15, RNF-16, RNF-17, RNF-18, RNF-19, RNF-20, RNF-21 y RNF-22 (cierre de la
sesión tras 15 minutos de inactividad, R-02; la excepción de la sala de adjudicación es de la
005). RNF-01 a RNF-06 y RNF-08 se resuelven en las funcionalidades que los ejercitan.

**Resultado de la puerta**: aprobada. Tras el análisis de consistencia (2026-11-20) tiene una
excepción justificada: las filas del padrón no llevan cifrado propio en la aplicación (ver
Complexity Tracking).

**Re-verificación después del diseño (Phase 1)**: el modelo de datos y los contratos no añaden
componentes ni excepciones. Sigue aprobada.

**Re-verificación tras las clarificaciones (2026-11-20)**: se añaden el repositorio público de
GitHub y Cloudflare Pages para la página de huellas. Ambos son gratuitos, no requieren servidor
propio y quedan fuera de la ruta crítica gracias al *outbox*, así que no vulneran los principios II
ni V. Sigue aprobada, sin excepciones.

## Project Structure

### Documentation (this feature)

```text
specs/001-proceso-oferta-padron/
├── spec.md              # Especificación aprobada
├── plan.md              # Este archivo
├── research.md          # Decisiones técnicas (Phase 0)
├── data-model.md        # Modelo de datos (Phase 1)
├── quickstart.md        # Guía de validación (Phase 1)
├── contracts/
│   ├── api.openapi.yaml           # Contrato HTTP de la API
│   ├── plantilla-oferta.md        # Formato del archivo de oferta
│   ├── plantilla-padron.md        # Formato del archivo de padrón
│   └── pagina-publica-huellas.md  # Formato y verificación de la página pública
├── checklists/
│   └── requirements.md
└── tasks.md             # Lo genera /speckit-tasks (no este comando)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   ├── api/                 # Servidor HTTP (API + BFF)
│   ├── migrate/             # Aplica migraciones
│   ├── seed/                # Carga catálogos y usuarios de prueba
│   ├── gen-datos/           # Genera oferta y padrón sintéticos, con errores y diferencias sembrados
│   └── claves-publicacion/  # Genera el par de claves Ed25519 de desarrollo
├── internal/
│   ├── proceso/             # Proceso, estados, configuración, cierre y huella
│   ├── oferta/              # Cargas, versiones, aprobación y consolidación
│   ├── padron/              # Doble carga, comparación, aprobación y rechazo
│   ├── carga/               # Lectura segura, normalización, reporte de errores y registro de archivos
│   ├── correccion/          # Resoluciones, alcance, reaperturas e informe de cambios
│   ├── integridad/          # Verificación periódica y obligatoria, incidentes, restauración y avisos
│   ├── publicacion/         # Filas firmadas, outbox y envío al repositorio público
│   ├── catalogo/            # Instituciones, establecimientos, ubigeo y profesiones
│   ├── auditoria/           # Registro encadenado y consulta
│   ├── acceso/              # Sesión BFF, roles, solo lectura del auditor y alcance por institución
│   ├── httpapi/             # Rutas, middleware, errores y validación contra OpenAPI
│   └── plataforma/          # Base de datos, configuración y registros técnicos
├── db/
│   ├── migrations/          # Migraciones SQL (goose)
│   └── seed/                # Catálogos sintéticos (instituciones, ubigeo, establecimientos, profesiones)
├── testdata/                # Archivos válidos e inválidos de ejemplo
└── tests/
    ├── contract/            # Respuestas validadas contra api.openapi.yaml
    └── integration/         # Flujos con PostgreSQL real

frontend/
├── src/
│   ├── api/                 # Cliente generado desde el contrato
│   ├── features/
│   │   ├── procesos/
│   │   ├── oferta/
│   │   ├── padron/
│   │   ├── cargas/          # Registro de archivos
│   │   ├── correccion/
│   │   ├── integridad/      # Incidentes y avisos
│   │   └── auditoria/
│   ├── components/          # Componentes accesibles compartidos
│   └── pages/
└── tests/
    ├── unit/
    └── e2e/                 # Playwright + axe

deploy/
├── docker-compose.dev.yml   # PostgreSQL, Keycloak y servidor de la página pública local
├── keycloak/realm-dev.json  # Reino de desarrollo con roles y usuarios de prueba
└── publicacion-dev/         # Claves y sitio público locales (ignorados por Git)

pagina-publica/              # Plantilla del sitio estático: index.html, _headers, script de verificación

.github/workflows/ci.yml     # Pruebas y análisis de seguridad en cada cambio
```

**Structure Decision**: aplicación web con dos proyectos, `backend/` y `frontend/`, más `deploy/`
para el entorno local y `pagina-publica/` con la plantilla del sitio que se copia al repositorio
público. Los paquetes de `internal/` siguen las áreas de la especificación, no capas
técnicas, para que cada funcionalidad futura añada su propio paquete. Dentro de cada paquete se
aplica Clean Architecture (entidades en la raíz, `casosdeuso/` y adaptadores como `postgres/`),
según [ADR 0001](../../docs/adr/0001-clean-architecture.md). La infraestructura de
producción (servidores, réplicas, red) no se crea aquí: se planifica en la 005.

## Complexity Tracking

| Excepción | Por qué se necesita | Alternativa más simple rechazada porque |
|---|---|---|
| Las filas de `postulante_habilitado` no se cifran en la aplicación (principio VII y RNF-17 piden datos sensibles cifrados) | La comparación de las dos cargas por documento y profesión (R-17), la restricción de duplicados (RN-023) y la detección de notas distintas necesitan los valores en claro. Esas filas quedan protegidas por el cifrado de disco del proveedor y por copias de respaldo cifradas, que la 005 define y demuestra. Los archivos originales, los snapshots y la evidencia, que concentran los mismos datos, sí se cifran (R-24). | Cifrar cada campo exige columnas adicionales con hash o cifrado determinista y rehacer la comparación y las validaciones: más complejidad para un equipo de 3 personas (principio V) sin cambiar quién puede leer los datos a través de la API. |
