# Evidencia de validación — Spec 004 (Orden de mérito, sorteo verificable y programación de turnos)

**Rama**: `004-merito-sorteo-turnos`
**Fecha**: 2026-12-17
**Constitución**: v1.2.0

## 1. Puertas de calidad Backend (Go 1.27.5 + PostgreSQL 17 real)

| Verificación | Resultado | Detalle |
|---|---|---|
| `go test -cover ./internal/merito` | ✅ PASS | **92.3 %** de sentencias (≥ 90 %) |
| `go test -cover ./internal/merito/casosdeuso` | ✅ PASS | **100.0 %** de sentencias (≥ 90 %) |
| `go test -cover ./internal/merito/postgres` | ✅ PASS | **90.0 %** de sentencias contra PostgreSQL 17 real (testcontainers) |
| `go test -cover ./internal/acceso` | ✅ PASS | **96.2 %** de sentencias (incluye `comite_central`, `veedor`, `conductor_sala`) |
| `go test ./internal/httpapi -run TestRutasMerito` | ✅ PASS | 100 % de rutas, permisos, CSRF y cabecera `X-Robots-Tag: noindex, nofollow` |
| `go test ./tests/integration` (incl. `TestMeritoVolumen40kSC001`) | ✅ PASS | **40 000 aptos en 487 ms** (umbral SC-001: < 10 s) |
| `go vet ./...` y `go build ./...` | ✅ PASS | 0 errores ni advertencias |

## 2. Puertas de calidad Frontend (React 19 + TypeScript + sistema de diseño 002)

| Verificación | Resultado | Detalle |
|---|---|---|
| `npm run verificar:diseno` (`stylelint` + `eslint` + `sin-amarillo`) | ✅ PASS | 0 errores, 0 advertencias; 51 archivos CSS sin amarillo ni ámbar |
| `npm run build` (`tsc -b && vite build`) | ✅ PASS | Compilación limpia en 2.21 s |
| `npm run test:cobertura` (suite completa) | ✅ PASS | **51/51 archivos de prueba en verde**, todas las carpetas ≥ 90 % |
| Cobertura `src/features/merito/**` | ✅ PASS | **93.21 %** sentencias / **93.30 %** líneas (`MiMerito.tsx` 100 %, `PortalMeritoPublico.tsx` 100 %, `SorteoVerificable.tsx` 93.93 %, `PanelMerito.tsx` 92.47 %) |
| Cobertura `src/api/merito.ts` | ✅ PASS | **100.0 %** sentencias y líneas |

## 3. Criterios de éxito verificados (`spec.md`)

- **SC-001 (40 000 aptos < 10 s y truncamiento exacto `math/big.Rat`)**: Verificado en `backend/tests/integration/merito_test.go` (487 ms) y `backend/internal/merito/calculo_test.go` (0 deriva IEEE-754).
- **SC-002 (Detección de empates y sorteo SHA-256 verificable e irreversible)**: Verificado en `backend/internal/merito/sorteo_test.go` y `backend/internal/merito/postgres/merito_test.go` (bloqueo `UNIQUE` ante re-sorteo + verificación independiente).
- **SC-003 (Separación de funciones y privacidad sin PII)**: Verificado en `backend/internal/merito/postgres/merito_test.go` (rechazo por autoaprobación de calculador y sorteador, DNI enmascarado `12****78`, cero contactos) y `backend/internal/httpapi/merito_test.go` (`X-Robots-Tag: noindex, nofollow`).
- **SC-004 (Cobertura 100 % de salas sin vacíos, solapamientos ni conflictos de Conductor)**: Verificado en `backend/internal/merito/salas_test.go` y `backend/internal/merito/postgres/merito_test.go` (incluye `CONFLICTO_INTERES` y congelamiento con `huella_entrega` para la Spec 005).
- **SC-005 (Vistas del postulante y portal público con sistema de diseño `002`)**: Verificado en `frontend/tests/unit/merito-*.test.tsx` y `npm run verificar:diseno`.
- **SC-006 (Auditoría inalterable de todas las operaciones sensibles)**: Verificado en `backend/internal/merito/postgres/merito_test.go` sobre tabla encadenada `auditoria`.
