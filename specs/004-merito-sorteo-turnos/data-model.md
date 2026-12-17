# Data Model — Spec 004 (Orden de mérito, sorteo verificable y programación de turnos)

**Branch**: `004-merito-sorteo-turnos` | **Date**: 2026-12-17

Se implementará mediante dos migraciones Goose incrementales sobre el esquema existente (`00001`–`00020`):
- `backend/db/migrations/00021_merito_sorteo.sql`
- `backend/db/migrations/00022_salas_turnos.sql`

---

## 1. Migración `00021_merito_sorteo.sql` (Cálculo, posiciones, sorteos y publicación)

### `calculo_merito`
Versión de cálculo de orden de mérito por proceso y fase (`REMUNERADA` | `EQUIVALENTE`).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador del cálculo |
| `proceso_id` | `uuid` | `NOT NULL REFERENCES proceso(id)` | Proceso SERUMS |
| `fase` | `text` | `NOT NULL CHECK (fase IN ('REMUNERADA','EQUIVALENTE'))` | Modalidad/fase |
| `entrega_id` | `uuid` | `NOT NULL REFERENCES entrega_inscripcion(id)` | Entrega congelada origen (003 para Remunerada) |
| `entrega_version` | `integer` | `NOT NULL` | Versión de la entrega conciliada |
| `configuracion_id` | `uuid` | `NOT NULL REFERENCES configuracion_version(id)` | Versión de reglas aplicada |
| `estado` | `text` | `NOT NULL CHECK (estado IN ('BORRADOR','APROBADO','PUBLICADO'))` | Máquina de estados |
| `total_aptos` | `integer` | `NOT NULL CHECK (total_aptos >= 0)` | Total de aptos conciliados |
| `total_no_aptos` | `integer` | `NOT NULL CHECK (total_no_aptos >= 0)` | Total de no aptos de la entrega |
| `empates_pendientes` | `integer` | `NOT NULL DEFAULT 0 CHECK (empates_pendientes >= 0)` | Grupos empatados sin sorteo |
| `huella_calculo` | `text` | `NOT NULL` | SHA-256 canónico de las posiciones calculadas |
| `calculado_por` | `text` | `NOT NULL` | Usuario Administrador funcional |
| `calculado_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Instante de cálculo |
| `aprobado_por` | `text` | `NULL` | Usuario Aprobador DIGEP (`CHECK (aprobado_por IS NULL OR aprobado_por <> calculado_por)`) |
| `aprobado_en` | `timestamptz` | `NULL` | Instante de aprobación |
| `resolucion_aprobacion` | `text` | `NULL` | Número de Resolución Directoral |
| `publicado_por` | `text` | `NULL` | Usuario Comité Central |
| `publicado_en` | `timestamptz` | `NULL` | Instante de publicación oficial |
| `huella_publicacion` | `text` | `NULL` | SHA-256 canónico de la instantánea publicada |

- **Unicidad**: `UNIQUE (proceso_id, fase, entrega_version)` (garantiza idempotencia de cálculo).

### `posicion_merito`
Detalle ordenado de cada postulante apto dentro de un `calculo_merito`.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador de posición |
| `calculo_id` | `uuid` | `NOT NULL REFERENCES calculo_merito(id)` | Cálculo al que pertenece |
| `expediente_id` | `uuid` | `NOT NULL REFERENCES expediente_inscripcion(id)` | Expediente apto de la 003 |
| `usuario` | `text` | `NOT NULL` | Usuario Keycloak del postulante |
| `profesion` | `text` | `NOT NULL` | Código de profesión |
| `tipo_documento` | `text` | `NOT NULL` | Tipo de documento (`DNI`, `CE`) |
| `documento_enmascarado` | `text` | `NOT NULL` | Documento enmascarado (`12****78`) |
| `nombre_completo` | `text` | `NOT NULL` | Apellidos y nombres desde padrón congelado |
| `nota_evaluacion` | `numeric(8,4)` | `NOT NULL` | Nota del padrón congelado |
| `ppp_verificado` | `numeric(8,4)` | `NOT NULL` | PPP acreditado por el Revisor en 003 |
| `bonificacion_aplicada` | `numeric(8,4)` | `NOT NULL DEFAULT 0` | Bonificación (0 en 2026-II) |
| `puntaje_final` | `numeric(10,4)` | `NOT NULL` | Puntaje final truncado a `decimales_puntaje` |
| `inscrito_en` | `timestamptz` | `NOT NULL` | Sello de tiempo oficial de inscripción (desempate) |
| `grupo_empate` | `text` | `NULL` | Clave determinista del grupo si hubo empate persistente |
| `puesto` | `integer` | `NOT NULL CHECK (puesto >= 1)` | Puesto estricto dentro de la profesión |
| `empate_pendiente` | `boolean` | `NOT NULL DEFAULT false` | `true` hasta que se ejecute el sorteo del grupo |
| `sorteo_acta_id` | `uuid` | `NULL` | Referencia al acta de sorteo si aplicó |

- **Unicidad**: `UNIQUE (calculo_id, expediente_id)` y `UNIQUE (calculo_id, profesion, puesto) DEFERRABLE INITIALLY DEFERRED`.
- **Índices**: `(calculo_id, profesion, puesto)`, `(calculo_id, usuario)`.

### `acta_sorteo_merito`
Registro inmutable de sorteo público verificable para resolver un grupo con empate persistente.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador del acta |
| `calculo_id` | `uuid` | `NOT NULL REFERENCES calculo_merito(id)` | Cálculo asociado |
| `profesion` | `text` | `NOT NULL` | Profesión del grupo empatado |
| `grupo_clave` | `text` | `NOT NULL` | Clave única del grupo empatado |
| `semilla_publica` | `text` | `NOT NULL CHECK (length(trim(semilla_publica)) >= 4)` | Semilla pública ingresada |
| `algoritmo` | `text` | `NOT NULL DEFAULT 'SHA256-SERUMS-V1'` | Versión del algoritmo determinista |
| `participantes` | `jsonb` | `NOT NULL` | Lista ordenada de `{expedienteId, documentoEnmascarado, nombreCompleto}` |
| `resultado` | `jsonb` | `NOT NULL` | Lista ordenada resultante con `{expedienteId, claveHash, ordenGrupo, puestoFinal}` |
| `huella_acta` | `text` | `NOT NULL` | SHA-256 del acta canónica |
| `ejecutado_por` | `text` | `NOT NULL` | Usuario Administrador funcional |
| `ejecutado_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Instante del sorteo |

- **Unicidad**: `UNIQUE (calculo_id, profesion, grupo_clave)` (impide re-sortear un grupo ya resuelto).

### `listado_merito_publicado`
Instantánea inmutable publicada por el Comité Central (aptos por orden de mérito y no aptos con causal, sin PII ni contactos).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador de publicación |
| `calculo_id` | `uuid` | `NOT NULL UNIQUE REFERENCES calculo_merito(id)` | Cálculo publicado |
| `proceso_id` | `uuid` | `NOT NULL REFERENCES proceso(id)` | Proceso |
| `fase` | `text` | `NOT NULL` | Fase publicada |
| `listado_aptos` | `jsonb` | `NOT NULL` | Instantánea de aptos enmascarados ordenados |
| `listado_no_aptos` | `jsonb` | `NOT NULL` | Instantánea de no aptos enmascarados con causal |
| `huella` | `text` | `NOT NULL` | SHA-256 canónico de ambos listados |
| `publicado_por` | `text` | `NOT NULL` | Usuario Comité Central |
| `publicado_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Instante de publicación |

---

## 2. Migración `00022_salas_turnos.sql` (Conductores, programa de adjudicación, salas y turnos)

### `conductor_sala_habilitado`
Catálogo de usuarios habilitados con rol `conductor_sala` (análogo a `revisor_inscripcion`).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `usuario` | `text` | `PRIMARY KEY` | Usuario Keycloak |
| `nombre` | `text` | `NOT NULL` | Nombre para mostrar en programa de salas |
| `habilitado` | `boolean` | `NOT NULL DEFAULT true` | Estado activo |

### `programa_adjudicacion`
Programa congelable de salas y turnos para una fase publicada del orden de mérito (entrega formal a la Spec 005).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador del programa |
| `proceso_id` | `uuid` | `NOT NULL REFERENCES proceso(id)` | Proceso |
| `fase` | `text` | `NOT NULL CHECK (fase IN ('REMUNERADA','EQUIVALENTE'))` | Fase |
| `calculo_id` | `uuid` | `NOT NULL UNIQUE REFERENCES calculo_merito(id)` | Orden de mérito publicado origen |
| `estado` | `text` | `NOT NULL CHECK (estado IN ('BORRADOR','APROBADO','PUBLICADO'))` | Máquina de estados |
| `programado_por` | `text` | `NOT NULL` | Usuario Administrador funcional |
| `actualizado_en` | `timestamptz` | `NOT NULL DEFAULT clock_timestamp()` | Última edición en borrador |
| `aprobado_por` | `text` | `NULL` | Usuario Aprobador DIGEP (`CHECK (aprobado_por IS NULL OR aprobado_por <> programado_por)`) |
| `aprobado_en` | `timestamptz` | `NULL` | Instante de aprobación |
| `resolucion_aprobacion` | `text` | `NULL` | Número de Resolución Directoral |
| `publicado_por` | `text` | `NULL` | Usuario Comité Central |
| `publicado_en` | `timestamptz` | `NULL` | Instante de publicación |
| `huella_entrega` | `text` | `NULL` | SHA-256 de salas + turnos congelados para Spec 005 |

### `sala_programada`
Sala de adjudicación por profesión dentro de un `programa_adjudicacion`.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador de sala |
| `programa_id` | `uuid` | `NOT NULL REFERENCES programa_adjudicacion(id) ON DELETE CASCADE` | Programa padre |
| `profesion` | `text` | `NOT NULL` | Código de profesión |
| `nombre` | `text` | `NOT NULL` | Nombre descriptivo (ej. `Medicina — Sala 1`) |
| `puesto_desde` | `integer` | `NOT NULL CHECK (puesto_desde >= 1)` | Primer puesto cubierto (inclusive) |
| `puesto_hasta` | `integer` | `NOT NULL CHECK (puesto_hasta >= puesto_desde)` | Último puesto cubierto (inclusive) |
| `inicio` | `timestamptz` | `NOT NULL` | Fecha y hora de inicio (interpretada en hora de Lima) |
| `fin` | `timestamptz` | `NOT NULL CHECK (fin > inicio)` | Fecha y hora de fin |
| `conductor_usuario` | `text` | `NOT NULL REFERENCES conductor_sala_habilitado(usuario)` | Conductor asignado |

### `turno_adjudicacion`
Asignación única e inmutable de cada postulante apto a una sala programada y número de turno.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Identificador del turno |
| `programa_id` | `uuid` | `NOT NULL REFERENCES programa_adjudicacion(id) ON DELETE CASCADE` | Programa |
| `sala_id` | `uuid` | `NOT NULL REFERENCES sala_programada(id) ON DELETE CASCADE` | Sala asignada |
| `posicion_id` | `uuid` | `NOT NULL REFERENCES posicion_merito(id)` | Posición de mérito |
| `expediente_id` | `uuid` | `NOT NULL REFERENCES expediente_inscripcion(id)` | Expediente del postulante |
| `usuario` | `text` | `NOT NULL` | Usuario del postulante |
| `profesion` | `text` | `NOT NULL` | Profesión |
| `puesto_merito` | `integer` | `NOT NULL` | Puesto en el orden de mérito |
| `numero_turno` | `integer` | `NOT NULL CHECK (numero_turno >= 1)` | Número de llamado consecutivo dentro de la sala |

- **Unicidad**:
  - `UNIQUE (programa_id, expediente_id)` (cero duplicados de postulante).
  - `UNIQUE (sala_id, numero_turno)` (cero turnos repetidos en una sala).

### `aviso_merito`
Constancia y cola de reintento de avisos simulados al correo autorizado (al publicar orden de mérito y al publicar turno).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `expediente_id` | `uuid` | `NOT NULL REFERENCES expediente_inscripcion(id)` | Expediente destinatario |
| `evento` | `text` | `NOT NULL CHECK (evento IN ('MERITO_PUBLICADO','TURNO_PUBLICADO'))` | Tipo de aviso |
| `fase` | `text` | `NOT NULL` | Fase |
| `intentos` | `integer` | `NOT NULL DEFAULT 0` | Reintentos realizados |
| `enviado_en` | `timestamptz` | `NULL` | Instante de envío exitoso |
| `proximo_intento` | `timestamptz` | `NOT NULL DEFAULT now()` | Próximo reintento |
| `PRIMARY KEY` | | `(expediente_id, fase, evento)` | Idempotencia de aviso |

---

## 3. Transiciones de estado

1. **Orden de mérito (`calculo_merito.estado`)**:
   - `BORRADOR` (tras cálculo; puede resolver sorteos pendientes) → `APROBADO` (solo `aprobador_digep` distinto de `calculado_por` y de los `ejecutado_por` de sorteos, con `empates_pendientes = 0` y número de RD) → `PUBLICADO` (solo `comite_central`; genera `listado_merito_publicado` y encola `aviso_merito`).
2. **Programa de adjudicación (`programa_adjudicacion.estado`)**:
   - `BORRADOR` (creación/edición de salas por `administrador_funcional` sobre mérito `PUBLICADO`) → `APROBADO` (solo `aprobador_digep` distinto de `programado_por`, con cobertura 100 %, 0 solapamientos, 0 conflictos de conductor y número de RD) → `PUBLICADO` (solo `comite_central`; materializa `turno_adjudicacion`, calcula `huella_entrega` y encola `aviso_merito`).
