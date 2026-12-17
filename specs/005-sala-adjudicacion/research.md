# Research & Technical Decisions — Spec 005 (Sala de adjudicación en tiempo real, actas y cierre)

**Branch**: `005-sala-adjudicacion` | **Date**: 2026-12-17

Alineado directamente con [Arquitectura-SERUMS-HA-4k.drawio](../../Arquitectura-SERUMS-HA-4k.drawio) y la Constitución v1.2.0.

## 1. Difusión en tiempo real para 4 000 usuarios concurrentes sin Redis ni NATS (FR-008, RNF-02, RNF-04)

- **Decision**: Usar **Server-Sent Events (SSE)** en Go (`GET /api/v1/salas/{salaId}/eventos`, `text/event-stream`, `Cache-Control: private, no-store`, `X-Accel-Buffering: no`) respaldado por un **Hub en memoria por instancia de API** sincronizado entre las 3 VMs mediante **PostgreSQL `LISTEN/NOTIFY`** sobre el canal `sala_eventos` y respaldado por la tabla append-only `evento_sala` para reconexión sin pérdida mediante cabecera `Last-Event-ID`. Si el canal SSE se interrumpe, el cliente React conmuta automáticamente a polling cada 5 s (`≤ 7 s`, RNF-04).
- **Rationale**: Es la decisión exacta de `Arquitectura-SERUMS-HA-4k.drawio` ("Se eliminaron Valkey, Sentinel y NATS JetStream: a esta escala PostgreSQL cubre caché, sesiones y cola"). Cada conexión SSE en Go consume ~4–8 KB de memoria, por lo que una sola instancia Go soporta > 4 000 espectadores con < 64 MB de RAM y latencia de difusión < 100 ms (< 1 s p95 exigido por RNF-04). Costo USD 0 y cero dependencias externas nuevas.
- **Alternatives considered**:
  - WebSockets + Redis Pub/Sub: rechazado porque la sala es predominantemente 1→N (difusión) con comandos puntuales 1→1 por HTTP `POST`, y Redis añade otro clúster stateful a mantener (viola Principio V y contradice el diagrama oficial).

## 2. Transacción atómica e idempotente de adjudicación (FR-004 a FR-007, Principio I, RNF-01, RNF-03)

- **Decision**: Materializar el inventario vivo de vacantes de cada fase en `cupo_plaza` (`disponibles >= 0`, `disponibles <= total`). En cada `POST /api/v1/salas/{salaId}/adjudicar`, ejecutar una única transacción PostgreSQL que:
  1. Comprueba idempotencia por `(sala_id, turno_id, clave_idempotencia)` — si ya existe adjudicación para ese turno con esa clave, devuelve la constancia existente inmediatamente.
  2. Bloquea en orden fijo (`sala_viva` → `estado_turno_sala` → `cupo_plaza`) con `SELECT ... FOR UPDATE` para impedir deadlocks y condiciones de carrera.
  3. Valida en servidor: `sala.estado = 'ABIERTA'`, `sala.turno_actual = turno.numero_turno`, `turno.estado = 'EN_CURSO'`, `clock_timestamp() <= turno.vence_en`, titular autenticado (o `registrador` en contingencia con motivo), `intentos < intentos_por_turno`, profesión coincidente, y restricción FF.AA./PNP (`nacio_en_extranjero = true` bloquea instituciones cuya categoría/nombre corresponda a FF.AA. o PNP).
  4. Si `cupo_plaza.disponibles == 0`: incrementa `intentos` en `estado_turno_sala`, registra el evento `INTENTO_AGOTADO` en `evento_sala` y devuelve `409 PLAZA_AGOTADA` (si alcanza el límite de intentos, cierra el turno en `SIN_ADJUDICAR` para que el Conductor avance).
  5. Si `disponibles > 0`: decrementa `disponibles = disponibles - 1`, inserta `adjudicacion` (con `UNIQUE(programa_id, expediente_id)`), marca `estado_turno_sala = 'ADJUDICADO'`, inserta el evento encadenado por SHA-256 en `evento_sala`, emite `pg_notify('sala_eventos', ...)`, y registra en `auditoria`.
- **Rationale**: Garantiza matemáticamente 0 adjudicaciones duplicadas, 0 fuera de turno y 0 confirmaciones perdidas (RNF-01) con tiempo de transacción < 15 ms (< 200 ms p95, RNF-03).

## 3. Reloj oficial del servidor y accesibilidad WCAG 2.2 AA (FR-003, FR-014, RNF-14)

- **Decision**: El servidor almacena `vence_en timestamptz` en `estado_turno_sala` usando `clock_timestamp() + tiempo_turno_segundos` y entrega `ahoraServidor` + `venceEn` en cada snapshot y evento SSE. El cliente calcula el desfase de reloj una sola vez y anuncia los hitos del temporizador y cambios de turno en regiones `aria-live="polite"` / `aria-live="assertive"`. El Conductor puede ejecutar `POST /salas/{salaId}/ampliar-tiempo` (con motivo obligatorio) que suma segundos a `vence_en`, lo difunde por SSE y lo audita.
- **Rationale**: El dispositivo del postulante nunca es fuente de verdad (Principio I) y cumple RSGTD 001-2025-PCM/SGTD / WCAG 2.2 AA (RNF-14).

## 4. Bitácora encadenada, actas no cualificadas y control posterior (FR-009 a FR-012)

- **Decision**: `evento_sala` encadena cada evento con `hash = SHA-256(hash_anterior | sala_id | secuencia | tipo | ocurrido_en | actor | payload_canonico)`. Al cerrar la sala (solo si 0 turnos quedan `PENDIENTE` o `EN_CURSO`), se genera `acta_sala` inmutable con totales conciliados, `hash_final` de la bitácora y rótulo explícito `"FIRMA NO CUALIFICADA — PROTOTIPO ACADÉMICO SERUMS"`. Las acciones post-adjudicación (`NULA` por `comite_central`; `ABANDONO`/`RENUNCIA_INJUSTIFICADA` por `coordinador_regional`) nunca alteran `evento_sala` ni borran la adjudicación original: actualizan estado auditable e insertan en `inhabilitacion_serums` (3 o 2 procesos).
- **Rationale**: Cumple Instructivo 10.2.7, num. 12, 13.4, Ley 27269 (rotulación no cualificada) y Ley 25323 (no eliminación de evidencia archivística).

## 5. Topología de despliegue alineada al diagrama (CDN Cloudflare + 3 VMs OCI)

- **Decision**:
  - **Frontend estático (SPA React/Vite):** servido desde el **CDN de Cloudflare** (assets con hash inmutable, costo USD 0, cero carga estática sobre OCI).
  - **Capa dinámica en las 3 VMs de OCI:** replicar el binario **API Go (BFF + hub SSE)** en las 3 VMs apuntando al clúster **PostgreSQL 17 + Patroni + etcd (3 nodos)** vía **HAProxy**, de modo que las 3 instancias compartan estado y eventos en vivo mediante `LISTEN/NOTIFY` y toleren la caída de un nodo en ≤ 30 s sin perder confirmaciones.
- **Rationale**: Alinea al máximo el despliegue real con `Arquitectura-SERUMS-HA-4k.drawio` manteniendo costo USD 0 y permitiendo ejecutar la prueba de carga de 4 000 espectadores + failover HA durante carga (SC-003).
