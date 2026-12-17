# Implementation Plan: Orden de mérito, sorteo verificable y programación de turnos SERUMS

**Branch**: `004-merito-sorteo-turnos` | **Date**: 2026-12-17 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/004-merito-sorteo-turnos/spec.md`

## Summary

Implementar el cálculo determinista e idempotente del orden de mérito por fase y profesión (con aritmética exacta `math/big.Rat` y truncamiento configurable), la resolución de empates persistentes mediante sorteo público verificable por SHA-256 con acta inmutable, el flujo de aprobación (`aprobador_digep`) y publicación oficial enmascarada (`comite_central`), la programación validada de salas y turnos de adjudicación congelados para la Spec 005, y las vistas correspondientes para personal interno, postulantes (nueva sección «Orden de mérito») y consulta pública/Veedor siguiendo el sistema de diseño `002-interfaz-ux`.

## Technical Context

**Language/Version**: Go 1.27.5 (backend), TypeScript 5.x + React 19 / Vite (frontend)
**Primary Dependencies**: `pgx/v5`, `goose/v3`, `net/http`, `math/big`, `crypto/sha256` (stdlib); React Router, Vitest, Testing Library, Playwright, Stylelint (sin dependencias nuevas)
**Storage**: PostgreSQL 17 (esquema existente + migraciones `00021_merito_sorteo.sql` y `00022_salas_turnos.sql`)
**Testing**: `go test` (unitarias, contrato e integración contra PostgreSQL real), Vitest + Testing Library (frontend), `golangci-lint`, `gosec`, `govulncheck`, `stylelint`, `sin-amarillo`, axe/WCAG 2.2 AA
**Target Platform**: Linux server (OCI ARM64/x86_64) + navegadores modernos (desktop 1280 px y móvil 360 px)
**Project Type**: Web application (`backend/` + `frontend/`)
**Performance Goals**: Cálculo y persistencia de hasta 40 000 postulantes aptos en < 10 s (SC-001); consultas de mérito y turno < 200 ms p95
**Constraints**: Cobertura de sentencias ≥ 90 % global y por cada paquete/carpeta; 0 dependencias nuevas con CVEs; 0 infraestructura adicional (costo USD 0); DNI enmascarado y `X-Robots-Tag: noindex, nofollow` en toda vista pública; 3 temas (`claro`, `oscuro`, `alto-contraste`) sin amarillo/ámbar
**Scale/Scope**: Hasta 40 000 aptos por proceso, 12 profesiones, 2 fases (`REMUNERADA`, `EQUIVALENTE`), 11 endpoints HTTP nuevos y 5 vistas/componentes principales de frontend

## Constitution Check

*GATE: Evaluado antes de Phase 0 y re-evaluado tras Phase 1.*

| Principio / Puerta | Cumplimiento en el diseño | Estado |
|---|---|---|
| **I. Integridad (NO NEGOCIABLE)** | Aritmética racional exacta `math/big.Rat` (cero deriva IEEE-754), idempotencia por `UNIQUE(proceso_id, fase, entrega_version)`, unicidad de puestos y turnos por BD (`UNIQUE(programa_id, expediente_id)`, `UNIQUE(sala_id, numero_turno)`), y verificación previa de huellas de configuración, oferta, padrón y entrega 003. | ✅ Cumple |
| **II. Alta disponibilidad demostrable** | Cero dependencias externas en el cálculo o consulta de mérito/turnos; corre sobre el mismo clúster Patroni/PostgreSQL 17 HA y API stateless ya desplegados en OCI. | ✅ Cumple |
| **III. Cumplimiento normativo trazable** | Fórmulas, pesos, decimales, bonificaciones y criterios de desempate leídos de `regla_proceso` (cero constantes fijas); roles `comite_central`, `veedor` y `conductor_sala` derivados de `Cumplimiento-normativo-SERUMS.md`. | ✅ Cumple |
| **IV. Protección de datos personales** | Enmascaramiento obligatorio en servidor (`EnmascararDocumento`), cero correo/teléfono en `listado_merito_publicado` y endpoints públicos, cabecera `X-Robots-Tag: noindex, nofollow`, solo datos sintéticos. | ✅ Cumple |
| **V. Costo USD 0 y simplicidad** | Cero componentes nuevos de infraestructura y cero librerías externas añadidas. | ✅ Cumple |
| **VI. Pruebas primero y evidencia medible** | Pruebas unitarias de dominio (fórmula, desempate, sorteo, validaciones de sala) escritas antes de la implementación; pruebas de integración contra PostgreSQL real (incluyendo benchmark de 40 000 filas); cobertura ≥ 90 % en cada paquete de `backend/internal/merito/...` y carpeta `frontend/src/features/merito`. | ✅ Cumple |
| **VII. Seguridad por diseño** | Separación de funciones verificada en dominio y con `CHECK` en BD (`aprobado_por <> calculado_por`, `aprobado_por <> programado_por`), control de conflicto de interés de Conductores, auditoría inalterable de todas las acciones, autorización en servidor por cada ruta. | ✅ Cumple |
| **Sistema de diseño 002 (v1.2.0)** | Todas las pantallas usan exclusivamente componentes y tokens de `frontend/src/diseno/`, pasan `stylelint`, `sin-amarillo` y pruebas de accesibilidad WCAG 2.2 AA en los 3 temas y a 360/1280 px. | ✅ Cumple |

*Re-evaluación post-Phase 1*: Sin violaciones ni excepciones. No requiere entradas en Complexity Tracking.

## Project Structure

### Documentation (this feature)

```text
specs/004-merito-sorteo-turnos/
├── spec.md                    # Especificación aprobada
├── checklists/
│   └── requirements.md        # Checklist de calidad (16/16)
├── plan.md                    # Este archivo
├── research.md                # Decisiones técnicas (Phase 0)
├── data-model.md              # Modelo relacional y migraciones (Phase 1)
├── quickstart.md              # Guía de validación E2E (Phase 1)
├── contracts/
│   └── api.openapi.yaml       # Contrato OpenAPI 3.1 (Phase 1)
└── tasks.md                   # Generado por /speckit-tasks (Phase 2)
```

### Source Code (repository root)

```text
backend/
├── db/
│   ├── migrations/
│   │   ├── 00021_merito_sorteo.sql
│   │   └── 00022_salas_turnos.sql
│   └── seed/
│       └── conductores.csv
├── internal/
│   ├── acceso/
│   │   └── permisos.go                  # + roles comite_central, veedor, conductor_sala y acciones 004
│   ├── merito/                          # Dominio puro (sin I/O ni SQL)
│   │   ├── calculo.go                   # Fórmula exacta big.Rat, truncamiento, orden y detección de empates
│   │   ├── calculo_test.go
│   │   ├── sorteo.go                    # Sorteo determinista SHA-256 + verificación de acta
│   │   ├── sorteo_test.go
│   │   ├── salas.go                     # Validación de cobertura 100 %, solapamientos, horarios y conflictos
│   │   ├── salas_test.go
│   │   ├── privacidad.go                # EnmascararDocumento y huella canónica
│   │   ├── casosdeuso/                  # Puertos y casos de uso
│   │   │   ├── servicio.go
│   │   │   └── servicio_test.go
│   │   └── postgres/                    # Adaptador PostgreSQL (pgx/v5 + CopyFrom + auditoría)
│   │       ├── merito.go
│   │       ├── sorteo.go
│   │       ├── salas.go
│   │       └── merito_test.go
│   ├── httpapi/
│   │   ├── merito.go                    # Handlers HTTP Spec 004 + cabecera X-Robots-Tag en público
│   │   └── merito_test.go
│   └── composicion/
│       └── composicion.go               # Inyección del servicio de mérito en el servidor HTTP
└── tests/
    └── integration/
        └── merito_test.go               # Integración PostgreSQL real + volumen 40 000 aptos

frontend/
├── src/
│   ├── app/
│   │   ├── secciones.ts                 # + sección «Orden de mérito» para postulante/veedor/internos
│   │   └── Rutas.tsx                    # Rutas de mérito, salas, mi-mérito y portal público
│   ├── api/
│   │   └── merito.ts                    # Cliente tipado para endpoints Spec 004
│   └── features/
│       └── merito/                      # Módulo UI Spec 004 (usando exclusivamente src/diseno/)
│           ├── PanelMerito.tsx          # Gestión interna: calcular, sortear, aprobar, publicar
│           ├── SorteoVerificable.tsx    # Ejecución y verificación independiente de actas
│           ├── ProgramacionSalas.tsx    # Alta/validación/aprobación/publicación de salas y turnos
│           ├── MiMerito.tsx             # Vista del postulante: desglose, puesto, sala y turno
│           └── PortalMeritoPublico.tsx  # Vista pública y de Veedor (DNI enmascarado, noindex)
└── tests/
    └── unit/
        ├── merito-panel.test.tsx
        ├── merito-salas.test.tsx
        └── merito-postulante.test.tsx
```

**Structure Decision**: Se mantiene la Clean Architecture por módulo de dominio ya establecida en `backend/internal/` (siguiendo exactamente el patrón de `inscripcion/`: dominio puro → `casosdeuso/` → `postgres/` → `httpapi/`) y el modularizado por feature en `frontend/src/features/merito/`.

## Complexity Tracking

No hay violaciones a la Constitución; no se requieren justificaciones adicionales.
