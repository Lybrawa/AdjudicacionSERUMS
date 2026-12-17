---
description: "Lista de tareas ejecutable para Spec 004: Orden de mérito, sorteo verificable y programación de turnos SERUMS"
---

# Tasks: Orden de mérito, sorteo verificable y programación de turnos SERUMS

**Input**: Design documents from `/specs/004-merito-sorteo-turnos/`
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/api.openapi.yaml`, `quickstart.md`

**Tests**: Obligatorios por Principio VI de la Constitución (pruebas de reglas de negocio escritas antes de implementar; PostgreSQL real en integración; cobertura ≥ 90 % global y por cada paquete/carpeta).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Ejecutable en paralelo (archivos distintos, sin dependencia de tareas incompletas)
- **[Story]**: Historia de usuario (`US1`–`US5`)

---

## Phase 1: Setup (Migraciones, semillas y permisos)

**Purpose**: Preparar esquema de base de datos, conductores sintéticos y roles/acciones de acceso para toda la Spec 004.

- [X] T001 Crear migración `00021_merito_sorteo.sql` en `backend/db/migrations/00021_merito_sorteo.sql` con las tablas `calculo_merito` (`estado IN ('BORRADOR','APROBADO','PUBLICADO')`, `CHECK (aprobado_por IS NULL OR aprobado_por <> calculado_por)`, `UNIQUE (proceso_id, fase, entrega_version)`), `posicion_merito` (`UNIQUE (calculo_id, expediente_id)`, `UNIQUE (calculo_id, profesion, puesto) DEFERRABLE INITIALLY DEFERRED`), `acta_sorteo_merito` (`UNIQUE (calculo_id, profesion, grupo_clave)`, `length(trim(semilla_publica)) >= 4`) y `listado_merito_publicado`, más permisos `GRANT` a `serums_api`
- [X] T002 Crear migración `00022_salas_turnos.sql` en `backend/db/migrations/00022_salas_turnos.sql` con las tablas `conductor_sala_habilitado`, `programa_adjudicacion` (`estado IN ('BORRADOR','APROBADO','PUBLICADO')`, `CHECK (aprobado_por IS NULL OR aprobado_por <> programado_por)`), `sala_programada` (`CHECK (puesto_hasta >= puesto_desde)`, `CHECK (fin > inicio)`), `turno_adjudicacion` (`UNIQUE (programa_id, expediente_id)`, `UNIQUE (sala_id, numero_turno)`) y `aviso_merito`, más permisos `GRANT` a `serums_api`
- [X] T003 [P] Agregar semilla de conductores sintéticos en `backend/db/seed/conductores.csv` y cargarla en `backend/cmd/seed/main.go` (y registrar roles `comite_central`, `veedor`, `conductor_sala` en `deploy/keycloak/realm-serums.json` si existe)
- [X] T004 [P] Extender roles (`RolComiteCentral`, `RolVeedor`, `RolConductorSala`) y matriz de acciones Spec 004 en `backend/internal/acceso/permisos.go` y sus pruebas en `backend/internal/acceso/sesion_test.go`

---

## Phase 2: Foundational (Núcleo compartido de privacidad y puertos)

**Purpose**: Primitivas compartidas de enmascaramiento, huella canónica y definición de puertos de casos de uso que bloquean todas las historias.

- [X] T005 [P] Escribir pruebas unitarias de enmascaramiento de documento (`12****78`, `X3*****35`, longitudes cortas) y huella SHA-256 canónica en `backend/internal/merito/privacidad_test.go`
- [X] T006 Implementar `EnmascararDocumento` y cálculo de huella canónica en `backend/internal/merito/privacidad.go` (cumpliendo T005)
- [X] T007 Definir contratos/puertos de almacenamiento y auditoría del servicio de mérito en `backend/internal/merito/casosdeuso/servicio.go`
- [X] T008 [P] Crear cliente HTTP tipado de Spec 004 en `frontend/src/api/merito.ts` alineado a `contracts/api.openapi.yaml`

**Checkpoint**: Migraciones, roles, privacidad y puertos listos; las historias US1–US5 pueden avanzar en orden o en paralelo por capas.

---

## Phase 3: User Story 1 — Calcular el orden de mérito por profesión (Priority: P1) 🎯 MVP

**Goal**: Calcular de forma exacta, determinista e idempotente el puntaje final truncado y el orden de mérito por profesión, detectando empates persistentes.

**Independent Test**: Sobre una entrega cerrada de la 003 con 10+ aptos en dos profesiones (con empate resuelto por `inscrito_en` y empate exacto persistente), calcular dos veces y verificar puntajes exactos truncados a 4 decimales, idempotencia y detección del grupo empatado.

### Tests (TDD — escribir primero)

- [X] T009 [P] [US1] Escribir pruebas unitarias de fórmula racional `math/big.Rat` (truncamiento exacto a 4 decimales sin deriva binaria, bonificaciones configurables, desempate por `inscrito_en` y detección de empate persistente) en `backend/internal/merito/calculo_test.go`
- [X] T010 [P] [US1] Escribir pruebas unitarias del caso de uso de cálculo e idempotencia (incluyendo rechazo por discrepancia de huellas) en `backend/internal/merito/casosdeuso/servicio_test.go`

### Implementation

- [X] T011 [US1] Implementar cálculo exacto con `math/big.Rat`, ordenamiento por profesión, criterios de desempate configurables y detección de grupos empatados en `backend/internal/merito/calculo.go`
- [X] T012 [US1] Implementar repositorio PostgreSQL de cálculo (`Calcular` con verificación de huellas, transacción con bloqueo de proceso, `pgx.CopyFrom` para 40 000 filas e idempotencia + lectura `ObtenerCalculo`) en `backend/internal/merito/postgres/merito.go`
- [X] T013 [US1] Exponer `POST /api/v1/procesos/{procesoId}/merito/calcular` y `GET /api/v1/procesos/{procesoId}/merito` en `backend/internal/httpapi/merito.go` y cablear en `backend/internal/composicion/composicion.go` y `backend/cmd/api/main.go`

**Checkpoint**: US1 calcula, persiste y consulta el orden de mérito de forma idempotente y verificable.

---

## Phase 4: User Story 2 — Resolver empates persistentes mediante sorteo verificable (Priority: P1)

**Goal**: Resolver empates persistentes con un sorteo determinista por semilla pública (`SHA256-SERUMS-V1`), emitir acta inmutable y ofrecer verificación independiente.

**Independent Test**: Ejecutar sorteo sobre un grupo empatado de 3 postulantes con semilla pública, verificar que re-sortear devuelve `409 Conflict` y comprobar que `GET /api/v1/merito/sorteos/{actaId}/verificar` devuelve `valido: true`.

### Tests (TDD — escribir primero)

- [X] T014 [P] [US2] Escribir pruebas unitarias del algoritmo de sorteo determinista SHA-256, reproducibilidad y verificación de acta alterada en `backend/internal/merito/sorteo_test.go`

### Implementation

- [X] T015 [US2] Implementar `EjecutarSorteo` y `VerificarActa` con `SHA256-SERUMS-V1` en `backend/internal/merito/sorteo.go`
- [X] T016 [US2] Implementar persistencia transaccional inmutable del sorteo (actualizando `posicion_merito`, `empates_pendientes`, `huella_calculo` y auditoría, bloqueando re-sorteo por `UNIQUE`) en `backend/internal/merito/postgres/sorteo.go`
- [X] T017 [US2] Exponer `POST /api/v1/procesos/{procesoId}/merito/sorteos` y `GET /api/v1/merito/sorteos/{actaId}/verificar` en `backend/internal/httpapi/merito.go`

**Checkpoint**: Todo empate persistente se resuelve y verifica de forma reproducible e irreversible.

---

## Phase 5: User Story 3 — Aprobar y publicar los listados de orden de mérito y de no aptos (Priority: P1)

**Goal**: Aplicar separación de funciones (`aprobador_digep` aprueba con RD; `comite_central` publica) y generar listados inmutables enmascarados con huella y `noindex`.

**Independent Test**: Verificar rechazo `403` por autoaprobación, rechazo `409` si hay empates pendientes, aprobación con RD y publicación con DNI enmascarado y cero datos de contacto.

### Tests (TDD — escribir primero)

- [X] T018 [P] [US3] Ampliar pruebas de aprobación (separación de funciones, bloqueo con empates pendientes, RD obligatoria) y publicación (enmascaramiento, huella y avisos) en `backend/internal/merito/casosdeuso/servicio_test.go`

### Implementation

- [X] T019 [US3] Implementar `AprobarMerito` y `PublicarMerito` (creando `listado_merito_publicado` con aptos + no aptos enmascarados y encolando `aviso_merito`) en `backend/internal/merito/postgres/merito.go`
- [X] T020 [US3] Exponer `POST /api/v1/procesos/{procesoId}/merito/aprobar` y `POST /api/v1/procesos/{procesoId}/merito/publicar` en `backend/internal/httpapi/merito.go`
- [X] T021 [P] [US3] Implementar panel interno de orden de mérito y sorteo verificable en `frontend/src/features/merito/PanelMerito.tsx` y `frontend/src/features/merito/SorteoVerificable.tsx` (sistema de diseño `002`)

**Checkpoint**: Flujo completo de cálculo → sorteo → aprobación → publicación operativo en backend y frontend.

---

## Phase 6: User Story 4 — Programar salas y turnos de adjudicación (Priority: P1)

**Goal**: Programar salas por fase y profesión cubriendo al 100 % de los aptos sin vacíos ni choques, aprobar con RD y publicar/congelar turnos como entrega formal a la Spec 005.

**Independent Test**: Programar 2 salas para 15 aptos, probar rechazo `422` por hueco/solapamiento/choque de conductor/conflicto de interés, luego guardar válido, aprobar, publicar y comprobar `huellaEntrega` y 15 turnos consecutivos únicos.

### Tests (TDD — escribir primero)

- [X] T022 [P] [US4] Escribir pruebas unitarias de validación de salas (cobertura 100 %, huecos, solapamientos, fechas fuera del cronograma, choques de horario y conflicto de interés del Conductor) en `backend/internal/merito/salas_test.go`

### Implementation

- [X] T023 [US4] Implementar validador de programa de salas y generación determinista de turnos en `backend/internal/merito/salas.go`
- [X] T024 [US4] Implementar persistencia de `programa_adjudicacion`, `sala_programada`, `turno_adjudicacion` y entrega congelada (`huella_entrega`) en `backend/internal/merito/postgres/salas.go`
- [X] T025 [US4] Exponer `GET/PUT /api/v1/procesos/{procesoId}/salas`, `POST .../salas/aprobar` y `POST .../salas/publicar` en `backend/internal/httpapi/merito.go`
- [X] T026 [P] [US4] Implementar interfaz de programación, validación y publicación de salas en `frontend/src/features/merito/ProgramacionSalas.tsx` (sistema de diseño `002`)

**Checkpoint**: Programa de salas y turnos congelado, verificable y listo para ser consumido por la Spec 005.

---

## Phase 7: User Story 5 — Consultar mi posición de mérito, turno y portal público (Priority: P2)

**Goal**: Permitir al postulante consultar su desglose, puesto y turno en su nueva sección «Orden de mérito», y al Veedor / público consultar listados y salas enmascarados sin indexación.

**Independent Test**: Como `postulante1` apto, consultar `/api/v1/procesos/{id}/mi-merito` y la vista «Orden de mérito» (desglose + turno); como público/Veedor, consultar `/api/v1/publico/procesos/{id}/merito` comprobando `X-Robots-Tag: noindex, nofollow`, DNI enmascarado y cero contactos.

### Implementation

- [X] T027 [US5] Implementar consultas `ObtenerMiMerito` y `ObtenerPublicacionPublica` en `backend/internal/merito/postgres/merito.go` y exponer `GET /api/v1/procesos/{procesoId}/mi-merito` y `GET /api/v1/publico/procesos/{procesoId}/merito` (con cabecera `X-Robots-Tag: noindex, nofollow`) en `backend/internal/httpapi/merito.go`
- [X] T028 [P] [US5] Implementar vista del postulante en `frontend/src/features/merito/MiMerito.tsx` y vista pública/Veedor (con `<meta name="robots" content="noindex, nofollow">` y verificador de sorteo) en `frontend/src/features/merito/PortalMeritoPublico.tsx`
- [X] T029 [US5] Registrar sección «Orden de mérito» en `frontend/src/app/secciones.ts` (visible para `postulante`, `veedor`, `comite_central`, `administrador_funcional`, `aprobador_digep`, `auditor`) y las nuevas rutas en `frontend/src/app/Rutas.tsx`

**Checkpoint**: Todas las historias de usuario (US1–US5) completas e integradas de punta a punta.

---

## Phase 8: Polish, Pruebas de Integración y Puertas de Calidad

**Purpose**: Garantizar cobertura ≥ 90 % por paquete/carpeta, rendimiento SC-001 (40 000 aptos < 10 s), seguridad y accesibilidad WCAG 2.2 AA en los 3 temas.

- [X] T030 [P] Escribir pruebas HTTP y de autorización/separación de funciones/cabecera `X-Robots-Tag` en `backend/internal/httpapi/merito_test.go`
- [X] T031 [P] Escribir pruebas de repositorio PostgreSQL real en `backend/internal/merito/postgres/merito_test.go` y prueba de integración E2E + volumen de 40 000 aptos (< 10 s, SC-001) en `backend/tests/integration/merito_test.go`
- [X] T032 [P] Escribir pruebas unitarias de frontend (cobertura ≥ 90 % en `frontend/src/features/merito` y `frontend/src/api/merito.ts`) y accesibilidad WCAG 2.2 AA en `frontend/tests/unit/merito-panel.test.tsx`, `frontend/tests/unit/merito-salas.test.tsx` y `frontend/tests/unit/merito-postulante.test.tsx`
- [X] T033 Ejecutar y registrar evidencia de todas las puertas de calidad (`go test` cobertura ≥ 90 % por paquete, `golangci-lint`, `gosec`, `govulncheck`, `npm run lint`, `stylelint`, `sin-amarillo`, `vitest --coverage`, `npm run build`) en `specs/004-merito-sorteo-turnos/evidencia/validacion.md`

---

## Dependencies & Execution Order

- **Phase 1 (Setup)** → **Phase 2 (Foundational)**: secuencial; bloquean US1–US5.
- **US1 (P1, MVP)** → **US2 (P1)** → **US3 (P1)** → **US4 (P1)** → **US5 (P2)**: cada fase se construye incrementalmente sobre el estado anterior y puede probarse de forma independiente en su checkpoint.
- **Paralelismo**: dentro de cada fase, los tests TDD y las vistas frontend marcadas con `[P]` pueden ejecutarse en paralelo con el backend una vez definidos los contratos de `api.openapi.yaml` y `frontend/src/api/merito.ts`.
- **Phase 8 (Polish)**: cierra la cobertura ≥ 90 % por paquete/carpeta, benchmark de 40 000 filas y puertas de CI antes del despliegue a OCI.
