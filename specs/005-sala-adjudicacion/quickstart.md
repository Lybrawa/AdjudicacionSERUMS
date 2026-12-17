# Quickstart & Validation Guide — Spec 005

**Branch**: `005-sala-adjudicacion` | **Date**: 2026-12-17

## Prerrequisitos

- PostgreSQL 17 con migraciones `00001`–`00024` aplicadas (`go run ./cmd/migrate`).
- Un proceso sintético con programa de salas publicado en la **Spec 004** (`programa_adjudicacion.estado = 'PUBLICADO'`).
- Usuarios sintéticos con roles `conductor_sala`, `registrador`, `postulante`, `veedor`, `comite_central` y `coordinador_regional`.

## 1. Pruebas automatizadas, integridad concurrente y puertas de calidad

### Backend (cobertura ≥ 90 % por paquete + PostgreSQL 17 real)
```powershell
cd backend
go test -v -cover ./internal/adjudicacion/... ./internal/httpapi -run TestSala
go test -v ./tests/integration -run TestAdjudicacionConcurrencia
```

### Frontend (Vitest ≥ 90 % por carpeta + diseño 002 + WCAG 2.2 AA)
```powershell
cd frontend
npm run verificar:diseno
npm run test:cobertura
npm run build
```

## 2. Recorrido de validación funcional E2E

1. **Apertura y llamado estricto (`conductor_sala`)**:
   - `POST /api/v1/salas/{salaId}/abrir` verifica la huella de la 004 y materializa `cupo_plaza`.
   - `POST /api/v1/salas/{salaId}/llamar` activa el turno 1 con vencimiento oficial `clock_timestamp() + tiempo_turno_segundos`.
   - Verificar que un postulante del turno 2 recibe `403` al intentar adjudicar.
2. **Adjudicación atómica e idempotente (`postulante`)**:
   - Enviar 20 peticiones concurrentes por la última vacante (`disponibles = 1`) → exactamente 1 gana, 0 duplicados y `disponibles = 0`.
   - Reenviar la petición ganadora con la misma `Idempotency-Key` → devuelve la misma constancia sin descontar otra vacante.
   - Comprobar bloqueo `403` para un postulante con `nacio_en_extranjero = SI` intentando adjudicar una plaza FF.AA./PNP.
3. **Contingencia (`registrador`) y accesibilidad (`conductor_sala`)**:
   - Ampliar tiempo (`POST .../ampliar-tiempo`) con motivo obligatorio y comprobar difusión SSE ≤ 1 s.
   - Registrar desistimiento o adjudicación por contingencia desde `registrador` con motivo obligatorio.
   - Agotar 2 llamados sin respuesta y declarar `AUSENTE` irreversible.
4. **Cierre, acta y control posterior (`conductor_sala`, `comite_central`, `coordinador_regional`)**:
   - Cerrar sala (`POST .../cerrar`) al llegar a 0 turnos pendientes → verificar `acta_sala`, cadena de hashes de `evento_sala` y rótulo de firma no cualificada.
   - Declarar `NULA` como `comite_central` y registrar `ABANDONO` (3 procesos) como `coordinador_regional`, comprobando que `evento_sala` permanece intacta.
5. **Prueba de carga 4 000 espectadores SSE + failover HA (OCI)**:
   - Ejecutar script k6 / Go contra las 3 VMs de OCI (API replicada + Patroni/HAProxy + frontend en CDN de Cloudflare) validando RNF-02 (4 000 conexiones, ≥ 99,9 % estables), RNF-03 (< 200 ms p95), RNF-04 (≤ 1 s SSE / ≤ 7 s polling) y RNF-05 (failover ≤ 30 s, 0 confirmaciones perdidas).

## Referencias

- Arquitectura objetivo: [Arquitectura-SERUMS-HA-4k.drawio](../../Arquitectura-SERUMS-HA-4k.drawio)
- Modelo de datos: [data-model.md](./data-model.md)
- Contrato OpenAPI: [contracts/api.openapi.yaml](./contracts/api.openapi.yaml)
- Decisiones técnicas: [research.md](./research.md)
