# Implementation Plan: Sala de adjudicación en tiempo real, actas y cierre SERUMS

**Branch**: `005-sala-adjudicacion` | **Date**: 2026-12-17 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/005-sala-adjudicacion/spec.md` y arquitectura objetivo [Arquitectura-SERUMS-HA-4k.drawio](../../Arquitectura-SERUMS-HA-4k.drawio).

## Summary

Implementar el núcleo crítico de adjudicación en tiempo real sobre el programa congelado de la Spec 004: conducción de sala por el Conductor (abrir, pausar, reanudar, llamar en orden estricto, ampliar tiempo WCAG 2.2 AA, declarar Ausente), adjudicación y desistimiento atómicos e idempotentes en PostgreSQL (`SELECT ... FOR UPDATE` + `CHECK (disponibles >= 0)` + restricción FF.AA./PNP + modo contingencia Registrador), difusión en vivo por **SSE + PostgreSQL `LISTEN/NOTIFY`** con reconexión `Last-Event-ID` y respaldo automático por polling (≤ 7 s), bitácora encadenada por hash + acta inmutable no cualificada, transición a fase Equivalente y control posterior (`comite_central` nulidad, `coordinador_regional` inhabilitaciones). Despliegue alineado al diagrama: **frontend SPA en CDN de Cloudflare** + **API Go (BFF + hub SSE) replicada en las 3 VMs de OCI** sobre el **clúster PostgreSQL 17 + Patroni + etcd + HAProxy**.

## Technical Context

**Language/Version**: Go 1.27.5 (backend), TypeScript 5.x + React 19 / Vite (frontend)
**Primary Dependencies**: `pgx/v5` (incluyendo `pgx.Conn` dedicado para `LISTEN/NOTIFY`), `net/http` SSE, `crypto/sha256` (stdlib); React Router, Vitest, Testing Library, Playwright, Stylelint (**cero dependencias externas nuevas; sin Redis ni NATS**)
**Storage**: PostgreSQL 17 HA (Patroni 3 nodos + etcd + HAProxy) + migraciones `00023_sala_adjudicacion.sql` y `00024_actas_control_posterior.sql`
**Testing**: `go test` (unitarias, concurrencia de carrera sobre PostgreSQL 17 real, integración HA), Vitest ≥ 90 %, `golangci-lint`, `gosec`, `govulncheck`, `stylelint`, `sin-amarillo`, Playwright + axe WCAG 2.2 AA, prueba de carga 4 000 conexiones SSE
**Target Platform**: Linux (3 VMs OCI + CDN Cloudflare para SPA) y navegadores desktop 1280 px / móvil 360 px
**Project Type**: Web application (`backend/` + `frontend/`)
**Performance Goals**: Adjudicación < 200 ms p95 / < 500 ms p99 (RNF-03); difusión SSE ≤ 1 s p95 / respaldo ≤ 7 s (RNF-04); 4 000 espectadores SSE concurrentes ≥ 99,9 % estables (RNF-02)
**Constraints**: 0 adjudicaciones duplicadas, 0 fuera de turno, 0 confirmaciones perdidas (RNF-01); failover HA ≤ 30 s sin pérdida de datos (RNF-05); cobertura ≥ 90 % por paquete/carpeta; costo USD 0; 3 temas sin amarillo
**Scale/Scope**: 4 000 observadores concurrentes, 15 endpoints HTTP + 1 canal SSE, 4 vistas principales de sala + control posterior

## Constitution Check

*GATE: Evaluado antes de Phase 0 y re-evaluado tras Phase 1.*

| Principio / Puerta | Cumplimiento en el diseño | Estado |
|---|---|---|
| **I. Integridad (NO NEGOCIABLE)** | Bloqueo `SELECT ... FOR UPDATE` en orden fijo (`sala_viva` → `estado_turno_sala` → `cupo_plaza`), `CHECK (disponibles >= 0)`, `UNIQUE (programa_id, expediente_id)`, idempotencia por `(turno_id, clave_idempotencia)` y reloj oficial exclusivamente del servidor. Prueba de concurrencia con auditoría final obligatoria. | ✅ Cumple |
| **II. Alta disponibilidad demostrable** | API Go stateless replicada en las 3 VMs sincronizada por `LISTEN/NOTIFY`, BD sobre Patroni + etcd + HAProxy (failover ≤ 30 s), frontend servido desde CDN de Cloudflare, cero sistemas externos en la ruta crítica. | ✅ Cumple |
| **III. Cumplimiento normativo trazable** | Parámetros leídos de `regla_proceso` (`tiempo_turno_segundos`, `numero_llamados`, `intentos_por_turno`), roles `conductor_sala`, `registrador`, `comite_central`, `coordinador_regional` y `veedor`, restricción FF.AA./PNP (Instructivo 10.1.8) y rotulación de firma no cualificada. | ✅ Cumple |
| **IV. Protección de datos personales** | Eventos SSE, tablero público y vistas de Veedor siempre con DNI enmascarado, cero contactos y cabecera `X-Robots-Tag: noindex, nofollow`. | ✅ Cumple |
| **V. Costo USD 0 y simplicidad** | Sin Redis, sin Valkey, sin NATS: PostgreSQL 17 cubre persistencia, cola y `LISTEN/NOTIFY`; CDN de Cloudflare gratis para SPA; 3 VMs OCI Always Free. | ✅ Cumple |
| **VI. Pruebas primero y evidencia medible** | TDD para reglas de sala, cadena de hashes y concurrencia sobre PostgreSQL 17 real; cobertura ≥ 90 % en cada paquete de `backend/internal/adjudicacion/...` y carpeta `frontend/src/features/adjudicacion`. | ✅ Cumple |
| **VII. Seguridad por diseño** | Autorización en servidor por rol y titularidad de turno/sala, sesión única sin corte de inactividad dentro de sala abierta (RNF-22), bitácora append-only encadenada por hash + auditoría inalterable. | ✅ Cumple |
| **Sistema de diseño 002 (v1.2.0)** | Todas las vistas de sala usan exclusivamente `frontend/src/diseno/`, pasan `verificar:diseno` y WCAG 2.2 AA en los 3 temas y a 360/1280 px con anuncio de temporizador a lectores de pantalla. | ✅ Cumple |

*Re-evaluación post-Phase 1*: Sin violaciones ni excepciones.

## Project Structure

### Documentation (this feature)

```text
specs/005-sala-adjudicacion/
├── spec.md                    # Especificación aprobada
├── checklists/
│   └── requirements.md        # Checklist de calidad (16/16)
├── plan.md                    # Este archivo
├── research.md                # Decisiones técnicas (Phase 0)
├── data-model.md              # Migraciones 00023 y 00024 (Phase 1)
├── quickstart.md              # Guía de validación E2E y carga (Phase 1)
├── contracts/
│   └── api.openapi.yaml       # Contrato OpenAPI 3.1 + SSE (Phase 1)
└── tasks.md                   # Generado por /speckit-tasks (Phase 2)
```

### Source Code (repository root)

```text
backend/
├── db/
│   └── migrations/
│       ├── 00023_sala_adjudicacion.sql
│       └── 00024_actas_control_posterior.sql
├── internal/
│   ├── acceso/
│   │   └── permisos.go                  # + roles registrador, coordinador_regional y acciones 005
│   ├── adjudicacion/                    # Dominio puro (sin I/O ni SQL)
│   │   ├── reglas.go                    # Validación de turno, llamados, intentos, FF.AA./PNP y estados
│   │   ├── reglas_test.go
│   │   ├── bitacora.go                  # Cadena de hashes SHA-256 de evento_sala y verificación de acta
│   │   ├── bitacora_test.go
│   │   ├── hub.go                       # Hub SSE en memoria (suscripción/difusión concurrente 4 000+)
│   │   ├── hub_test.go
│   │   ├── casosdeuso/
│   │   │   ├── servicio.go
│   │   │   └── servicio_test.go
│   │   └── postgres/                    # Transacciones atómicas FOR UPDATE + pg_notify + LISTEN
│   │       ├── sala.go
│   │       ├── adjudicar.go
│   │       ├── cierre_control.go
│   │       ├── escucha.go               # Listener PostgreSQL LISTEN sala_eventos -> Hub SSE
│   │       └── sala_test.go
│   ├── httpapi/
│   │   ├── adjudicacion.go              # Handlers HTTP + endpoint SSE (Last-Event-ID) + público noindex
│   │   └── adjudicacion_test.go
│   └── composicion/
│       └── composicion.go               # Cableado de adjudicación + arranque del listener LISTEN/NOTIFY
└── tests/
    └── integration/
        └── adjudicacion_test.go         # Carrera concurrente (20 goroutines por última vacante) + integridad

frontend/
├── src/
│   ├── app/
│   │   ├── secciones.ts                 # + acceso a Sala de adjudicación para roles 005
│   │   └── rutas.tsx                    # Rutas /salas/:salaId, /publico/salas/:salaId y control posterior
│   ├── api/
│   │   └── adjudicacion.ts              # Cliente HTTP + suscripción SSE con fallback polling ≤ 7 s
│   └── features/
│       └── adjudicacion/                # Módulo UI Spec 005 (100 % sistema de diseño 002)
│           ├── TemporizadorAccesible.tsx # Reloj sincronizado con servidor + aria-live WCAG 2.2 AA
│           ├── SalaAdjudicacion.tsx     # Vista unificada adaptable: Conductor, Postulante, Registrador, Veedor
│           ├── ActaSala.tsx             # Acta inmutable + verificador de bitácora encadenada
│           └── ControlPosterior.tsx     # Nulidad (Comité Central) e inhabilitaciones (Coordinador regional)
└── tests/
    └── unit/
        ├── adjudicacion-api.test.ts
        ├── adjudicacion-sala.test.tsx
        └── adjudicacion-control.test.tsx
```

**Structure Decision**: Se mantiene la misma Clean Architecture modular (`dominio` → `casosdeuso` → `postgres` → `httpapi`) y el despliegue objetivo de `Arquitectura-SERUMS-HA-4k.drawio` (CDN de Cloudflare para SPA + 3 nodos API Go en OCI sobre Patroni/HAProxy).

## Complexity Tracking

No hay violaciones a la Constitución; no se requieren excepciones.
