# Data Model — Spec 005 (Sala de adjudicación en tiempo real, actas y cierre)

**Branch**: `005-sala-adjudicacion` | **Date**: 2026-12-17

Dos migraciones Goose incrementales sobre `00001`–`00022`:
- `backend/db/migrations/00023_sala_adjudicacion.sql`
- `backend/db/migrations/00024_actas_control_posterior.sql`

---

## 1. Migración `00023_sala_adjudicacion.sql` (Cupos, sala viva, turnos, adjudicaciones y bitácora)

### `cupo_plaza`
Inventario vivo de vacantes por proceso, fase, establecimiento y profesión (inicializado desde `plaza` de la oferta aprobada).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador de cupo |
| `proceso_id` | `uuid` | `NOT NULL REFERENCES proceso(id)` | Proceso |
| `fase` | `text` | `NOT NULL CHECK (fase IN ('REMUNERADA','EQUIVALENTE'))` | Modalidad |
| `codigo_renipress` | `text` | `NOT NULL REFERENCES establecimiento(codigo_renipress)` | Establecimiento |
| `profesion_codigo` | `text` | `NOT NULL REFERENCES profesion(codigo)` | Profesión |
| `institucion_id` | `text` | `NOT NULL REFERENCES institucion(id)` | Institución ofertante |
| `es_ffaa_pnp` | `boolean` | `NOT NULL DEFAULT false` | Restricción Instructivo 10.1.8 |
| `grado_dificultad` | `text` | `NOT NULL` | GD-1..GD-5 |
| `total` | `integer` | `NOT NULL CHECK (total > 0)` | Vacantes iniciales |
| `disponibles` | `integer` | `NOT NULL CHECK (disponibles >= 0 AND disponibles <= total)` | Vacantes restantes (decremento atómico) |

- **Unicidad**: `UNIQUE (proceso_id, fase, codigo_renipress, profesion_codigo)`.

### `sala_viva`
Estado operativo en vivo de cada `sala_programada` congelada de la 004.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `sala_id` | `uuid` | `PRIMARY KEY REFERENCES sala_programada(id)` | Sala congelada de la 004 |
| `programa_id` | `uuid` | `NOT NULL REFERENCES programa_adjudicacion(id)` | Programa origen |
| `proceso_id` | `uuid` | `NOT NULL REFERENCES proceso(id)` | Proceso |
| `fase` | `text` | `NOT NULL CHECK (fase IN ('REMUNERADA','EQUIVALENTE'))` | Fase |
| `profesion` | `text` | `NOT NULL` | Profesión de la sala |
| `estado` | `text` | `NOT NULL CHECK (estado IN ('PROGRAMADA','ABIERTA','PAUSADA','CERRADA'))` | Estado de la sala |
| `turno_actual` | `integer` | `NOT NULL DEFAULT 0 CHECK (turno_actual >= 0)` | Número de turno en curso (`0` si ninguno) |
| `abierta_en` | `timestamptz` | `NULL` | Hora oficial de apertura |
| `cerrada_en` | `timestamptz` | `NULL` | Hora oficial de cierre |
| `motivo_pausa` | `text` | `NULL` | Motivo cuando está `PAUSADA` |
| `ultima_secuencia` | `bigint` | `NOT NULL DEFAULT 0` | Última secuencia en `evento_sala` |
| `ultimo_hash` | `text` | `NOT NULL DEFAULT repeat('0', 64)` | Último hash de la cadena `evento_sala` |

### `estado_turno_sala`
Progreso en tiempo real de cada `turno_adjudicacion` dentro de su sala.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `turno_id` | `uuid` | `PRIMARY KEY REFERENCES turno_adjudicacion(id)` | Turno congelado de la 004 |
| `sala_id` | `uuid` | `NOT NULL REFERENCES sala_viva(sala_id)` | Sala viva |
| `numero_turno` | `integer` | `NOT NULL CHECK (numero_turno >= 1)` | Orden estricto 1..N |
| `estado` | `text` | `NOT NULL CHECK (estado IN ('PENDIENTE','EN_CURSO','ADJUDICADO','DESISTIDO','AUSENTE'))` | Estado del turno |
| `llamados` | `integer` | `NOT NULL DEFAULT 0 CHECK (llamados >= 0)` | Llamados realizados (hasta `numero_llamados`) |
| `intentos` | `integer` | `NOT NULL DEFAULT 0 CHECK (intentos >= 0)` | Intentos consumidos por plaza agotada |
| `iniciado_en` | `timestamptz` | `NULL` | Instante del llamado vigente |
| `vence_en` | `timestamptz` | `NULL` | Vencimiento oficial en reloj del servidor |
| `ampliaciones_segundos` | `integer` | `NOT NULL DEFAULT 0` | Total de segundos ampliados por accesibilidad |
| `resuelto_en` | `timestamptz` | `NULL` | Instante de cierre del turno |

- **Unicidad**: `UNIQUE (sala_id, numero_turno)`.

### `adjudicacion`
Constancia inmutable de plaza adjudicada (garantiza 0 duplicados por postulante/fase).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador de constancia |
| `programa_id` | `uuid` | `NOT NULL REFERENCES programa_adjudicacion(id)` | Programa |
| `sala_id` | `uuid` | `NOT NULL REFERENCES sala_viva(sala_id)` | Sala |
| `turno_id` | `uuid` | `NOT NULL UNIQUE REFERENCES estado_turno_sala(turno_id)` | Turno (1 adjudicación máx. por turno) |
| `expediente_id` | `uuid` | `NOT NULL REFERENCES expediente_inscripcion(id)` | Postulante |
| `usuario` | `text` | `NOT NULL` | Usuario Keycloak del postulante |
| `cupo_id` | `uuid` | `NOT NULL REFERENCES cupo_plaza(id)` | Plaza adjudicada |
| `clave_idempotencia` | `text` | `NOT NULL` | Clave de reintento seguro |
| `modo` | `text` | `NOT NULL CHECK (modo IN ('AUTONOMO','CONTINGENCIA'))` | Directo o por Registrador |
| `registrador_usuario` | `text` | `NULL` | Obligatorio si `modo = 'CONTINGENCIA'` |
| `motivo_contingencia` | `text` | `NULL` | Obligatorio si `modo = 'CONTINGENCIA'` |
| `estado` | `text` | `NOT NULL DEFAULT 'VIGENTE' CHECK (estado IN ('VIGENTE','NULA','RENUNCIA_INJUSTIFICADA','ABANDONO'))` | Estado legal |
| `huella_constancia` | `text` | `NOT NULL` | SHA-256 de la constancia inmutable |
| `adjudicado_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Sello oficial del servidor |

- **Unicidad**: `UNIQUE (programa_id, expediente_id)` y `UNIQUE (turno_id, clave_idempotencia)`.

### `evento_sala`
Bitácora append-only encadenada por hash y fuente de eventos SSE (`Last-Event-ID`).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `bigint` | `GENERATED ALWAYS AS IDENTITY PRIMARY KEY` | ID global del evento (`Last-Event-ID`) |
| `sala_id` | `uuid` | `NOT NULL REFERENCES sala_viva(sala_id)` | Sala |
| `secuencia` | `bigint` | `NOT NULL CHECK (secuencia >= 1)` | Secuencia contigua por sala |
| `tipo` | `text` | `NOT NULL` | `SALA_ABIERTA`, `TURNO_LLAMADO`, `TIEMPO_AMPLIADO`, `INTENTO_AGOTADO`, `PLAZA_ADJUDICADA`, `TURNO_DESISTIDO`, `TURNO_AUSENTE`, `SALA_PAUSADA`, `SALA_REANUDADA`, `SALA_CERRADA` |
| `actor` | `text` | `NOT NULL` | Usuario que originó el evento |
| `rol` | `text` | `NOT NULL` | Rol del actor |
| `payload` | `jsonb` | `NOT NULL` | Datos enmascarados (cero PII ni contactos) |
| `ocurrido_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Sello del servidor |
| `hash_anterior` | `text` | `NOT NULL` | Hash del evento previo de la sala |
| `hash` | `text` | `NOT NULL` | SHA-256 encadenado |

- **Unicidad**: `UNIQUE (sala_id, secuencia)`.

---

## 2. Migración `00024_actas_control_posterior.sql` (Actas, saldo Equivalente, nulidad e inhabilitaciones)

### `acta_sala`
Acta inmutable emitida al cerrar la sala (rotulada con firma no cualificada).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador del acta |
| `sala_id` | `uuid` | `NOT NULL UNIQUE REFERENCES sala_viva(sala_id)` | Una sola acta por sala |
| `total_turnos` | `integer` | `NOT NULL` | Total de turnos de la sala |
| `adjudicados` | `integer` | `NOT NULL` | Turnos adjudicados |
| `desistidos` | `integer` | `NOT NULL` | Turnos desistidos |
| `ausentes` | `integer` | `NOT NULL` | Turnos ausentes |
| `hash_bitacora_final` | `text` | `NOT NULL` | Último hash de `evento_sala` |
| `huella_acta` | `text` | `NOT NULL` | SHA-256 del acta canónica |
| `rotulo_firma` | `text` | `NOT NULL DEFAULT 'FIRMA NO CUALIFICADA — PROTOTIPO ACADÉMICO SERUMS'` | Rótulo normativo Ley 27269 |
| `firmantes` | `jsonb` | `NOT NULL` | Conductor, Registrador (si intervino), DIGEP |
| `cerrada_por` | `text` | `NOT NULL` | Conductor de sala |
| `emitida_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Instante de emisión |

### `control_posterior_adjudicacion`
Registro inmutable de nulidad (Comité Central) o incidencia regional (abandono / renuncia injustificada).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador |
| `adjudicacion_id` | `uuid` | `NOT NULL REFERENCES adjudicacion(id)` | Adjudicación afectada |
| `tipo` | `text` | `NOT NULL CHECK (tipo IN ('NULIDAD','ABANDONO','RENUNCIA_INJUSTIFICADA'))` | Tipo de acto |
| `resolucion` | `text` | `NOT NULL CHECK (length(btrim(resolucion)) >= 3)` | Número de resolución/sustento |
| `motivo` | `text` | `NOT NULL CHECK (length(btrim(motivo)) >= 5)` | Fundamento |
| `registrado_por` | `text` | `NOT NULL` | Comité Central o Coordinador regional |
| `rol` | `text` | `NOT NULL` | Rol del responsable |
| `registrado_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Instante |

### `inhabilitacion_serums`
Registro de impedimento para futuros procesos (Instructivo 13.4).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador |
| `usuario` | `text` | `NOT NULL` | Postulante inhabilitado |
| `tipo_documento` | `text` | `NOT NULL` | Tipo de documento |
| `numero_documento` | `text` | `NOT NULL` | Número de documento |
| `proceso_origen_id` | `uuid` | `NOT NULL REFERENCES proceso(id)` | Proceso donde ocurrió |
| `causal` | `text` | `NOT NULL CHECK (causal IN ('ABANDONO','RENUNCIA_INJUSTIFICADA','NULIDAD_FALSEDAD'))` | Causal |
| `procesos_inhabilitacion` | `integer` | `NOT NULL CHECK (procesos_inhabilitacion >= 1)` | `3` para abandono, `2` para renuncia injustificada |
| `control_id` | `uuid` | `NOT NULL REFERENCES control_posterior_adjudicacion(id)` | Acto que la originó |
| `registrada_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Instante |
