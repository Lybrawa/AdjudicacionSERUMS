---
description: "Lista de tareas ejecutable para Spec 005: Sala de adjudicación en tiempo real, actas y control posterior SERUMS"
---

# Tasks: Sala de adjudicación en tiempo real, actas y cierre SERUMS

**Input**: Design documents from `/specs/005-sala-adjudicacion/`
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/api.openapi.yaml`, `quickstart.md`

**Tests**: Obligatorios por Principio I y VI de la Constitución (pruebas TDD de reglas de sala, carrera concurrente sobre PostgreSQL 17 real con auditoría de integridad final, cobertura ≥ 90 % por paquete/carpeta).

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup (Migraciones y roles normativos 005)

- [ ] T001 Crear migración `00023_sala_adjudicacion.sql` en `backend/db/migrations/00023_sala_adjudicacion.sql` con las tablas `cupo_plaza` (`CHECK (disponibles >= 0 AND disponibles <= total)`, `UNIQUE (proceso_id, fase, codigo_renipress, profesion_codigo)`), `sala_viva` (`estado IN ('PROGRAMADA','ABIERTA','PAUSADA','CERRADA')`), `estado_turno_sala` (`estado IN ('PENDIENTE','EN_CURSO','ADJUDICADO','DESISTIDO','AUSENTE')`, `UNIQUE (sala_id, numero_turno)`), `adjudicacion` (`UNIQUE (programa_id, expediente_id)`, `UNIQUE (turno_id, clave_idempotencia)`, `modo IN ('AUTONOMO','CONTINGENCIA')`, `estado IN ('VIGENTE','NULA','RENUNCIA_INJUSTIFICADA','ABANDONO')`) y `evento_sala` (`UNIQUE (sala_id, secuencia)`), más permisos `GRANT` a `serums_api`
- [ ] T002 Crear migración `00024_actas_control_posterior.sql` en `backend/db/migrations/00024_actas_control_posterior.sql` con las tablas `acta_sala` (`rotulo_firma` no cualificada, `UNIQUE (sala_id)`), `control_posterior_adjudicacion` (`tipo IN ('NULIDAD','ABANDONO','RENUNCIA_INJUSTIFICADA')`) e `inhabilitacion_serums` (`causal IN ('ABANDONO','RENUNCIA_INJUSTIFICADA','NULIDAD_FALSEDAD')`, `procesos_inhabilitacion >= 1`), más permisos `GRANT` a `serums_api`
- [ ] T003 [P] Extender roles (`RolRegistrador`, `RolCoordinadorRegional`) y matriz de acciones Spec 005 en `backend/internal/acceso/permisos.go`, `backend/internal/acceso/permisos_003_test.go` y `backend/internal/acceso/sesion_test.go`

---

## Phase 2: Foundational (Dominio puro, bitácora hash, Hub SSE y cliente API)

- [ ] T004 [P] Escribir pruebas unitarias de reglas de sala (llamados consecutivos, vencimiento en reloj servidor, ampliación de tiempo, intentos por plaza agotada, restricción FF.AA./PNP para `nacio_en_extranjero = SI`, modo contingencia Registrador) en `backend/internal/adjudicacion/reglas_test.go`
- [ ] T005 [P] Escribir pruebas unitarias de cadena de hashes SHA-256 de `evento_sala`, verificación de integridad de bitácora y generación de huella de constancia/acta en `backend/internal/adjudicacion/bitacora_test.go`
- [ ] T006 [P] Escribir pruebas unitarias de concurrencia del Hub SSE en memoria (suscripción, difusión, baja limpia y no bloqueo ante suscriptor lento) en `backend/internal/adjudicacion/hub_test.go`
- [ ] T007 Implementar reglas puras en `backend/internal/adjudicacion/reglas.go`, cadena de hashes en `backend/internal/adjudicacion/bitacora.go` y Hub SSE en `backend/internal/adjudicacion/hub.go`
- [ ] T008 [P] Definir puertos y validaciones de entrada del servicio de aplicación en `backend/internal/adjudicacion/casosdeuso/servicio.go` y pruebas en `backend/internal/adjudicacion/casosdeuso/servicio_test.go`
- [ ] T009 [P] Crear cliente HTTP + suscripción SSE (con `Last-Event-ID` y degradación automática a polling cada 5 s) en `frontend/src/api/adjudicacion.ts`

---

## Phase 3: User Story 1 — Conducir la sala y llamar por estricto orden de mérito (Priority: P1) 🎯 MVP

- [ ] T010 [US1] Implementar persistencia transaccional de ciclo de vida de sala (`Abrir`, `Pausar`, `Reanudar`, `Llamar`, `AmpliarTiempo`, `DeclararAusente`, `ObtenerEstado`) con verificación de huella 004, materialización de `cupo_plaza`, cadena `evento_sala` y `pg_notify('sala_eventos', ...)` en `backend/internal/adjudicacion/postgres/sala.go`
- [ ] T011 [US1] Exponer rutas HTTP del Conductor (`abrir`, `pausar`, `reanudar`, `llamar`, `ampliar-tiempo`, `ausente`, `estado`) en `backend/internal/httpapi/adjudicacion.go` y cablear en `backend/internal/composicion/composicion.go` (dentro de `if d.BFF != nil`)

---

## Phase 4: User Stories 2 & 3 — Adjudicación atómica, desistimiento y contingencia Registrador (Priority: P1)

- [ ] T012 [US2] Implementar `Adjudicar` (transacción atómica con orden fijo `sala_viva` → `estado_turno_sala` → `cupo_plaza FOR UPDATE`, idempotencia por `(turno_id, clave_idempotencia)`, consumo de intento ante `disponibles == 0`, bloqueo FF.AA./PNP para `nacio_en_extranjero = SI` y constancia SHA-256) y `Desistir` (soportando modo `AUTONOMO` del postulante y `CONTINGENCIA` del `registrador` con motivo obligatorio) en `backend/internal/adjudicacion/postgres/adjudicar.go`
- [ ] T013 [US3] Exponer `POST /api/v1/salas/{salaId}/adjudicar` (exigiendo `Idempotency-Key`) y `POST /api/v1/salas/{salaId}/desistir` en `backend/internal/httpapi/adjudicacion.go`

---

## Phase 5: User Story 4 — Tiempo real SSE (`LISTEN/NOTIFY`), Veedor y tablero público (Priority: P1)

- [ ] T014 [US4] Implementar listener PostgreSQL `LISTEN sala_eventos` con reconexión automática hacia el Hub SSE y consulta de eventos posteriores a `Last-Event-ID` en `backend/internal/adjudicacion/postgres/escucha.go`
- [ ] T015 [US4] Exponer `GET /api/v1/salas/{salaId}/eventos` (SSE `text/event-stream`, `Cache-Control: private, no-store`, `X-Accel-Buffering: no`, replay `Last-Event-ID`) y `GET /api/v1/publico/salas/{salaId}/estado` (`X-Robots-Tag: noindex, nofollow`, DNI enmascarado) en `backend/internal/httpapi/adjudicacion.go`
- [ ] T016 [P] [US4] Implementar componente de reloj sincronizado con el servidor y anuncios accesibles `aria-live` WCAG 2.2 AA en `frontend/src/features/adjudicacion/TemporizadorAccesible.tsx` y vista unificada de sala (Conductor, Postulante, Registrador, Veedor y Público) en `frontend/src/features/adjudicacion/SalaAdjudicacion.tsx`

---

## Phase 6: User Story 5 — Cierre, acta verificable, fase Equivalente y control posterior (Priority: P2)

- [ ] T017 [US5] Implementar `CerrarSala` (exigiendo 0 turnos pendientes, emitiendo `acta_sala` con firma no cualificada y verificando cadena de bitácora), `ObtenerActa`, `AnularAdjudicacion` (`comite_central`) y `RegistrarIncidencia` (`coordinador_regional`: `ABANDONO` 3 procesos / `RENUNCIA_INJUSTIFICADA` 2 procesos en `inhabilitacion_serums`) en `backend/internal/adjudicacion/postgres/cierre_control.go`
- [ ] T018 [US5] Exponer `POST /api/v1/salas/{salaId}/cerrar`, `GET /api/v1/salas/{salaId}/acta`, `POST /api/v1/adjudicaciones/{adjudicacionId}/anular` y `POST /api/v1/adjudicaciones/{adjudicacionId}/incidencia` en `backend/internal/httpapi/adjudicacion.go`
- [ ] T019 [P] [US5] Implementar vistas de acta verificable (`frontend/src/features/adjudicacion/ActaSala.tsx`) y control posterior/inhabilitaciones (`frontend/src/features/adjudicacion/ControlPosterior.tsx`), y registrar rutas en `frontend/src/app/rutas.tsx` (sin alterar los 8 ítems de la barra de `admin1`/`aprobador1`/`auditor1`)

---

## Phase 7: Polish, Integridad Concurrente, Puertas CI ≥ 90 % y Despliegue HA

- [ ] T020 [P] Escribir pruebas HTTP y SSE en `backend/internal/httpapi/adjudicacion_test.go` y pruebas PostgreSQL 17 real (ciclo completo + nulidad + inhabilitaciones) en `backend/internal/adjudicacion/postgres/sala_test.go`
- [ ] T021 [P] Escribir prueba de integridad concurrente (20 goroutines compitiendo por la última vacante + reintentos idempotentes + verificación 0 duplicados/0 fuera de turno) en `backend/tests/integration/adjudicacion_test.go`
- [ ] T022 [P] Escribir pruebas unitarias de frontend (cobertura ≥ 90 % en `src/features/adjudicacion` y `src/api/adjudicacion.ts` + accesibilidad WCAG 2.2 AA) en `frontend/tests/unit/adjudicacion-api.test.ts`, `frontend/tests/unit/adjudicacion-sala.test.tsx` y `frontend/tests/unit/adjudicacion-control.test.tsx`
- [ ] T023 Ejecutar todas las puertas CI (`go test` ≥ 90 % por paquete, `govulncheck`, `gosec`, `npm run verificar:diseno`, `npm run test:cobertura`, `npm run build`), preparar despliegue HA en las 3 VMs de OCI (API Go en las 3 VMs + Patroni/HAProxy + SPA en CDN de Cloudflare) y registrar evidencias en `specs/005-sala-adjudicacion/evidencia/validacion.md`
