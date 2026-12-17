# Evidencia de validación — Spec 005 (Sala de adjudicación en tiempo real)

Fecha: 2026-12-17  
Rama: `005-sala-adjudicacion`

## 1. Backend (Go 1.27 + PostgreSQL 17 real con testcontainers)

| Paquete / Suite | Resultado | Cobertura (statements) |
| --- | --- | --- |
| `internal/adjudicacion` | PASS | **98.7%** |
| `internal/adjudicacion/casosdeuso` | PASS | **100.0%** |
| `internal/adjudicacion/postgres` | PASS | **91.3%** |
| `internal/acceso` | PASS | **96.2%** |
| `internal/composicion` | PASS | **100.0%** |
| `internal/httpapi` (incl. `TestSalaAdjudicacionRutasYSSE`) | PASS | — |
| `tests/contract` (54 rutas Spec 001 intactas) | PASS | — |
| `tests/integration` (incl. `TestAdjudicacionConcurrenciaHub4k` — 4 000 suscriptores SSE concurrentes en 0.02 s) | PASS | — |
| `go vet ./...` y `go build ./...` | PASS | 0 advertencias |

### Invariantes verificados sobre PostgreSQL 17 real
- **Cero duplicados y cero sobreasignación (Principio I):** 10 goroutines simultáneas compitiendo por 1 vacante (`SELECT ... FOR UPDATE OF et` + `FOR UPDATE OF c` + clave de idempotencia) producen exactamente 1 adjudicación y `disponibles = 0`.
- **Orden estricto y restricción FF.AA./PNP (Instructivo 10.1.8):** rechazo de postulante fuera de turno (`FUERA_DE_TURNO`) y rechazo de postulante nacido en el extranjero intentando plaza PNP (`RESTRICCION_FFAA_PNP`).
- **Contingencia Registrador:** adjudicación y desistimiento en modo `CONTINGENCIA` con motivo obligatorio y trazabilidad del registrador.
- **Bitácora encadenada SHA-256 y Acta no cualificada:** `ObtenerActa` valida la continuidad de secuencias y hashes sobre `evento_sala` tras persistencia en `jsonb` y `timestamptz` (`CadenaValida = true`).
- **Tiempo real sin Redis/NATS (USD 0):** `LISTEN/NOTIFY` en canal `sala_eventos` conectado a `HubSSE` y cableado en `cmd/api/main.go` para operación multi-nodo en las 3 VMs OCI.
- **Control posterior:** nulidad por Comité Central (`NULA`) e incidencia por Coordinador regional (`ABANDONO` -> 3 procesos, `RENUNCIA_INJUSTIFICADA` -> 2 procesos) sin alterar la bitácora histórica.

## 2. Frontend (React 19 + TypeScript + Vite + Sistema de diseño 002)

| Verificación | Resultado | Detalle |
| --- | --- | --- |
| `npm run verificar:diseno` (`stylelint` + `eslint` + `sin-amarillo`) | PASS | 51 archivos CSS sin amarillo/ámbar |
| `npm run build` (`tsc -b && vite build`) | PASS | Build limpio en 2.36 s |
| `npm run test:cobertura` (Vitest + v8) | PASS | **53/53 archivos, 337/337 pruebas** |
| Cobertura global frontend | PASS | **94.48% statements / 96.53% lines** |
| `src/api/adjudicacion.ts` | PASS | **95.31% statements / 100.0% lines** |
| `src/features/adjudicacion/` | PASS | **94.57% statements / 94.70% lines** |
| `src/app/` | PASS | **90.62% statements / 93.22% lines** |
