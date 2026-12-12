---

description: "Lista de tareas de la funcionalidad 001: proceso, oferta de plazas y padrón de postulantes"
---

# Tasks: Proceso, oferta de plazas y padrón de postulantes

**Input**: documentos de diseño en `specs/001-proceso-oferta-padron/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: se incluyen. El principio VI de la constitución exige que cada regla de negocio tenga su
prueba escrita **antes** de implementarse. En cada fase, las pruebas van primero y deben fallar
antes de escribir el código.

**Organization**: las tareas se agrupan por historia de usuario. Las etiquetas `[US1]` … `[US8]`
usan el mismo número que las historias de `spec.md`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: puede ejecutarse en paralelo (archivos distintos, sin dependencias pendientes)
- **[Story]**: historia de usuario a la que pertenece (US1 … US8)
- Cada tarea indica la ruta exacta del archivo

## Path Conventions

- API: `backend/cmd/`, `backend/internal/<paquete>/`, `backend/db/migrations/`,
  `backend/tests/contract/`, `backend/tests/integration/`
- Consultas SQL: escritas a mano con `pgx` dentro del paquete que las usa, sin `sqlc` (R-03,
  cambio del 2026-11-21)
- Web: `frontend/src/features/<área>/`, `frontend/src/components/`, `frontend/tests/`
- Entorno local: `deploy/`; plantilla del sitio público: `pagina-publica/`
- Códigos de error, estados y campos: los de `data-model.md` y `contracts/api.openapi.yaml`

## Orden de las historias

Las historias se implementan por prioridad: P1 (US1, US2, US3), luego P2 y al final P3 (US6). Dentro
de P2 el orden es US4 → US5 → US8 → US7, porque la corrección (US7) usa la verificación de huellas
y la publicación que construye US8 (R-19 paso 5, R-22 paso 2).

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: crear el repositorio de código, el entorno local y el flujo de integración continua.

- [X] T001 Crear la estructura de carpetas de `plan.md` (sección Source Code): `backend/cmd/{api,migrate,seed,gen-datos,claves-publicacion}`, `backend/internal/{proceso,oferta,padron,carga,correccion,integridad,publicacion,catalogo,auditoria,acceso,httpapi,plataforma}`, `backend/db/{migrations,queries,seed}`, `backend/testdata`, `backend/tests/{contract,integration,testutil}`, `frontend/`, `deploy/keycloak`, `deploy/publicacion-dev`, `pagina-publica/`
- [X] T002 Inicializar el módulo Go en `backend/go.mod` con Go 1.26 y las dependencias de `plan.md`: `github.com/jackc/pgx/v5`, `github.com/pressly/goose/v3`, `github.com/xuri/excelize/v2`, `github.com/coreos/go-oidc/v3`, `golang.org/x/oauth2`, `golang.org/x/text`, `golang.org/x/time` (límite de peticiones, R-25), `github.com/getkin/kin-openapi`, `github.com/testcontainers/testcontainers-go` (módulo postgres)
- [X] T003 [P] ~~Configurar sqlc en `backend/sqlc.yaml`~~ Sustituida (R-03, 2026-11-21): sin generador de código; el acceso a datos usa `pgx` v5 con SQL escrito a mano (`backend/internal/plataforma/basedatos.go`)
- [X] T004 [P] Inicializar la web con Vite, React 19 y TypeScript 5 en `frontend/package.json`, con React Router, TanStack Query, Vitest, Testing Library, Playwright, `@axe-core/playwright` y `openapi-typescript` (dependencia de desarrollo para T005); `index.html` con `lang="es"`
- [X] T005 [P] Añadir el script `gen:api` en `frontend/package.json` que genera `frontend/src/api/schema.d.ts` con `openapi-typescript` desde `specs/001-proceso-oferta-padron/contracts/api.openapi.yaml`
- [X] T006 [P] Crear `deploy/docker-compose.dev.yml` que lee `deploy/.env`, con PostgreSQL 17 (puerto 5432), Keycloak 26 importando `deploy/keycloak/realm-dev.json` (con `KC_DEV_PASSWORD` y `KC_BFF_CLIENT_SECRET` como variables de entorno del contenedor) y un servidor estático (nginx) en el puerto 8090 que sirve `deploy/publicacion-dev/sitio/`
- [X] T007 [P] Crear el reino de desarrollo `deploy/keycloak/realm-dev.json`: cliente confidencial `serums-bff` con flujo de código y PKCE; roles `administrador_funcional`, `aprobador_digep`, `institucion_ofertante`, `auditor`; atributo de usuario `institucion_id` incluido en el token; usuarios `admin1`, `admin2` (administrador_funcional), `aprobador1`, `aprobador2` (aprobador_digep), `inst-diresa-aya` (institucion_ofertante, `institucion_id=DIRESA-AYACUCHO`), `inst-essalud` (institucion_ofertante, `institucion_id=ESSALUD`), `auditor1` (auditor). El archivo no contiene ninguna contraseña ni secreto (RNF-20): las contraseñas de los usuarios usan el marcador `${KC_DEV_PASSWORD}` y el secreto del cliente `${KC_BFF_CLIENT_SECRET}`, que Keycloak reemplaza al importar; si el marcador no se resuelve en la versión usada, crear los usuarios con `deploy/keycloak/crear-usuarios.sh` (`kcadm.sh`) leyendo esas mismas variables. El reino activa `bruteForceProtected: true` con `failureFactor: 5` y espera creciente de hasta 15 minutos (R-25, RNF-19)
- [X] T008 [P] Crear `backend/.env.example` con `DATABASE_URL`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_REDIRECT_URL`, `SESION_CLAVE_CIFRADO`, `PUBLICACION_DESTINO` (`local` o `github`), `PUBLICACION_DIR_LOCAL=../deploy/publicacion-dev/sitio`, `PUBLICACION_CLAVE_PRIVADA` (ruta o PEM), `GITHUB_TOKEN`, `GITHUB_REPO`, `VERIFICACION_INTERVALO=15m`, `CIFRADO_CLAVE_DATOS` (32 bytes en base64, R-24), `CIFRADO_CLAVE_ID`, `LIMITE_USUARIO_RPS=20`, `LIMITE_CARGAS_POR_MINUTO=5`, `LIMITE_IP_RPS=30` (R-25), sin valores reales
- [X] T009 [P] Crear `deploy/.env.example` con `KC_DEV_PASSWORD` y `KC_BFF_CLIENT_SECRET` sin valor, y una nota de que `OIDC_CLIENT_SECRET` de `backend/.env` debe ser igual a `KC_BFF_CLIENT_SECRET`
- [X] T010 [P] Añadir a `.gitignore` `deploy/.env`, `deploy/publicacion-dev/`, `backend/.env`, `backend/testdata/generados/`, `*.pem` y `frontend/node_modules/`
- [X] T011 [P] Configurar el análisis estático en `backend/.golangci.yml` (incluye `gosec`) y ESLint con Prettier en `frontend/eslint.config.js`
- [X] T012 [P] Crear `.github/workflows/ci.yml` que en cada cambio ejecute `go test ./...` (con Docker para testcontainers), `govulncheck`, `gosec`, `gitleaks`, `npm test`, `npm audit --audit-level=high` y Playwright con axe; los reportes se guardan como artefactos (R-15, principio VI). `gitleaks` corre sin excepciones para `deploy/keycloak/realm-dev.json`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: base que todas las historias necesitan: base de datos, auditoría encadenada, sesión
BFF, autorización, lectura segura de archivos, forma canónica y estado del proceso.

**⚠️ CRITICAL**: ninguna historia empieza antes de terminar esta fase.

### Tests for Foundational ⚠️

> Escribir primero y comprobar que fallan.

- [X] T013 [P] Crear el arnés de pruebas con PostgreSQL real en `backend/tests/testutil/postgres.go`: levanta PostgreSQL 17 con testcontainers, aplica las migraciones de goose y devuelve un `pgxpool.Pool`; y `backend/tests/testutil/sesion.go` con un ayudante que crea una sesión de prueba para cualquiera de los siete usuarios de T007 sin pasar por Keycloak
- [X] T014 [P] Crear el arnés de contrato en `backend/tests/contract/arnes_test.go`: carga `specs/001-proceso-oferta-padron/contracts/api.openapi.yaml` con kin-openapi y valida cada respuesta con `openapi3filter.ValidateResponse`; toda prueba de contrato posterior lo usa
- [X] T015 [P] Prueba unitaria de la cadena de auditoría en `backend/internal/auditoria/cadena_test.go`: `hash` = SHA-256(`hash_anterior` + campos canónicos de la entrada); alterar una entrada intermedia hace que `VerificarCadena` devuelva la posición rota
- [X] T016 [P] Prueba de integración de auditoría en `backend/tests/integration/auditoria_test.go`: `UPDATE` y `DELETE` sobre `auditoria` fallan con el usuario de la API; una entrada alterada como superusuario rompe la cadena (R-10, RNF-12)
- [X] T017 [P] Prueba unitaria del middleware de acceso en `backend/internal/acceso/middleware_test.go`: sin sesión → 401; una sesión con solo el rol `auditor` recibe `403 SOLO_LECTURA` en todo método distinto de `GET`, salvo `POST /procesos/{procesoId}/huellas/verificar`; una ruta sin permiso declarado se niega (RN-040, R-11)
- [X] T018 [P] Prueba unitaria de la lectura segura en `backend/internal/carga/lector_test.go`: archivo de más de 20 MB → `ARCHIVO_DEMASIADO_GRANDE` sin leerlo entero; extensión `.xlsx` con contenido que no es ZIP → `FORMATO_INVALIDO`; `.xlsx` que supera los límites `UnzipSizeLimit`/`UnzipXMLSizeLimit` → `FORMATO_INVALIDO`; más de 100 000 filas → `FORMATO_INVALIDO`; encabezados distintos o en otro orden → `COLUMNAS_INCORRECTAS`; solo encabezados → `ARCHIVO_VACIO`; una celda con fórmula se lee como su valor de texto (R-07, RN-024)
- [X] T019 [P] Prueba unitaria de normalización en `backend/internal/carga/normalizar_test.go`: `"  ayacúcho "` y `"AYACUCHO"` dan lo mismo; se conserva la `Ñ`; los espacios repetidos se reducen a uno (RN-020, R-13)
- [X] T020 [P] Prueba unitaria del reporte de errores en `backend/internal/carga/reporte_test.go`: CSV UTF-8 con BOM y columnas `fila,columna,valor,motivo`; toda celda que empieza con `=`, `+`, `-`, `@`, tabulación o retorno de carro sale precedida de un apóstrofo (FR-037, R-08)
- [X] T021 [P] Prueba unitaria de la forma canónica en `backend/internal/proceso/canonico_test.go`: para configuración, oferta y padrón, los mismos registros en otro orden dan la misma huella; texto en NFC; decimales con punto y sin ceros sobrantes (`14.2500` → `14.25`); booleanos `true`/`false`; separador `|`; líneas terminadas en `\n` y ordenadas por la clave de la tabla "Forma canónica" de `data-model.md`
- [X] T022 [P] Prueba unitaria de idempotencia en `backend/internal/httpapi/idempotencia_test.go`: la misma `Idempotency-Key` del mismo usuario y operación devuelve la misma respuesta sin repetir la acción; otra operación con la misma clave → 422
- [X] T023 [P] Prueba del estado del proceso en `backend/internal/proceso/estado_test.go` (con PostgreSQL de T013): en `EN_PREPARACION` se permite cambiar cualquier elemento; en `LISTO_PARA_CONVOCAR` devuelve el error tipado `Rechazo{codigo: PROCESO_CONGELADO}`; un número de versión distinto al esperado → `Rechazo{codigo: VERSION_DESACTUALIZADA}` (409); tras revertir la transacción de la operación, `auditoria.RegistrarRechazo` deja la entrada `RECHAZADO` confirmada en la base (RN-017, R-09, R-18)
- [X] T024 [P] Prueba unitaria del cifrado en `backend/internal/plataforma/cifrado_test.go`: cifrar y descifrar devuelve el mismo contenido; el resultado empieza con el byte de versión y el `clave_id`; dos cifrados del mismo texto difieren (nonce aleatorio); un byte alterado, otra clave o un `clave_id` desconocido producen error y nunca texto parcial (R-24)
- [X] T025 [P] Prueba unitaria del límite de peticiones en `backend/internal/httpapi/limite_test.go`: al superar 20 peticiones por segundo de un usuario, o 5 cargas por minuto, responde `429 LIMITE_EXCEDIDO` con `Retry-After`; otro usuario y otra IP no se ven afectados; antes de autenticar se limita por IP a 30 peticiones por segundo (R-25, RNF-19)
- [X] T026 [P] Prueba de la sesión BFF en `backend/internal/acceso/bff_test.go` con un proveedor OIDC falso (servidor `httptest`): la cookie `sesion` sale con `HttpOnly`, `Secure`, `SameSite=Strict` y `Path=/`; un `callback` con `state` distinto, sin `nonce` válido o sin el verificador PKCE se rechaza sin crear sesión; en `sesion` el identificador se guarda como hash y los tokens cifrados; tras `POST /auth/logout` la sesión ya no existe en la base y la cookie deja de servir; una operación que cambia estado sin `X-CSRF-Token` válido → 403 (R-02)

### Implementation for Foundational

- [X] T027 Crear la migración de catálogos `backend/db/migrations/00001_catalogos.sql`: `institucion` (`id` texto PK, `nombre`, `nombre_normalizado`, `tipo`), `ubigeo` (`codigo` de 6 dígitos PK, `departamento`, `provincia`, `distrito` y sus formas normalizadas), `establecimiento` (`codigo_renipress` PK, `nombre`, `ubigeo` FK, `institucion_id` FK), `profesion` (`codigo` PK, `nombre`, `nombre_normalizado`), `grado_dificultad` (`codigo` de `GD-1` a `GD-5`), `clave_regla` (`clave` PK, `tipo_valor`, `obligatoria`, `descripcion`)
- [X] T028 Crear la migración de auditoría `backend/db/migrations/00002_auditoria.sql`: tabla `auditoria` (`id` secuencia, `ocurrido_en`, `usuario`, `rol`, `ip`, `accion`, `elemento_tipo`, `elemento_id`, `resultado` `PERMITIDO`/`RECHAZADO`, `detalle` jsonb, `hash_anterior`, `hash`); `REVOKE UPDATE, DELETE` al rol de la API y disparador que rechaza ambos
- [X] T029 Crear la migración de soporte `backend/db/migrations/00003_soporte.sql`: `sesion` (`id` guardado como hash de un valor aleatorio de 256 bits, `usuario`, `roles`, `institucion_id`, tokens cifrados, `creada_en`, `expira_en`) e `idempotencia` (`clave`, `usuario`, `operacion`, `respuesta`, `creada_en`; PK `clave`+`usuario`; se purga a las 24 h)
- [X] T030 Crear la migración del proceso `backend/db/migrations/00004_proceso.sql`: enum `estado_proceso` (`EN_PREPARACION`, `LISTO_PARA_CONVOCAR`, `EN_CORRECCION`, `INTEGRIDAD_COMPROMETIDA`); tabla `proceso` (`id` uuid, `anio` smallint, `periodo` texto `I`/`II`, `estado`, `estado_previo` nulo, `version` entero, `creado_por`, `creado_en`) con único (`anio`, `periodo`) (RN-001)
- [X] T031 Crear la migración del registro de cargas `backend/db/migrations/00005_carga.sql`: `carga` con los campos de `data-model.md` (`tipo` `OFERTA`/`PADRON`, `institucion_id`, `reapertura_id` uuid nulo, `nombre_archivo`, `formato` `XLSX`/`CSV`, `tamano_bytes`, `sha256_archivo`, `sha256_declarado`, `contenido` bytea nulo, `estado` `RECHAZADA`/`CON_ERRORES`/`ACEPTADA`/`APROBADA`/`NO_APROBADA`, `motivo_estado`, `filas_totales`, `filas_con_error`, `subido_por`, `subido_en`, `origen` `ARCHIVO`/`RESTAURACION` con valor por defecto `ARCHIVO`, `incidente_id` uuid nulo) y un disparador que solo permite cambiar `estado` (y `motivo_estado`) de `ACEPTADA` a `APROBADA` o `NO_APROBADA`; las cargas con `origen = RESTAURACION` se insertan directamente como `APROBADA` (el disparador solo vigila las actualizaciones); `carga_error` (`carga_id`, `fila` nula, `columna`, `valor` recortado a 200 caracteres, `codigo_motivo`, `motivo`)
- [X] T032 [P] Implementar la plataforma en `backend/internal/plataforma/config.go` (lee las variables de T008), `backend/internal/plataforma/basedatos.go` (pool pgx y ayudante `EnTransaccion`) y `backend/internal/plataforma/registro.go` (slog en JSON, sin datos personales del padrón)
- [X] T033 [P] Implementar `backend/internal/plataforma/cifrado.go`: `Cifrar(claro []byte) []byte` y `Descifrar(cifrado []byte) ([]byte, error)` con AES-256-GCM de la biblioteca estándar, formato byte de versión + `clave_id` + nonce de 12 bytes + texto cifrado; la clave se lee de `CIFRADO_CLAVE_DATOS` y la API no arranca si falta o no mide 32 bytes (hace pasar T024, R-24)
- [X] T034 Escribir las consultas de auditoría y la cadena en `backend/internal/auditoria/registro.go`: `Registrar(ctx, tx, Entrada)` toma la última entrada con bloqueo, calcula `hash` y la inserta en la misma transacción de la acción; `VerificarCadena(ctx)` recorre la tabla (hace pasar T015, T016) (RN-054)
- [X] T035 Implementar `backend/internal/auditoria/rechazo.go`: `RegistrarRechazo(ctx, pool, Entrada)` abre su propia transacción, registra la entrada con `resultado = RECHAZADO` y la confirma, para que el rechazo quede aunque la transacción de la operación se revierta; y el ayudante `httpapi.ResponderRechazo(w, r, rechazo)` que la llama y responde el `Problema` (R-10, R-18)
- [X] T036 Implementar `backend/internal/proceso/canonico.go`: funciones `CanonicoConfiguracion`, `CanonicoOferta`, `CanonicoPadron` que producen el texto canónico de la tabla de `data-model.md` y `Huella(texto) string` (SHA-256 hex) (hace pasar T021)
- [X] T037 Implementar `backend/internal/proceso/estado.go`: tipo de error `Rechazo{Codigo, Detalle, Status}`; `BloquearProceso(ctx, tx, id, versionEsperada)` con `SELECT … FOR UPDATE` y comparación de versión; `ExigirModificable(ctx, tx, proceso, elemento)` que en esta fase solo permite `EN_PREPARACION` y devuelve `Rechazo{PROCESO_CONGELADO}` en el resto, sin auditar por sí misma: el manejador revierte y llama a `ResponderRechazo` de T035 (hace pasar T023; US7 y US8 la amplían)
- [X] T038 Implementar `backend/internal/httpapi/router.go` y `backend/internal/httpapi/errores.go`: enrutador `net/http` con métodos y parámetros; respuesta de error `Problema` del contrato con `codigo`, `detalle` e `informe` opcional; middleware de cabeceras de seguridad, límite de cuerpo de 1 MB para las rutas JSON, identificador de petición y recuperación de pánicos. Las rutas de carga (`/oferta/cargas`, `/padron/cargas`) y de resoluciones no usan ese límite: leen el multipart con su propio corte (20 MB para cargas, 10 MB para el PDF), y un archivo mayor se registra como carga `RECHAZADA` con `ARCHIVO_DEMASIADO_GRANDE`, solo con sus metadatos, y responde `413` (RN-029, R-07)
- [X] T039 Implementar `backend/internal/httpapi/idempotencia.go`: middleware `Idempotency-Key` sobre la tabla `idempotencia` para todos los `POST` y `PUT` que cambian estado (hace pasar T022)
- [X] T040 Implementar `backend/internal/httpapi/limite.go`: middleware con `golang.org/x/time/rate` que limita por IP antes de autenticar y por usuario de sesión después (general y cargas de archivo por separado), con los valores de `LIMITE_*`; responde `429 LIMITE_EXCEDIDO` con `Retry-After` según la respuesta `LimiteExcedido` del contrato; los limitadores inactivos se liberan para no crecer sin fin; registrarlo en `router.go` (hace pasar T025, R-25)
- [X] T041 Implementar la sesión BFF en `backend/internal/acceso/bff.go`: `GET /auth/login`, `GET /auth/callback`, `POST /auth/logout` y `GET /me` con go-oidc; tokens guardados cifrados en `sesion` con `plataforma/cifrado.go`; cookie `HttpOnly`, `Secure`, `SameSite=Strict`; emite el token que el contrato exige en la cabecera `X-CSRF-Token` y lo comprueba en toda operación que cambia estado (R-02) (hace pasar T026)
- [X] T042 Implementar `backend/internal/acceso/permisos.go` con la matriz "Roles y permisos" de `data-model.md` como tabla `Accion → roles` y `backend/internal/acceso/middleware.go`: exige sesión, comprueba el permiso de la ruta, niega lo no declarado, aplica `403 SOLO_LECTURA` al rol `auditor` con la única excepción de verificar huellas, pone `institucion_id` en el contexto y audita cada rechazo (hace pasar T017)
- [X] T043 [P] Implementar la lectura segura en `backend/internal/carga/lector.go`: `.xlsx` y `.csv` UTF-8, corte a 20 MB, tipo por firma del contenido, límites de descompresión de excelize, máximo 100 000 filas, encabezados exactos de la plantilla, solo valores de texto (hace pasar T018)
- [X] T044 [P] Implementar `backend/internal/carga/normalizar.go` (mayúsculas, sin tildes salvo `Ñ`, recorte y espacios simples) (hace pasar T019)
- [X] T045 [P] Implementar `backend/internal/carga/reporte.go` (CSV con BOM y neutralización de fórmulas) (hace pasar T020)
- [X] T046 Implementar `backend/internal/carga/registro.go`: `RegistrarCarga(ctx, tx, Carga, errores)` inserta la fila de `carga` con `sha256_archivo` (calculado sobre el archivo en claro), guarda `contenido` cifrado con `plataforma.Cifrar` salvo si superó el tamaño máximo, y sus `carga_error`; recibe el `estado` ya decidido, porque los controles del proceso y del autor se hacen antes (R-18); se usa para todo intento, incluidos los rechazados, que se registran en una transacción propia (RN-029, R-24)
- [X] T047 Implementar `backend/cmd/migrate/main.go` (goose `up`/`down`/`status`) y `backend/cmd/api/main.go` (configuración, pool, enrutador y arranque ordenado de los procesos en segundo plano que añaden US8)
- [X] T048 Implementar `backend/cmd/seed/main.go` con los datos de `backend/db/seed/`: `instituciones.csv`, `ubigeo.csv`, `establecimientos.csv`, `profesiones.csv`, `grados.csv` y `claves_regla.csv` con las claves de la tabla de `data-model.md` (`peso_evaluacion`, `peso_promedio_ponderado`, `decimales_puntaje`, `bonificaciones`, `criterio_desempate`, `numero_llamados`, `intentos_por_turno`, `tiempo_turno_segundos`, `fases`, `nota_minima`, `nota_maxima`) más `profesiones_admitidas`, cada una con su `tipo_valor` y si es obligatoria; calcula las columnas normalizadas con `carga/normalizar.go`
- [X] T049 Implementar `backend/cmd/gen-datos/main.go` con las opciones `-semilla`, `-padron`, `-errores-padron`, `-oferta`, `-errores-oferta`, `-salida` del quickstart: genera en `backend/testdata/generados/` la oferta válida, la oferta con errores (al menos uno de cada código de oferta), el padrón válido, el padrón con errores (al menos uno de cada código de padrón), la copia del padrón con las filas en otro orden, la copia con 3 diferencias sembradas (una solo en A, una solo en B, una nota distinta) y `esperado.json` con totales, errores exactos y diferencias; documentos de identidad inventados (R-16)
- [X] T050 [P] Crear archivos fijos de prueba en `backend/testdata/`: `oferta_tildes.csv` (mismo departamento con y sin tilde), `oferta_otro_proceso.csv`, `padron_columna_extra.csv` (columna adicional, RN-018), `no_es_excel.xlsx`, `bomba.xlsx` y `vacio.csv`
- [X] T051 [P] Implementar el cliente web en `frontend/src/api/cliente.ts`: `fetch` con `credentials: 'include'`, cabeceras `X-CSRF-Token`, `Idempotency-Key` generada por operación e `If-Match` con la versión vista, lectura del `Problema` y mensaje claro ante `429` con el tiempo de `Retry-After`; y `frontend/src/api/consultas.ts` con los ganchos de TanStack Query
- [X] T052 [P] Implementar la estructura de la web en `frontend/src/main.tsx`, `frontend/src/app/App.tsx` y `frontend/src/app/Layout.tsx`: rutas, guardia de sesión con `GET /me`, menú según el rol, enlace "Saltar al contenido" y textos en español
- [X] T053 [P] Crear componentes accesibles compartidos en `frontend/src/components/`: `Tabla.tsx` (encabezados con `scope`, paginación), `CampoTexto.tsx`, `SubirArchivo.tsx` (muestra nombre y tamaño, valida 20 MB antes de enviar), `MensajeProblema.tsx` (muestra el código y el detalle del `Problema` con `role="alert"`), `Dialogo.tsx` (confirmación con foco atrapado) y `Estado.tsx` (etiqueta de estado con texto, no solo color)

**Checkpoint**: base lista; las historias pueden empezar.

---

## Phase 3: User Story 1 - Crear y configurar un proceso SERUMS (Priority: P1) 🎯 MVP

**Goal**: el Administrador funcional crea el proceso y registra sus reglas versionadas, cada una con
su norma.

**Independent Test**: se crea el proceso 2026-II con las reglas del instructivo, se cambia una
regla con motivo y se comprueba la versión 2 con la 1 en el historial; un segundo 2026-II se
rechaza (quickstart, escenarios 1–3).

### Tests for User Story 1 ⚠️

- [X] T054 [P] [US1] Prueba de contrato en `backend/tests/contract/procesos_test.go` para `GET/POST /procesos`, `GET /procesos/{procesoId}`, `GET /procesos/{procesoId}/preparacion`, `GET /claves-regla`, `GET /hitos-cronograma`, `GET/PUT /procesos/{procesoId}/configuracion` y `GET /procesos/{procesoId}/configuracion/versiones`
- [X] T055 [P] [US1] Prueba unitaria de validación de la configuración en `backend/internal/proceso/configuracion_test.go`: cada `valor` se valida según `tipo_valor`; `peso_evaluacion + peso_promedio_ponderado = 1`; `nota_minima < nota_maxima`; `tiempo_turno_segundos` ≥ 10; `numero_llamados` e `intentos_por_turno` ≥ 1; `norma` obligatoria en cada regla (RN-003); `motivo` obligatorio desde la versión 2; cada hito con `inicio < fin`; "completa" = todas las claves obligatorias con norma, al menos una profesión admitida y todos los hitos (RN-002 a RN-006); la configuración del 2026-II con `peso_evaluacion = 0,70`, `peso_promedio_ponderado = 0,30` y `decimales_puntaje = 4` es válida (RN-004) y con `bonificaciones` vacía también (RN-005); `fases` solo admite `REMUNERADA` y `EQUIVALENTE` (RN-007)
- [X] T056 [P] [US1] Prueba de integración en `backend/tests/integration/proceso_test.go` con los escenarios 1–5 de la historia 1: proceso creado en `EN_PREPARACION`; cambio de `tiempo_turno_segundos` → versión 2 con autor, fecha y motivo y versión 1 consultable (RN-015); `GET /preparacion` indica qué regla o norma falta; segundo 2026-II → `409 PROCESO_DUPLICADO` (RN-001); con el proceso en `LISTO_PARA_CONVOCAR` (forzado por SQL) un cambio → `PROCESO_CONGELADO` auditado

### Implementation for User Story 1

- [X] T057 [US1] Crear la migración `backend/db/migrations/00006_configuracion.sql`: `configuracion_version` (`id`, `proceso_id`, `numero` único por proceso, `motivo`, `origen` `NORMAL`/`CORRECCION`/`RESTAURACION`, `reapertura_id` uuid nulo, `creado_por`, `creado_en`), `regla_proceso` (`configuracion_version_id`, `clave` FK a `clave_regla`, `valor` jsonb, `norma` texto no nulo) `hito_catalogo` (`codigo`, `nombre`, `etapa`, `orden`, `obligatorio`; sembrado desde `db/seed/hitos_cronograma.csv`, RN-048) y `hito_cronograma` (`configuracion_version_id`, `hito` FK a `hito_catalogo`, `inicio`, `fin`, `CHECK (inicio < fin)`)
- [X] T058 [US1] Escribir las consultas de proceso en `backend/internal/proceso/consultas.go` (crear, obtener, listar, versión vigente, historial)
- [X] T059 [US1] Implementar `backend/internal/proceso/configuracion.go`: `Validar(reglas, hitos)`, `GuardarVersion(ctx, tx, procesoID, entrada, motivo)` (crea la versión `numero+1`, nunca modifica una anterior) y `Completa(version) []Faltante` (hace pasar T055)
- [X] T060 [US1] Implementar `backend/internal/proceso/servicio.go`: `Crear` (RN-001, audita `PROCESO_CREAR`), `Obtener`, `Listar` y `Preparacion` (qué falta para marcar listo: configuración completa, oferta `APROBADA`, padrón `APROBADO`)
- [X] T061 [US1] Implementar los manejadores en `backend/internal/httpapi/procesos.go` para las rutas de T054, con `ExigirModificable` de T037 en `PUT /configuracion` y registro en `router.go`
- [X] T062 [P] [US1] Crear la lista y el alta de procesos en `frontend/src/features/procesos/ListaProcesos.tsx` y `frontend/src/features/procesos/CrearProceso.tsx`
- [X] T063 [P] [US1] Crear el formulario de configuración en `frontend/src/features/procesos/ConfiguracionForm.tsx`: un campo por clave de `GET /claves-regla` con su norma, profesiones admitidas, hitos del cronograma de `GET /hitos-cronograma` agrupados por etapa y motivo obligatorio desde la versión 2
- [X] T064 [P] [US1] Crear `frontend/src/features/procesos/HistorialConfiguracion.tsx` (versiones con autor, fecha y motivo) y `frontend/src/features/procesos/Preparacion.tsx` (lista de lo que falta)

**Checkpoint**: US1 funciona y se prueba sola.

---

## Phase 4: User Story 2 - Cargar la oferta de plazas (Priority: P1)

**Goal**: el Administrador funcional sube la oferta; el sistema valida cada fila y deja un borrador
o un reporte de errores.

**Independent Test**: se sube la oferta generada de 15 000 plazas y los totales coinciden con
`esperado.json`; la oferta con errores no incorpora nada y su reporte trae exactamente los errores
sembrados (quickstart, escenarios 4–5).

### Tests for User Story 2 ⚠️

- [X] T065 [P] [US2] Prueba de contrato en `backend/tests/contract/oferta_test.go` para `GET /plantillas/{tipo}` con `oferta`, `POST /procesos/{procesoId}/oferta/cargas`, `GET /procesos/{procesoId}/oferta`, `GET /procesos/{procesoId}/oferta/versiones`, `GET /procesos/{procesoId}/oferta/versiones/{versionId}/plazas` y `GET /cargas/{cargaId}/reporte`
- [X] T066 [P] [US2] Prueba unitaria de validación de filas en `backend/internal/oferta/validar_test.go`: un caso por código (`CAMPO_VACIO`, `INSTITUCION_DESCONOCIDA`, `ESTABLECIMIENTO_INEXISTENTE`, `UBICACION_INCOHERENTE`, `PROFESION_NO_ADMITIDA`, `MODALIDAD_INVALIDA`, `GRADO_INVALIDO`, `CANTIDAD_NO_POSITIVA`, `DUPLICADO` en ambas filas para el mismo `codigo_renipress`+`profesion`+`modalidad`, `PROCESO_DISTINTO`) según `contracts/plantilla-oferta.md`; `MODALIDAD_INVALIDA` para todo valor distinto de remunerada o equivalente (RN-007); una fila sin institución reconocida no es válida (RN-008) (RN-019, RN-021)
- [X] T067 [P] [US2] Prueba de integración en `backend/tests/integration/oferta_carga_test.go`: oferta válida → versión `BORRADOR` y totales por profesión, modalidad e institución iguales a `esperado.json` (SC-005); oferta con errores → ninguna `plaza` insertada, carga `CON_ERRORES` y reporte idéntico a `esperado.json` (RN-014, SC-004); `oferta_tildes.csv` sin duplicados (RN-020); nueva carga sobre un borrador → la anterior pasa a `REEMPLAZADA` y sigue en el historial (RN-015); `oferta_otro_proceso.csv` → `PROCESO_DISTINTO`; `no_es_excel.xlsx` y `bomba.xlsx` → carga `RECHAZADA`; un archivo de 25 MB → `413 ARCHIVO_DEMASIADO_GRANDE` y carga `RECHAZADA` en el registro con `contenido` nulo y su tamaño (RN-029)
- [X] T068 [P] [US2] Prueba de concurrencia y corte en `backend/tests/integration/oferta_concurrencia_test.go`: dos cargas simultáneas → una prospera y la otra recibe `409`; una carga cancelada a mitad (contexto cancelado) no deja filas y el borrador anterior queda intacto (RN-057)
- [X] T069 [P] [US2] Prueba de rendimiento en `backend/tests/integration/oferta_rendimiento_test.go`: 15 000 filas validadas e insertadas en menos de 1 minuto (SC-002; objetivo interno < 10 s), registrando el tiempo medido como evidencia

### Implementation for User Story 2

- [X] T070 [US2] Crear la migración `backend/db/migrations/00007_oferta.sql`: `oferta_version` (`id`, `proceso_id`, `numero` único por proceso y `ambito`, `ambito` `NACIONAL` o `institucion_id`, `estado` `BORRADOR`/`APROBADA`/`DEVUELTA`/`REEMPLAZADA`, `origen`, `reapertura_id` nulo, `carga_id` nulo, `creado_por`, `creado_en`, `aprobado_por`, `aprobado_en`, `resolucion`, `observaciones`), índice único parcial de una sola versión `NACIONAL` no `REEMPLAZADA` por proceso; `plaza` (`oferta_version_id`, `fila_origen`, `institucion_id`, `codigo_renipress`, `ubigeo`, `profesion_codigo`, `modalidad` `REMUNERADA`/`EQUIVALENTE`, `grado_dificultad`, `cantidad` `CHECK (cantidad > 0)`) con único (`oferta_version_id`, `codigo_renipress`, `profesion_codigo`, `modalidad`)
- [X] T071 [US2] Escribir las consultas de oferta en `backend/internal/oferta/consultas.go` (versión vigente, historial, plazas paginadas, totales agrupados, `COPY` de plazas)
- [X] T072 [US2] Implementar `backend/internal/oferta/validar.go`: valida todas las filas contra los catálogos normalizados y la configuración vigente y devuelve todos los errores, no solo el primero (hace pasar T066)
- [X] T073 [US2] Implementar `backend/internal/oferta/servicio.go` con `Cargar` en este orden (R-18): (1) control previo en una transacción corta: bloquear el proceso y aplicar `ExigirModificable(OFERTA)`; si rechaza, registrar la carga `RECHAZADA` con su motivo y `RegistrarRechazo` en una transacción propia y terminar; (2) lectura segura y validación fuera de toda transacción; (3) con errores, registrar la carga `CON_ERRORES` y su auditoría; (4) sin errores, en la transacción principal repetir el bloqueo, la versión y `ExigirModificable` (si ahora rechaza, revertir y volver al paso 1), registrar la carga `ACEPTADA`, insertar la versión `BORRADOR` y las plazas con `COPY`, pasar la versión anterior a `REEMPLAZADA` y auditar `OFERTA_CARGAR`
- [X] T074 [US2] Implementar `backend/internal/oferta/totales.go` (por profesión, modalidad e institución, FR-013)
- [X] T075 [US2] Implementar `backend/internal/httpapi/plantillas.go` (`GET /plantillas/{tipo}` genera la plantilla `.xlsx` con los encabezados de `contracts/plantilla-oferta.md` y `contracts/plantilla-padron.md`), `backend/internal/httpapi/oferta.go` y `GET /cargas/{cargaId}/reporte` en `backend/internal/httpapi/cargas.go`
- [X] T076 [P] [US2] Crear `frontend/src/features/oferta/CargarOferta.tsx` (descarga de plantilla, subida y resultado) y `frontend/src/features/oferta/ResultadoCarga.tsx` (válidas, errores por fila y descarga del reporte)
- [X] T077 [P] [US2] Crear `frontend/src/features/oferta/OfertaVigente.tsx` (estado, totales y tabla de plazas paginada) y `frontend/src/features/oferta/HistorialOferta.tsx`


### Revisión de requisitos 2026-11-21 (US2)

- [X] T169 [US2] Exigir en `backend/internal/oferta/validar.go` que la institución de la fila sea la dueña del establecimiento (`INSTITUCION_NO_CORRESPONDE`, RN-019), con su caso en `validar_test.go`

**Checkpoint**: US1 y US2 funcionan cada una por su cuenta.

---

## Phase 5: User Story 3 - Cargar el padrón de postulantes habilitados (Priority: P1)

**Goal**: dos administradores suben el padrón por separado, el sistema compara ambas cargas y el
Aprobador lo aprueba solo si coinciden; todo archivo queda registrado y el Auditor consulta sin
modificar.

**Independent Test**: dos administradores suben el padrón de 40 000 registros, el Aprobador lo
aprueba y los totales coinciden; dos cargas con una nota distinta no se pueden aprobar; el registro
de archivos muestra todas las cargas y las descargas quedan auditadas (quickstart, escenarios
9–19 y 38).

### Tests for User Story 3 ⚠️

- [X] T078 [P] [US3] Prueba de contrato en `backend/tests/contract/padron_test.go` para `POST /procesos/{procesoId}/padron/cargas`, `GET /procesos/{procesoId}/padron`, `GET .../padron/versiones`, `GET .../padron/versiones/{versionId}/comparacion`, `POST .../aprobar`, `POST .../rechazar`, `GET /procesos/{procesoId}/cargas`, `GET /cargas/{cargaId}/archivo` y `GET /procesos/{procesoId}/auditoria`; además comprueba que el contrato no tiene ninguna operación que modifique la `nota` (RN-012)
- [X] T079 [P] [US3] Prueba unitaria de validación en `backend/internal/padron/validar_test.go`: `DOCUMENTO_INVALIDO` (DNI distinto de 8 dígitos; CE fuera de 9 a 12 alfanuméricos), `CAMPO_VACIO` (sin `nombres` o sin ningún apellido), `PROFESION_NO_ADMITIDA`, `NOTA_FUERA_DE_RANGO` (fuera de [`nota_minima`, `nota_maxima`], más de 4 decimales), `VALOR_NO_BOOLEANO`, `DUPLICADO` en ambas filas para el mismo documento en la misma profesión y admitido en profesiones distintas, `PROCESO_DISTINTO`; `padron_columna_extra.csv` → `COLUMNAS_INCORRECTAS` (RN-018, RN-022, RN-023); `nacio_en_extranjero` se conserva en cada registro (`SI`, `S` y `1` → verdadero; `NO`, `N` y `0` → falso) y forma parte de la forma canónica, así que dos cargas que solo difieren en ese dato no coinciden (RN-013)
- [X] T080 [P] [US3] Prueba de integración de doble carga en `backend/tests/integration/padron_doble_carga_test.go` con los escenarios 1–9 de la historia 3: primera carga → `ESPERANDO_SEGUNDA_CARGA`; padrón con errores → `CON_ERRORES` y no cuenta como carga; `sha256_declarado` incorrecto → `RECHAZADA` con `HASH_NO_COINCIDE` (FR-022); el mismo administrador → `409 MISMA_PERSONA_DOBLE_CARGA` (RN-025); otra persona con la copia reordenada → `PENDIENTE_APROBACION` con `coinciden = true` (RN-026); con una versión pendiente, otra carga → `409 PADRON_EN_REVISION`; aprobar por un autor → `AUTOR_NO_PUEDE_APROBAR` (RN-027); aprobar con `coinciden = false` → `CARGAS_NO_COINCIDEN`; rechazar sin motivo → 422; rechazar con motivo → versión y ambas cargas `NO_APROBADO`/`NO_APROBADA` (RN-028); aprobar un padrón nuevo deja el anterior `REEMPLAZADO`; tras `MISMA_PERSONA_DOBLE_CARGA` y `PADRON_EN_REVISION` la carga queda `RECHAZADA` en el registro con su motivo y el rechazo en la auditoría, y en ningún caso queda una carga `ACEPTADA` que no pertenezca a una versión (R-18) (RN-053, RN-056)
- [X] T081 [P] [US3] Prueba de comparación en `backend/tests/integration/padron_comparacion_test.go`: con la copia de 3 diferencias, `comparacion_diferencia` tiene exactamente las diferencias de `esperado.json` (`SOLO_EN_A`, `SOLO_EN_B` y `VALORES_DISTINTOS` con `campos = [nota]`) y no se puede aprobar (SC-010)
- [X] T082 [P] [US3] Prueba del registro de archivos y descargas en `backend/tests/integration/registro_archivos_test.go`: todas las cargas (rechazadas, con errores, aceptadas, no aprobadas, aprobadas) aparecen con autor, fecha, huella y estado (RN-029, SC-011); matriz de descarga de RN-039 para los cuatro roles sobre archivos de oferta y de padrón; cada descarga, permitida o rechazada, queda en `auditoria` como `ARCHIVO_DESCARGAR` (RN-041, SC-014); la respuesta lleva `Content-Disposition: attachment`, `Content-Type: application/octet-stream` y `X-Content-Type-Options: nosniff`; el archivo descargado es idéntico al subido y su SHA-256 coincide con `sha256_archivo`, mientras que `carga.contenido` en la base no contiene ningún documento de identidad del archivo en claro (R-24)
- [X] T083 [P] [US3] Prueba del rol Auditor en `backend/tests/integration/auditor_test.go`: `auditor1` consulta procesos, cargas y auditoría; cargar, aprobar, rechazar, cerrar y reabrir → `403 SOLO_LECTURA` (RN-040); `GET /procesos/{procesoId}/auditoria` devuelve todas las acciones, incluidas las rechazadas, y `cadena_integra = true` (FR-064)
- [X] T084 [P] [US3] Prueba de rendimiento en `backend/tests/integration/padron_rendimiento_test.go`: 40 000 registros validados e insertados en menos de 2 minutos por carga (SC-003; objetivo interno < 10 s) y comparación de las dos copias en menos de 5 s, registrando los tiempos medidos

### Implementation for User Story 3

- [X] T085 [US3] Crear la migración `backend/db/migrations/00008_padron.sql`: `padron_version` (`id`, `proceso_id`, `numero` único por proceso, `estado` `ESPERANDO_SEGUNDA_CARGA`/`PENDIENTE_APROBACION`/`APROBADO`/`NO_APROBADO`/`REEMPLAZADO`, `origen`, `reapertura_id` nulo, `carga_a_id`, `carga_b_id` nulo, `coinciden` nulo, `decidido_por`, `decidido_en`, `motivo_rechazo`) con índice único parcial de una sola versión en `ESPERANDO_SEGUNDA_CARGA` o `PENDIENTE_APROBACION` por proceso y `CHECK (estado <> 'APROBADO' OR origen = 'RESTAURACION' OR (carga_b_id IS NOT NULL AND coinciden))`; `postulante_habilitado` (`carga_id`, `fila_origen`, `tipo_documento` `DNI`/`CE`, `numero_documento`, `apellido_paterno`, `apellido_materno`, `nombres`, `profesion_codigo`, `nota` numeric(6,4), `nacio_en_extranjero` boolean no nulo) con único (`carga_id`, `numero_documento`, `profesion_codigo`) y sin columnas de salud ni discapacidad; `comparacion_diferencia` (`padron_version_id`, `numero_documento`, `profesion_codigo`, `tipo` `SOLO_EN_A`/`SOLO_EN_B`/`VALORES_DISTINTOS`, `campos`)
- [X] T086 [US3] Escribir las consultas de padrón en `backend/internal/padron/consultas.go`, incluida la consulta `FULL OUTER JOIN` por (`numero_documento`, `profesion_codigo`) entre las cargas A y B que indica qué campos difieren
- [X] T087 [US3] Implementar `backend/internal/padron/validar.go` (hace pasar T079)
- [X] T088 [US3] Implementar `backend/internal/padron/servicio.go` con `Cargar` en el mismo orden que T073 (R-18): (1) control previo en una transacción corta: bloquear el proceso, `ExigirModificable(PADRON)`, `PADRON_EN_REVISION` y `MISMA_PERSONA_DOBLE_CARGA`; si rechaza, registrar la carga `RECHAZADA` y `RegistrarRechazo` en una transacción propia; (2) lectura segura, `sha256_declarado` (`RECHAZADA` con `HASH_NO_COINCIDE`) y validación fuera de toda transacción; (3) con errores, carga `CON_ERRORES`; (4) sin errores, en la transacción principal repetir los controles, registrar la carga `ACEPTADA`, insertar los registros con `COPY` y crear la versión (primera carga) o completar `carga_b_id` (segunda carga de otro autor) y llamar a la comparación; audita `PADRON_CARGAR` (RN-053)
- [X] T089 [US3] Implementar `backend/internal/padron/comparar.go`: compara primero la huella canónica de cada carga con `CanonicoPadron`; si difieren, ejecuta la consulta de diferencias y guarda `comparacion_diferencia`; fija `coinciden` y pasa la versión a `PENDIENTE_APROBACION` (R-17)
- [X] T090 [US3] Implementar `backend/internal/padron/decision.go`: `Aprobar` exige `coinciden = true` y un Aprobador que no sea autor de A ni de B, pasa las cargas a `APROBADA` y la versión aprobada anterior a `REEMPLAZADO`; `Rechazar` exige motivo y deja versión y cargas no aprobadas; ambas auditan (hace pasar T080, T081)
- [X] T091 [US3] Implementar `backend/internal/carga/consulta.go`: `ListarCargas(proceso, filtros)` y `DescargarArchivo(usuario, cargaID)` con la matriz de RN-039, descifrado con `plataforma.Descifrar` y auditoría `ARCHIVO_DESCARGAR` en la misma transacción que la lectura (un intento rechazado se audita con `RegistrarRechazo`)
- [X] T092 [US3] Implementar `backend/internal/auditoria/consulta.go`: consulta paginada por proceso, con filtros por acción, usuario y resultado, y el indicador `cadena_integra` de `VerificarCadena`
- [X] T093 [US3] Implementar los manejadores en `backend/internal/httpapi/padron.go`, `GET /procesos/{procesoId}/cargas` y `GET /cargas/{cargaId}/archivo` en `backend/internal/httpapi/cargas.go` (cabeceras de T082) y `backend/internal/httpapi/auditoria.go` (hace pasar T078, T082, T083)
- [X] T094 [P] [US3] Crear `frontend/src/features/padron/CargarPadron.tsx` (subida con `sha256_declarado` opcional e indicación de si es la primera o la segunda carga) y `frontend/src/features/padron/EstadoPadron.tsx` (estado y totales por profesión)
- [X] T095 [P] [US3] Crear `frontend/src/features/padron/ComparacionPadron.tsx` (cada diferencia con el valor de la carga A y de la B) y `frontend/src/features/padron/DecisionPadron.tsx` (aprobar deshabilitado si no coinciden; rechazar con motivo obligatorio)
- [X] T096 [P] [US3] Crear `frontend/src/features/cargas/RegistroArchivos.tsx`: tabla con tipo, autor, fecha, huella y estado; botón de descarga solo para los roles de RN-039
- [X] T097 [P] [US3] Crear `frontend/src/features/auditoria/ConsultaAuditoria.tsx`: filtros, tabla paginada e indicador de cadena íntegra


### Revisión de requisitos 2026-11-21 (US3)

- [X] T170 [US3] Añadir a la prueba de validación del padrón y a `padron/validar.go` el error `PERSONA_INCONSISTENTE` en todas las filas de un documento con nombres o `nacio_en_extranjero` distintos entre profesiones (RN-049, FR-081)
- [X] T171 [US3] Añadir a la prueba de comparación los casos de RN-026: nota `14.25` frente a `14,2500` coincide; `Quispe` frente a `QUISPE` no coincide

**Checkpoint**: US1, US2 y US3 funcionan; el MVP de carga (oferta y padrón) está completo.

---

## Phase 6: User Story 4 - Aprobar la oferta de plazas (Priority: P2)

**Goal**: el Aprobador DIGEP aprueba la oferta con el número de resolución o la devuelve con
observaciones; quien la cargó no puede aprobarla.

**Independent Test**: `admin1` carga, `admin1` no puede aprobar, `aprobador1` devuelve y luego
aprueba la versión nueva (quickstart, escenarios 6–8).

### Tests for User Story 4 ⚠️

- [X] T098 [P] [US4] Prueba de contrato en `backend/tests/contract/oferta_aprobacion_test.go` para `POST .../oferta/versiones/{versionId}/aprobar` y `POST .../oferta/versiones/{versionId}/devolver`
- [X] T099 [P] [US4] Prueba de integración en `backend/tests/integration/oferta_aprobacion_test.go`: aprobar con `resolucion` → `APROBADA` y sin edición posible (RN-009); aprobar sin `resolucion` → 422; el autor intenta aprobar → `403 AUTOR_NO_PUEDE_APROBAR` auditado en el 100 % de los intentos (RN-010, SC-006); devolver sin observaciones → 422; devolver con observaciones → `DEVUELTA` visible para el autor; aprobar una versión `REEMPLAZADA` → `409`; una carga nueva sobre una oferta `APROBADA` en preparación crea otra versión y ambas quedan en el historial

### Implementation for User Story 4

- [X] T100 [US4] Implementar `backend/internal/oferta/aprobacion.go`: `Aprobar(versionID, resolucion)` (bloquea el proceso, exige versión `NACIONAL` vigente en `BORRADOR` y `aprobado_por ≠ creado_por`, pasa la carga a `APROBADA`) y `Devolver(versionID, observaciones)`; al reemplazar una versión cuya carga seguía `ACEPTADA`, la pasa a `NO_APROBADA` con motivo "reemplazada"; ambos auditan (hace pasar T099)
- [X] T101 [US4] Añadir los manejadores de aprobar y devolver en `backend/internal/httpapi/oferta.go`
- [X] T102 [P] [US4] Crear `frontend/src/features/oferta/RevisarOferta.tsx`: totales y detalle, aprobar con número de resolución, devolver con observaciones, y mensaje claro si la versión fue reemplazada

**Checkpoint**: la oferta completa su ciclo de carga y aprobación.

---

## Phase 7: User Story 5 - Cerrar la preparación del proceso (Priority: P2)

**Goal**: con configuración completa, oferta aprobada y padrón aprobado, el proceso pasa a "Listo
para convocar" y los tres elementos quedan congelados con su huella.

**Independent Test**: se cierra un proceso completo, se recalculan las huellas y coinciden; toda
carga posterior se rechaza y se audita (quickstart, escenarios 20 y 23).

### Tests for User Story 5 ⚠️

- [X] T103 [P] [US5] Prueba de contrato en `backend/tests/contract/cierre_test.go` para `POST /procesos/{procesoId}/listo-para-convocar`, `GET /procesos/{procesoId}/huellas` y `POST /procesos/{procesoId}/huellas/verificar`
- [X] T104 [P] [US5] Prueba de integración en `backend/tests/integration/cierre_test.go`: sin alguno de los tres elementos → `422` con la lista de faltantes (RN-016); cierre completo → `LISTO_PARA_CONVOCAR` y tres filas `huella` con `cierre = 1`, `algoritmo = SHA-256` y `snapshot` (RN-017); verificar recalcula y coincide en el 100 % de los casos (SC-008); después del cierre, cambiar la configuración, cargar oferta o cargar padrón → `PROCESO_CONGELADO` auditado en el 100 % de los intentos, y cada carga intentada queda `RECHAZADA` en el registro (SC-007, R-18); el `snapshot` guardado está cifrado y, descifrado y descomprimido, da la misma huella (R-24)

### Implementation for User Story 5

- [X] T105 [US5] Crear la migración `backend/db/migrations/00009_huella.sql`: `huella` (`proceso_id`, `cierre`, `elemento` `CONFIGURACION`/`OFERTA`/`PADRON`, `version_id`, `algoritmo`, `valor` hex, `snapshot` bytea con la forma canónica comprimida en gzip y cifrada, `reapertura_id` nulo, `incidente_id` uuid nulo, `calculada_en`, `calculada_por`), PK (`proceso_id`, `cierre`, `elemento`) y disparador de solo inserción
- [X] T106 [US5] Implementar `backend/internal/proceso/cierre.go`: `MarcarListo` en una transacción → bloquea el proceso, comprueba `Preparacion` sin faltantes, calcula las tres huellas con `canonico.go` (padrón: registros de la carga A de la versión `APROBADO`), guarda cada huella con su `snapshot` comprimido y cifrado con `plataforma.Cifrar` (R-24), cambia el estado a `LISTO_PARA_CONVOCAR` y audita `PROCESO_MARCAR_LISTO`; deja un punto de extensión `despuesDeCerrar(tx, cierre)` que US8 usa para publicar
- [X] T107 [US5] Implementar `backend/internal/proceso/huella.go`: `Recalcular(proceso)` y `CompararConGuardadas(proceso)` que devuelven, por elemento, la huella guardada, la recalculada y si coinciden (hace pasar T104)
- [X] T108 [US5] Implementar los manejadores en `backend/internal/httpapi/cierre.go` (`listo-para-convocar`, `huellas`, `huellas/verificar` en su forma básica)
- [X] T109 [P] [US5] Añadir a `frontend/src/features/procesos/Preparacion.tsx` el botón "Marcar listo para convocar" con diálogo de confirmación, y crear `frontend/src/features/procesos/Huellas.tsx` (huellas por cierre y botón "Verificar huellas")


### Revisión de requisitos 2026-11-21 (US5)

- [X] T172 [US5] Ampliar la preparación y el cierre (`proceso.Preparacion` y `proceso/cierre.go`) para exigir que la oferta y el padrón aprobados cumplan la configuración vigente (profesiones admitidas, fases y rango de notas) y responder `INCOHERENTE_CON_CONFIGURACION` con lo que no cumple (RN-016), con su prueba de integración

**Checkpoint**: el proceso se prepara y se congela de principio a fin.

---

## Phase 8: User Story 8 - Publicar las huellas y responder a una alteración (Priority: P2)

**Goal**: cada cierre publica una fila firmada y encadenada en la página pública; el sistema
verifica las huellas cada 15 minutos y antes de cada paso de no retorno; una alteración bloquea el
proceso, abre un incidente y se resuelve por restauración o por resolución.

**Independent Test**: se cierra un proceso, se altera una nota por SQL y se ejecuta la
verificación; el proceso queda en "Integridad comprometida", se restaura desde el snapshot y la
página pública muestra el cierre, el incidente y su resolución (quickstart, escenarios 21–22 y
32–35).

### Tests for User Story 8 ⚠️

- [X] T110 [P] [US8] Prueba unitaria de la fila pública en `backend/internal/publicacion/fila_test.go`: JSON canónico según RFC 8785 (claves ordenadas, sin espacios, UTF-8 sin escapar caracteres no ASCII); `hash` = SHA-256 del JSON sin `hash` ni `firma`; `hash_anterior` de la secuencia 1 es `null`; la firma Ed25519 se verifica con la clave pública y falla si se altera una huella; la fila solo contiene los campos de `contracts/pagina-publica-huellas.md` (RN-042, RN-043)
- [X] T111 [P] [US8] Prueba de integración de la publicación en `backend/tests/integration/publicacion_test.go`: el cierre inserta la fila `CIERRE` en `publicacion` en la misma transacción; con un destino falso que falla, el cierre se completa igual y el enviador reintenta hasta registrar un envío `OK` (principio II); el archivo `procesos/2026-II.json` publicado no contiene ningún documento de identidad, nombre ni huella por registro; las filas solo crecen y la cadena de `hash_anterior` cuadra
- [X] T112 [P] [US8] Prueba de integración de incidentes en `backend/tests/integration/incidente_test.go`: tras alterar una `nota` por SQL, `VerificarAntesDe(ctx, procesoID, "ABRIR_INSCRIPCION")` devuelve error y en una sola transacción el proceso pasa a `INTEGRIDAD_COMPROMETIDA` con `estado_previo`, se crea el `incidente` con evidencia, se crean avisos para `aprobador_digep` y `auditor` y se encola la fila `INCIDENTE` (RN-044, RN-045, SC-015); cualquier cambio → `409 INTEGRIDAD_COMPROMETIDA`; restaurar desde el snapshot → versiones nuevas con `origen = RESTAURACION`, padrón restaurado `APROBADO` sobre una carga técnica (`origen = RESTAURACION`, autor `sistema`, `incidente_id`), cierre nuevo de `huella` con los mismos valores publicados apuntando a las versiones restauradas y con `incidente_id`, incidente `RESTAURADO`, proceso en su estado previo, la siguiente verificación compara contra las versiones restauradas y coincide, la versión alterada sigue intacta como evidencia y no se publica ninguna fila hasta registrar la resolución (RN-046); con el snapshot también alterado, restaura desde el archivo original de la carga aprobada (`fuente_restauracion = ARCHIVO_ORIGINAL`); sin ninguna fuente válida → `ESPERANDO_RESOLUCION`; registrar la resolución → `RESUELTO` y fila `INCIDENTE_RESUELTO`
- [X] T113 [P] [US8] Prueba unitaria de la restauración con adjudicaciones en `backend/internal/integridad/restaurar_test.go` usando un doble de la interfaz `Adjudicaciones` que responde "sí hay": restaurar → `409 HAY_ADJUDICACIONES`; el `informe_impacto` lista los registros alterados y las adjudicaciones que dependen de ellos; el incidente queda `ESPERANDO_RESOLUCION` (RN-047, FR-077)
- [X] T114 [P] [US8] Prueba del verificador periódico en `backend/tests/integration/verificador_periodico_test.go`: con un intervalo de prueba de 1 s detecta la alteración sin ningún paso de no retorno (SC-016); con dos instancias, solo la que obtiene `pg_try_advisory_lock` verifica; si la copia pública no responde se registra una advertencia técnica y no un incidente
- [X] T115 [P] [US8] Prueba de contrato en `backend/tests/contract/integridad_test.go` para `GET /procesos/{procesoId}/publicaciones`, `POST /procesos/{procesoId}/huellas/verificar` (con `incidente_id` y `resultados[].publicada`), `GET /procesos/{procesoId}/incidentes`, `GET /incidentes/{incidenteId}`, `POST /incidentes/{incidenteId}/restaurar`, `POST /incidentes/{incidenteId}/resolver` y `GET /avisos`

### Implementation for User Story 8

- [X] T116 [P] [US8] Implementar `backend/cmd/claves-publicacion/main.go`: genera un par Ed25519 y escribe `clave-privada.pem` (PKCS#8) y `clave-publica.pem` (SPKI) en la carpeta de `-salida`; nunca dentro del repositorio versionado
- [X] T117 [US8] Crear la migración `backend/db/migrations/00010_publicacion_incidente.sql`: `publicacion` (PK `proceso_id`+`secuencia`, `tipo` `CIERRE`/`CORRECCION`/`INCIDENTE`/`INCIDENTE_RESUELTO`, `contenido` jsonb, `hash_anterior`, `hash`, `firma`, `creada_en`; solo inserción), `publicacion_envio` (`proceso_id`, `secuencia`, `intento`, `resultado` `OK`/`ERROR`, `commit_sha`, `detalle`, `ocurrido_en`), `incidente` (campos de `data-model.md`, `evidencia` cifrada, `estado` `ABIERTO`/`RESTAURADO`/`ESPERANDO_RESOLUCION`/`RESUELTO`, `fuente_restauracion` `SNAPSHOT`/`ARCHIVO_ORIGINAL`/nulo), `aviso` y `aviso_lectura`
- [X] T118 [US8] Implementar `backend/internal/publicacion/fila.go`: arma la fila, el JSON canónico RFC 8785, `hash`, `hash_anterior` y la firma con `crypto/ed25519` (hace pasar T110)
- [X] T119 [US8] Implementar `backend/internal/publicacion/outbox.go`: `Encolar(ctx, tx, procesoID, tipo, huellas, resolucion, descripcion)` asigna la siguiente secuencia del proceso y firma la fila dentro de la transacción del llamador
- [X] T120 [US8] Implementar `backend/internal/publicacion/destino.go`: interfaz `Destino` con `DirectorioLocal` (escribe `procesos/<anio>-<periodo>.json` y `clave-publica.pem` en `PUBLICACION_DIR_LOCAL` y hace un commit en ese repositorio Git local) y `GitHub` (API de contenidos con un token limitado al repositorio público; devuelve el `commit_sha`). En el primer envío, y cada vez que cambie la plantilla, ambos destinos copian también `index.html`, `app.js`, `_headers` y `verificar.sh` de `pagina-publica/`, para que el sitio publicado esté completo
- [X] T121 [US8] Implementar `backend/internal/publicacion/enviador.go`: proceso en segundo plano que envía en orden de secuencia las filas sin envío `OK`, con reintentos y espera creciente, y registra cada intento en `publicacion_envio`; arrancarlo en `backend/cmd/api/main.go` (hace pasar T111) (RN-055)
- [X] T122 [US8] Conectar `publicacion.Encolar` con el punto de extensión de `backend/internal/proceso/cierre.go` para la fila `CIERRE`
- [X] T123 [US8] Implementar `backend/internal/integridad/adjudicaciones.go`: interfaz `Adjudicaciones` (`HayAdjudicaciones(ctx, procesoID) (bool, error)` y `DependientesDe(ctx, procesoID, registros) ([]Adjudicacion, error)`) y la implementación `SinAdjudicaciones` que la 001 usa hasta que la 005 la reemplace
- [X] T124 [US8] Implementar `backend/internal/integridad/verificador.go`: `Verificar(ctx, procesoID, origen)` recalcula las huellas, las compara con las de la base y con la última fila publicada y, si alguna no coincide, llama a `AbrirIncidente`
- [X] T125 [US8] Implementar `backend/internal/integridad/incidente.go`: `AbrirIncidente` en una transacción → guarda `estado_previo`, pasa el proceso a `INTEGRIDAD_COMPROMETIDA`, crea el `incidente` con la evidencia comprimida y cifrada con `plataforma.Cifrar` (R-24) y, si hay adjudicaciones, el `informe_impacto`; audita `INCIDENTE_DETECTAR` con el usuario `sistema`, crea los dos avisos y encola la fila `INCIDENTE` (hace pasar T112)
- [X] T126 [US8] Implementar `backend/internal/integridad/paso.go`: función exportada `VerificarAntesDe(ctx, procesoID, paso string) error` con la documentación del contrato que deben cumplir 003 (abrir la inscripción), 004 (publicar el orden de mérito) y 005 (abrir cada sesión de adjudicación) (RN-044, FR-072)
- [X] T127 [US8] Implementar `backend/internal/integridad/periodico.go`: cada `VERIFICACION_INTERVALO` (15 min) intenta `pg_try_advisory_lock`; si lo obtiene, verifica todo proceso congelado; arrancarlo en `backend/cmd/api/main.go` (hace pasar T114)
- [X] T128 [US8] Ampliar `ExigirModificable` en `backend/internal/proceso/estado.go`: en `INTEGRIDAD_COMPROMETIDA` rechaza todo con `409 INTEGRIDAD_COMPROMETIDA`, salvo restaurar y registrar la resolución del incidente
- [X] T129 [US8] Implementar `backend/internal/integridad/restaurar.go`: si `Adjudicaciones` dice que hay → `409 HAY_ADJUDICACIONES`; si no, descifra y busca la primera fuente cuya forma canónica dé la huella publicada (snapshot, luego archivo original de la carga aprobada procesado de nuevo). Con una fuente válida, en una sola transacción: (1) por cada elemento alterado crea una versión nueva con `origen = RESTAURACION` (oferta con `carga_id` nulo; padrón sobre una carga técnica `origen = RESTAURACION`, autor `sistema`, `incidente_id`, insertada como `APROBADA`, con sus registros y `decidido_por` = Aprobador que ordenó restaurar); (2) inserta el cierre n+1 de `huella` con los mismos valores publicados, apuntando a las versiones restauradas y con `incidente_id`; (3) devuelve el proceso a `estado_previo`; (4) deja el incidente `RESTAURADO` con su `fuente_restauracion`; audita `INCIDENTE_RESTAURAR`. Sin fuente válida → `ESPERANDO_RESOLUCION` (hace pasar T112, T113)
- [X] T130 [US8] Implementar `backend/internal/integridad/resolver.go`: registra `resolucion_numero`, `resuelto_por` y `resuelto_en`, pasa el incidente a `RESUELTO`, devuelve el proceso a `estado_previo` si seguía comprometido y encola la fila `INCIDENTE_RESUELTO`
- [X] T131 [US8] Implementar los manejadores en `backend/internal/httpapi/integridad.go` (`publicaciones`, `incidentes`, `restaurar`, `resolver`, `avisos`) y cambiar `POST /huellas/verificar` para que use `integridad.Verificar` con origen `MANUAL` y devuelva `incidente_id`; si se abre un incidente, el cambio de estado y el incidente los registra el usuario `sistema`, y la auditoría guarda en `detalle` quién pidió la verificación (también un Auditor) (hace pasar T115); incluye `POST /avisos/{avisoId}/leer` (FR-074)
- [X] T132 [P] [US8] Crear la plantilla del sitio público en `pagina-publica/index.html` y `pagina-publica/app.js` (sin scripts en línea, para cumplir la CSP): lista los procesos, sus filas y los avisos de incidente con su resolución; sin formularios ni llamadas a la API
- [X] T133 [P] [US8] Crear `pagina-publica/_headers` con HSTS, `Content-Security-Policy: default-src 'self'; frame-ancestors 'none'` y `X-Content-Type-Options: nosniff`, y `pagina-publica/verificar.sh` que comprueba con OpenSSL el encadenado y la firma de todas las filas de un proceso, según `contracts/pagina-publica-huellas.md`
- [X] T134 [P] [US8] Crear `frontend/src/features/integridad/Incidentes.tsx` y `frontend/src/features/integridad/DetalleIncidente.tsx` (elementos alterados, evidencia, informe de impacto, botones restaurar y registrar resolución según el rol)
- [X] T135 [P] [US8] Crear `frontend/src/features/integridad/BandejaAvisos.tsx`, mostrada al iniciar sesión cuando hay avisos sin leer para `aprobador_digep` o `auditor`; incluye `POST /avisos/{avisoId}/leer` (FR-074)


### Revisión de requisitos 2026-11-21 (US8)

- [X] T173 [US8] Durante `EN_CORRECCION`, verificar contra lo publicado solo los elementos no desbloqueados (RN-052), con su prueba en `backend/tests/integration/verificacion_test.go`
- [X] T174 [US8] Registrar en el incidente y en la auditoría cada restauración con la versión restaurada y quién la ordenó (FR-080), con su prueba

**Checkpoint**: lo congelado queda protegido por una referencia pública y verificable.

---

## Phase 8b: Correcciones del análisis de consistencia (2026-12-05)

**Goal**: cerrar los hallazgos D1 (RNF-10) y D2 (RNF-22) de `/speckit-analyze` antes de la
historia 7, que agrega la descarga del documento de la resolución.

- [X] T178 [P] Añadir el servicio `clamav/clamav` (puerto 3310) a `deploy/docker-compose.dev.yml`, la variable `CLAMAV_DIRECCION` a `backend/.env.example` y `plataforma.Config`, ; la cadena de prueba EICAR se arma en memoria (`antivirus.EICAR()`) y no se guarda en el repositorio, porque el antivirus del equipo la pondría en cuarentena
- [X] T179 Prueba y paquete `backend/internal/antivirus`: `Analizar(ctx, contenido) (Resultado, error)` con el protocolo INSTREAM de `clamd`; la prueba usa la cadena EICAR (infectado), un archivo limpio y un `clamd` que no responde (error, no infectado) (FR-083)
- [X] T180 Migración `00011_antivirus.sql` (`carga.analisis_antivirus`) y análisis al subir la oferta y el padrón: infectado → `RECHAZADA` con `ARCHIVO_INFECTADO`; sin respuesta → `PENDIENTE`; `GET /cargas/{cargaId}/archivo` solo entrega `LIMPIO` (`409 ARCHIVO_SIN_ANALIZAR`), con su prueba de integración y de contrato (FR-083, RNF-10)
- [X] T181 Tarea periódica que vuelve a analizar las cargas `PENDIENTE` y las pasa a `LIMPIO` o `INFECTADO`, arrancada en `backend/cmd/api/main.go`, con su prueba
- [X] T182 Cierre por inactividad: migración con `sesion.ultimo_uso`, el middleware lo renueva en cada petición y, si pasaron más de 15 minutos, borra la sesión y responde `401 SESION_EXPIRADA`; la web vuelve a la pantalla de inicio de sesión; con su prueba (RNF-22)
- [X] T183 Añadir a T143 (documento de la resolución) el mismo análisis antivirus antes de permitir su descarga, y los escenarios 39 y 40 de `quickstart.md` a la prueba de extremo a extremo de T161

---

## Phase 9: User Story 7 - Corregir un proceso congelado mediante resolución (Priority: P2)

**Goal**: un proceso congelado solo se corrige con una resolución de la DIGEP con alcance detallado;
el sistema desbloquea solo lo que nombra y no deja cerrar si los cambios no coinciden exactamente
con el alcance.

**Independent Test**: se registra una resolución que modifica la nota de un postulante, se reabre,
se intenta cerrar con un cambio de más (rechazado) y luego con el cambio exacto (aceptado), con
huellas nuevas ligadas a la resolución y una fila `CORRECCION` publicada (quickstart, escenarios
24–31).

### Tests for User Story 7 ⚠️

- [X] T136 [P] [US7] Prueba unitaria del alcance en `backend/internal/correccion/alcance_test.go`: claves válidas por elemento (`regla:<clave>` o `hito:<hito>`; `<codigo_renipress>|<profesion_codigo>|<modalidad>`; `<numero_documento>|<profesion_codigo>`); acción `AGREGAR`/`MODIFICAR`/`RETIRAR`; sin duplicados por (`elemento`, `clave`); al menos un cambio (RN-036)
- [X] T137 [P] [US7] Prueba unitaria de la comparación al cerrar en `backend/internal/correccion/diferencias_test.go`: entre una versión congelada y una corregida produce `{elemento, clave, accion, campos, valor_anterior, valor_nuevo}`; si el conjunto es igual al alcance → sin error; con un cambio de más → `CAMBIO_FUERA_DE_ALCANCE`; con uno de menos → `CAMBIO_DECLARADO_FALTANTE`; ambos con el informe (RN-037)
- [X] T138 [P] [US7] Prueba de integración en `backend/tests/integration/correccion_test.go` con los escenarios 1–11 de la historia 7: reabrir sin resolución → rechazo (RN-030); el solicitante intenta confirmar → `SOLICITANTE_NO_PUEDE_CONFIRMAR` (RN-031); confirmar → `EN_CORRECCION` y solo el padrón admite cargas; cargar oferta → `ELEMENTO_NO_AUTORIZADO` auditado (RN-032); cierre con un cambio de más → `422 CAMBIO_FUERA_DE_ALCANCE`; cierre con un cambio declarado que falta → `422 CAMBIO_DECLARADO_FALTANTE` (SC-013); cierre exacto → huellas `cierre = 2` con `reapertura_id`, las de `cierre = 1` siguen consultables, `informe_cambio` guardado con `en_alcance = true` y fila `CORRECCION` encolada (RN-035); reusar la resolución → `RESOLUCION_YA_USADA` (RN-034); modificar documento o alcance tras confirmar → `RESOLUCION_INMUTABLE` (RN-038); solicitar reapertura en un estado distinto de `LISTO_PARA_CONVOCAR` → rechazo (RN-033); los tres rechazos de SC-012 quedan auditados
- [X] T139 [P] [US7] Prueba de enmascaramiento en `backend/tests/integration/informe_cambios_test.go`: en `GET /reaperturas/{reaperturaId}/informe-cambios` el Administrador funcional ve el documento del postulante enmascarado y el Aprobador y el Auditor lo ven completo
- [X] T140 [P] [US7] Prueba de contrato en `backend/tests/contract/correccion_test.go` para `GET/POST /procesos/{procesoId}/resoluciones` (multipart con `datos` y `documento`), `GET/PUT /resoluciones/{resolucionId}`, `GET /resoluciones/{resolucionId}/documento`, `GET/POST /procesos/{procesoId}/reaperturas`, `POST /reaperturas/{reaperturaId}/confirmar`, `POST /reaperturas/{reaperturaId}/rechazar` y `GET /reaperturas/{reaperturaId}/informe-cambios`

### Implementation for User Story 7

- [X] T141 [US7] Crear la migración `backend/db/migrations/00011_correccion.sql`: `resolucion` (`numero` único en el sistema, `fecha`, `tipo` `RECTIFICACION`/`MODIFICACION`, `motivo`, `documento` bytea, `documento_nombre`, `documento_sha256`, `registrada_por`, `registrada_en`), `resolucion_cambio` (`resolucion_id`, `elemento`, `clave`, `accion`; único (`resolucion_id`, `elemento`, `clave`)), `reapertura` (`estado` `SOLICITADA`/`CONFIRMADA`/`RECHAZADA`/`CERRADA`, `solicitada_por`, `solicitada_en`, `decidida_por`, `decidida_en`, `motivo_rechazo`, `cerrada_en`; `CHECK (decidida_por <> solicitada_por)`; índice único parcial de una reapertura no `RECHAZADA` por resolución), `informe_cambio` (`reapertura_id`, `elemento`, `clave`, `accion`, `campos`, `valor_anterior` jsonb, `valor_nuevo` jsonb, `en_alcance`); disparador que impide modificar `resolucion` y `resolucion_cambio` cuando la resolución tiene una reapertura `CONFIRMADA` o `CERRADA`; claves foráneas de `reapertura_id` en `configuracion_version`, `oferta_version`, `padron_version`, `carga` y `huella`
- [X] T142 [US7] Escribir las consultas de corrección en `backend/internal/correccion/consultas.go`
- [X] T143 [US7] Implementar `backend/internal/correccion/alcance.go` (hace pasar T136) y `backend/internal/correccion/resolucion.go`: `Registrar` valida que el documento sea PDF por su firma `%PDF-` y de hasta 10 MB, calcula `documento_sha256` sobre el PDF en claro, guarda el documento cifrado con `plataforma.Cifrar` (R-24) y guarda el alcance; `Actualizar` solo mientras no haya reapertura confirmada (RN-038); `Documento` se descifra, se descarga con las cabeceras de T082 y se audita
- [X] T144 [US7] Implementar `backend/internal/correccion/reapertura.go`: `Solicitar` (solo desde `LISTO_PARA_CONVOCAR`; `RESOLUCION_YA_USADA` si ya tiene una reapertura no rechazada), `Confirmar` (Aprobador distinto del solicitante; llama a `integridad.VerificarAntesDe(ctx, id, "CONFIRMAR_REAPERTURA")`; pasa el proceso a `EN_CORRECCION`) y `Rechazar` (motivo obligatorio); todos auditan
- [X] T145 [US7] Ampliar `ExigirModificable` en `backend/internal/proceso/estado.go`: en `EN_CORRECCION` solo admite los elementos con al menos un cambio en el alcance de la reapertura `CONFIRMADA` y rechaza el resto con `ELEMENTO_NO_AUTORIZADO`; las versiones y cargas creadas en corrección guardan `origen = CORRECCION` y `reapertura_id` (en `proceso/configuracion.go`, `oferta/servicio.go` y `padron/servicio.go`)
- [X] T146 [US7] Implementar `backend/internal/correccion/diferencias.go`: compara, con las claves del alcance, la versión congelada (del último cierre) y la vigente de cada elemento, y coteja el resultado con `resolucion_cambio` (hace pasar T137)
- [X] T147 [US7] Ampliar `backend/internal/proceso/cierre.go` para el cierre desde `EN_CORRECCION`: llama a `integridad.VerificarAntesDe(ctx, id, "RECERRAR")`, exige diferencias = alcance, guarda `informe_cambio`, calcula las huellas del cierre `n+1` con `reapertura_id`, pasa la reapertura a `CERRADA` y encola la fila `CORRECCION` con el número de la resolución (hace pasar T138)
- [X] T148 [US7] Implementar `backend/internal/correccion/informe.go`: vista previa del informe antes de cerrar y consulta del informe guardado, con el documento del postulante enmascarado para el Administrador funcional (hace pasar T139)
- [X] T149 [US7] Implementar los manejadores en `backend/internal/httpapi/correccion.go` (hace pasar T140)
- [X] T150 [P] [US7] Crear `frontend/src/features/correccion/RegistrarResolucion.tsx`: datos de la resolución, documento PDF y editor del alcance (elemento, clave guiada por elemento y acción)
- [X] T151 [P] [US7] Crear `frontend/src/features/correccion/ConfirmarReapertura.tsx`: alcance en una tabla junto al enlace de descarga del documento y su huella; confirmar o rechazar con motivo
- [X] T152 [P] [US7] Crear `frontend/src/features/correccion/VistaPreviaCambios.tsx` (qué sobra y qué falta antes de cerrar) y `frontend/src/features/correccion/HistorialReaperturas.tsx` (alcance, informe y coincidencia)


### Revisión de requisitos 2026-11-21 (US7)

- [X] T175 [P] [US7] Prueba de contrato y de integración de `POST /reaperturas/{reaperturaId}/cancelar` (RN-051, FR-079): solo un Aprobador; el proceso vuelve a `LISTO_PARA_CONVOCAR` con las huellas del último cierre; las versiones corregidas quedan `REEMPLAZADA`; la resolución no se puede volver a usar; y prueba de `409 REAPERTURA_PENDIENTE` con una segunda solicitud (RN-050)
- [X] T176 [US7] Implementar `Cancelar` en `backend/internal/correccion/reapertura.go`, el estado `CANCELADA` en la migración de T141, el manejador en `httpapi/correccion.go` y el botón con confirmación en `ConfirmarReapertura.tsx`

**Checkpoint**: los procesos congelados solo se corrigen dentro de lo que ordena una resolución.

---

## Phase 9b: Cobertura mínima de 90 % (constitución VI, v1.1.0, 2026-12-05)

**Goal**: llevar la cobertura de sentencias a 90 % o más en el total y en cada paquete de
`backend/internal` y cada carpeta de `frontend/src`, medida con todas las pruebas automáticas, y
hacer que la integración continua falle si baja de ese mínimo.

- [X] T184 [P] Crear `backend/scripts/cobertura.go` (`go run ./scripts <perfil>`): lee un perfil de `go test -coverprofile`, calcula la cobertura del total y de cada paquete de `internal/` y termina con error si alguno baja de 90 %; añadirlo a `.github/workflows/ci.yml` con `go test ./... -p 1 -coverpkg=./internal/...`
- [X] T185 [P] Configurar en `frontend/vite.config.ts` los umbrales de Vitest: 90 % de sentencias y líneas en el total y en cada carpeta de `src/` (sin `main.tsx` ni `api/schema.d.ts`); el CI ejecuta `npm run test:cobertura`
- [X] T186 Completar las pruebas del servidor hasta que cada paquete de `backend/internal` llegue a 90 %, con PostgreSQL real donde toque la base
- [X] T187 Completar las pruebas de la web hasta que cada carpeta de `frontend/src` llegue a 90 %
- [X] T188 Actualizar `informe-pruebas.md` con la cobertura por paquete y por carpeta

**Checkpoint**: `go run ./scripts total.cover.out` y `npm run test:cobertura` pasan.

---

## Phase 10: User Story 6 - Carga de la oferta por cada institución ofertante (Priority: P3)

**Goal**: cada institución carga solo sus plazas y el Administrador funcional consolida la oferta
nacional.

**Independent Test**: `inst-diresa-aya` e `inst-essalud` cargan por separado; ninguna ve las plazas
de la otra y la consolidación las suma (quickstart, escenarios 36–37).

### Tests for User Story 6 ⚠️

- [X] T153 [P] [US6] Prueba de contrato en `backend/tests/contract/oferta_institucion_test.go` para `GET /procesos/{procesoId}/oferta/instituciones` y `POST /procesos/{procesoId}/oferta/consolidar`
- [X] T154 [P] [US6] Prueba de integración en `backend/tests/integration/oferta_institucion_test.go`: un archivo de `inst-diresa-aya` con una fila de EsSalud → rechazo con `INSTITUCION_AJENA` en esa fila (RN-008); una institución no ve ni descarga las plazas ni los archivos de otra (FR-033); consolidar → versión `NACIONAL` en `BORRADOR` con la suma de las cargas parciales vigentes y la lista de instituciones que no cargaron; la versión nacional anterior pasa a `REEMPLAZADA`

### Implementation for User Story 6

- [X] T155 [US6] Implementar `backend/internal/oferta/institucion.go`: carga con `ambito = institucion_id` de la sesión, validación `INSTITUCION_AJENA` por fila y consultas filtradas por `institucion_id` en el propio SQL de `backend/internal/oferta/consultas.go` (R-11)
- [X] T156 [US6] Implementar `backend/internal/oferta/consolidar.go`: crea la versión `NACIONAL` `BORRADOR` con las plazas de la última carga parcial de cada institución (sin `carga_id`), reemplaza la nacional anterior, devuelve las instituciones sin carga y audita `OFERTA_CONSOLIDAR`
- [X] T157 [US6] Añadir los manejadores de `instituciones` y `consolidar` en `backend/internal/httpapi/oferta.go`, con el permiso `institucion_ofertante` limitado a su propia institución
- [X] T158 [P] [US6] Crear `frontend/src/features/oferta/CargaInstitucion.tsx` (vista de la institución) y `frontend/src/features/oferta/AvanceInstituciones.tsx` (avance por institución y botón consolidar)


### Revisión de requisitos 2026-11-21 (US6)

- [X] T177 [US6] Permitir a cada institución ofertante descargar los archivos de sus propias cargas de oferta y nunca los de otra (RN-039), con su prueba

**Checkpoint**: todas las historias funcionan por separado.

---

## Phase 11: Polish & Cross-Cutting Concerns

**Purpose**: evidencia de extremo a extremo, accesibilidad, seguridad y trazabilidad.

- [X] T159 [P] Prueba de trazabilidad en `backend/tests/trazabilidad_test.go`: recorre los `_test.go` del repositorio y falla si alguna regla RN-001 a RN-058 no aparece en el nombre o en el comentario de al menos una prueba (principio VI). Admite una lista explícita, en el mismo archivo, de reglas cuya prueba vive en otra funcionalidad, cada una con su motivo: RN-011 → 003 (solo se inscribe quien figura en el padrón aprobado). Una regla de la lista que aparezca después en una prueba de la 001 hace fallar la prueba, para que la lista no quede desactualizada
- [X] T160 [P] Prueba de cobertura del contrato en `backend/tests/contract/rutas_test.go`: cada ruta y método de `api.openapi.yaml` tiene un manejador registrado y ninguna ruta registrada falta en el contrato
- [X] T161 [P] Pruebas de extremo a extremo con Playwright en `frontend/tests/e2e/preparacion.spec.ts` (escenarios 1–20 del quickstart), `frontend/tests/e2e/correccion.spec.ts` (24–31) y `frontend/tests/e2e/integridad.spec.ts` (32–35), con `@axe-core/playwright` en cada pantalla y 0 violaciones WCAG 2.2 AA (RNF-14, RNF-15)
- [X] T162 [P] Pruebas unitarias de la web en `frontend/tests/unit/` para `MensajeProblema`, `SubirArchivo` (rechazo de más de 20 MB antes de enviar) y `DecisionPadron` (aprobar deshabilitado si no coinciden)
- [X] T163 [P] Escribir `deploy/pagina-publica.md`, la guía para preparar el entorno de pruebas de la página pública: crear el repositorio público de GitHub, crear el token de grano fino limitado a ese repositorio con permiso de escritura de contenidos, conectar el repositorio a un proyecto de Cloudflare Pages (plan gratuito) y cargar `GITHUB_TOKEN`, `GITHUB_REPO` y `PUBLICACION_DESTINO=github` en el entorno de la API. Crear las cuentas y el token lo hace el responsable del proyecto
- [X] T164 [P] Crear el guion de carga `deploy/k6/pagina-publica.js` para SC-017: 50 peticiones por segundo durante 5 minutos sobre `index.html` y `procesos/<anio>-<periodo>.json`, con umbrales `http_req_duration p(95) < 2000` y `http_req_failed < 0.001`
- [X] T165 Ejecutar SC-017 con la página desplegada según T163: correr `deploy/k6/pagina-publica.js` mientras se sube un padrón de 40 000 registros a la API, y guardar el resumen de k6 y el tiempo de la carga en `specs/001-proceso-oferta-padron/evidencia/sc-017.md` (p95 < 2 s, errores < 0,1 %, carga dentro de SC-003)
- [X] T166 Ejecutar OWASP ZAP en modo básico contra el entorno local y los analizadores de R-15 (`govulncheck`, `gosec`, `gitleaks`, `npm audit`); guardar los reportes en `specs/001-proceso-oferta-padron/evidencia/` con 0 hallazgos altos o críticos y 0 secretos (RNF-18, RNF-20, RNF-21)
- [X] T167 [P] Escribir `backend/README.md` con el arranque local, las variables de entorno y el contrato de `integridad.VerificarAntesDe` para las funcionalidades 003 a 005
- [ ] T168 Recorrer los 40 escenarios de `quickstart.md` en el entorno local, medir SC-001 (preparar un proceso completo en menos de 30 minutos) y SC-009 (al menos 3 personas sin formación técnica corrigen un archivo con 10 errores sembrados usando solo el reporte, en menos de 15 minutos), y guardar la evidencia en `specs/001-proceso-oferta-padron/evidencia/quickstart.md`

---

## Phase 12: Arquitectura de bajo nivel (Clean Architecture)

**Purpose**: aplicar Clean Architecture dentro de cada módulo del servidor según
[ADR 0001](../../docs/adr/0001-clean-architecture.md), sin cambiar el comportamiento: entidades en
`internal/<modulo>`, casos de uso con sus puertos en `internal/<modulo>/casosdeuso` y SQL en
`internal/<modulo>/postgres`. Al cerrar cada tarea pasan todas las pruebas y la cobertura sigue
≥ 90 % por paquete (principio VI).

- [X] T189 Escribir `docs/adr/0001-clean-architecture.md` (anillos, regla de dependencias, unidad de trabajo, errores de negocio sin HTTP, orden de migración) y citarlo en la Structure Decision de `plan.md`
- [X] T190 Prueba de la regla de dependencias en `backend/tests/arquitectura_test.go`: falla si las entidades o los casos de uso de un módulo migrado importan pgx, `net/http`, `internal/plataforma`, `internal/httpapi` o un adaptador `/postgres`, o si las entidades importan un anillo exterior de su propio módulo
- [X] T191 Migrar `carga` (piloto): entidades (`Carga.Completar`, `Almacenado.MotivoNoEntregable`, `PuedeVerReporte`), casos de uso `Listar`, `Descargar`, `ReporteErrores`, `Reanalizar` y `AnalizarAntivirus` con `UnidadDeTrabajo` y dobles en memoria en sus pruebas, y adaptador `carga/postgres`; `httpapi` deja de consultar `carga_error` directamente y `cmd/api` arma el servicio
- [X] T192 Migrar `auditoria` y `acceso`: entidades (`Entrada`, hash encadenado con `Verificador`, roles, permisos y `Sesion`) en la raíz; casos de uso `Consultar` y `VerificarCadena` de auditoría; adaptadores `auditoria/postgres`, `acceso/postgres` (sesiones e inicios de sesión) y `acceso/web` (BFF y middleware, sin SQL)
- [X] T193 Migrar `padron` y `oferta`: sus servicios pasan a casos de uso que registran la carga por el puerto de `carga` dentro de su unidad de trabajo
- [X] T194 Migrar `proceso` y `correccion`; `Rechazo` pasa a tipos sin código HTTP y `httpapi` hace la traducción
- [X] T195 Migrar `integridad`, `publicacion` y `catalogo`
- [X] T196 `httpapi` sin SQL: los controladores solo llaman casos de uso; la prueba de T190 cubre todos los módulos y revisa también las importaciones transitivas

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: sin dependencias.
- **Foundational (Phase 2)**: depende de Setup y bloquea todas las historias.
- **Historias (Phases 3–10)**: dependen de Foundational.
- **Polish (Phase 11)**: depende de las historias que se quieran entregar.
- **Arquitectura (Phase 12)**: depende de todas las historias; sus tareas van en orden (T191 → T196)
  porque cada módulo usa los ya migrados.

### User Story Dependencies

| Historia | Depende de | Motivo |
|---|---|---|
| US1 (P1) | Foundational | Crea el proceso y su configuración |
| US2 (P1) | US1 | La validación usa las profesiones admitidas de la configuración |
| US3 (P1) | US1 | Ídem, más el rango de notas |
| US4 (P2) | US2 | Aprueba la oferta cargada |
| US5 (P2) | US1, US3, US4 | Exige configuración completa, oferta aprobada y padrón aprobado |
| US8 (P2) | US5 | Publica y verifica las huellas del cierre |
| US7 (P2) | US5, US8 | Reabre un proceso cerrado; usa `VerificarAntesDe` y la publicación |
| US6 (P3) | US2 | Amplía la carga de la oferta por institución |

US2 y US3 pueden avanzar en paralelo una vez terminada US1. US6 puede avanzar en paralelo con
US4–US8.

### Within Each User Story

- Las pruebas se escriben primero y deben fallar.
- Migración → consultas → servicio → manejadores → pantallas.
- La historia se cierra con su checkpoint antes de pasar a la siguiente prioridad.

### Parallel Opportunities

- Setup: T003–T012 en paralelo después de T001 y T002.
- Foundational: las pruebas T013–T026 en paralelo; T032, T033 y T043–T045 en paralelo; T050–T053 en
  paralelo.
- En cada historia, todas sus pruebas `[P]` en paralelo, y las pantallas `[P]` en paralelo con el
  backend una vez generado el cliente desde el contrato.
- Con dos personas: tras US1, una toma US2 → US4 → US6 y otra US3; después ambas US5 → US8 → US7.

---

## Parallel Example: User Story 3

```bash
# Pruebas de la historia 3, todas a la vez:
Task: "Prueba de contrato del padrón en backend/tests/contract/padron_test.go"
Task: "Prueba unitaria de validación en backend/internal/padron/validar_test.go"
Task: "Prueba de doble carga en backend/tests/integration/padron_doble_carga_test.go"
Task: "Prueba de comparación en backend/tests/integration/padron_comparacion_test.go"
Task: "Prueba de registro de archivos en backend/tests/integration/registro_archivos_test.go"
Task: "Prueba del rol Auditor en backend/tests/integration/auditor_test.go"

# Pantallas de la historia 3, a la vez:
Task: "CargarPadron y EstadoPadron en frontend/src/features/padron/"
Task: "ComparacionPadron y DecisionPadron en frontend/src/features/padron/"
Task: "RegistroArchivos en frontend/src/features/cargas/RegistroArchivos.tsx"
Task: "ConsultaAuditoria en frontend/src/features/auditoria/ConsultaAuditoria.tsx"
```

## Parallel Example: User Story 8

```bash
Task: "Prueba de la fila pública en backend/internal/publicacion/fila_test.go"
Task: "Prueba de publicación en backend/tests/integration/publicacion_test.go"
Task: "Prueba de incidentes en backend/tests/integration/incidente_test.go"
Task: "Prueba de restauración con adjudicaciones en backend/internal/integridad/restaurar_test.go"
Task: "Prueba del verificador periódico en backend/tests/integration/verificador_periodico_test.go"
Task: "Plantilla del sitio público en pagina-publica/index.html y pagina-publica/app.js"
```

---

## Implementation Strategy

### MVP First (US1 a US3)

1. Phase 1 y Phase 2.
2. US1: crear y configurar el proceso. **Validar** con los escenarios 1–3.
3. US2 y US3: cargar la oferta y el padrón con doble carga. **Validar** con los escenarios 4–5 y
   9–19.
4. Este MVP cumple el requisito mínimo declarado: un administrador sube las plazas y los
   postulantes.

### Incremental Delivery

1. MVP (US1–US3).
2. US4 + US5: aprobación de la oferta y cierre con huellas → proceso listo para convocar.
3. US8: página pública y respuesta a alteraciones.
4. US7: corrección por resolución.
5. US6: carga por institución.
6. Polish: evidencia completa del quickstart, accesibilidad y seguridad.

---

## Notes

- `[P]` = archivos distintos y sin dependencias pendientes.
- Ninguna tarea se marca terminada sin la evidencia de su prueba (principio VI).
- Todos los datos personales son sintéticos (principio IV).
- No se hace commit salvo que el responsable del proyecto lo pida.
