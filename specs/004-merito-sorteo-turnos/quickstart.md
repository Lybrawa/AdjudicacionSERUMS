# Quickstart & Validation Guide — Spec 004

**Branch**: `004-merito-sorteo-turnos` | **Date**: 2026-12-17

Esta guía describe cómo ejecutar y verificar de extremo a extremo el cálculo del orden de mérito, el sorteo verificable, la aprobación/publicación y la programación de salas y turnos.

## Prerrequisitos

- PostgreSQL 17 en ejecución (`DATABASE_URL` configurada).
- Migraciones `00001` a `00022` aplicadas (`go run ./cmd/migrate`).
- Semillas cargadas (`go run ./cmd/seed`), incluyendo conductores de sala habilitados sintéticos (`conductor1`, `conductor2`).
- Un proceso sintético con revisión de la Spec 003 cerrada (`entrega_inscripcion` existente).

## 1. Pruebas automatizadas y puertas de calidad

### Backend (Go ≥ 1.27.5, cobertura ≥ 90 % por paquete)
```powershell
cd backend
go test -v ./internal/merito/... ./internal/httpapi/...
go test -coverpkg=./internal/... -coverprofile=cover.out ./...
go tool cover -func=cover.out
```

### Pruebas de integración contra PostgreSQL real (incluyendo 40 000 aptos < 10 s)
```powershell
cd backend
$env:DATABASE_URL="postgres://serums_api:...@localhost:5432/serums?sslmode=disable"
go test -v ./tests/integration -run TestMerito
```

### Frontend (Vitest ≥ 90 % por carpeta + diseño 002 + accesibilidad)
```powershell
cd frontend
npm run lint
npm run stylelint
npm run sin-amarillo
npm test -- --coverage
npm run build
```

## 2. Recorrido de validación funcional de extremo a extremo

1. **Cálculo de orden de mérito (`administrador_funcional`)**
   - Invocar `POST /api/v1/procesos/{procesoId}/merito/calcular` con `{"fase":"REMUNERADA"}` (o desde la pestaña **Orden de mérito** del proceso).
   - Verificar que el puntaje final sigue `PPP × 0,3 + nota × 0,7` truncado a 4 decimales y que un empate en puntaje se resuelve por `inscrito_en` ascendente.
   - Repetir la llamada y comprobar idempotencia (misma `huellaCalculo`, cero duplicados).

2. **Sorteo público verificable (`administrador_funcional` + `veedor`)**
   - Con un grupo empatado en puntaje e instante exacto, confirmar que `POST .../merito/aprobar` devuelve `409 Conflict`.
   - Ejecutar `POST .../merito/sorteos` con una semilla pública (ej. `ACTA-DIGEP-2026-II-001`).
   - Comprobar que repetir el sorteo sobre el mismo grupo devuelve `409 Conflict`.
   - Invocar `GET /api/v1/merito/sorteos/{actaId}/verificar` y comprobar `valido: true` con `huellaEsperada == huellaCalculada`.

3. **Aprobación y publicación con separación de funciones (`aprobador_digep` → `comite_central`)**
   - Comprobar que el mismo usuario que calculó recibe `403 Forbidden` al intentar aprobar.
   - Como `aprobador_digep`, invocar `POST .../merito/aprobar` con `resolucion: "RD-010-2026-MINSA"`.
   - Como `comite_central`, invocar `POST .../merito/publicar`.
   - Consultar `GET /api/v1/publico/procesos/{procesoId}/merito` y verificar cabecera `X-Robots-Tag: noindex, nofollow`, DNI enmascarado (`12****78`) y ausencia total de correo y teléfono.

4. **Programación, aprobación y congelamiento de salas (`administrador_funcional` → `aprobador_digep` → `comite_central`)**
   - Intentar guardar salas con hueco de puestos o choque de horario de conductor → verificar `422 Unprocessable Entity`.
   - Guardar salas válidas cubriendo el 100 % de aptos (`PUT .../salas`), aprobar como `aprobador_digep` (`POST .../salas/aprobar`) y publicar como `comite_central` (`POST .../salas/publicar`).
   - Verificar `huellaEntrega` generada y lista para la Spec 005.

5. **Consulta del postulante (`postulante`)**
   - Iniciar sesión como `postulante1` y abrir la sección **Orden de mérito** en el menú lateral.
   - Verificar visualización del desglose (nota, PPP, fórmula, puntaje final), puesto, sala, horario en hora de Lima y número de turno, en los temas claro, oscuro y alto contraste (360 px y 1280 px).

## Referencias

- Modelo de datos y migraciones: [data-model.md](./data-model.md)
- Contrato OpenAPI: [contracts/api.openapi.yaml](./contracts/api.openapi.yaml)
- Decisiones técnicas: [research.md](./research.md)
