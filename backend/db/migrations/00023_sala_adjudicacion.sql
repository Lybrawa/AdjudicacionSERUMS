-- +goose Up
CREATE TABLE cupo_plaza (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id uuid NOT NULL REFERENCES proceso (id),
  fase text NOT NULL CHECK (fase IN ('REMUNERADA', 'EQUIVALENTE')),
  codigo_renipress text NOT NULL REFERENCES establecimiento (codigo_renipress),
  profesion_codigo text NOT NULL REFERENCES profesion (codigo),
  institucion_id text NOT NULL REFERENCES institucion (id),
  es_ffaa_pnp boolean NOT NULL DEFAULT false,
  grado_dificultad text NOT NULL,
  total integer NOT NULL CHECK (total > 0),
  disponibles integer NOT NULL CHECK (disponibles >= 0 AND disponibles <= total),
  UNIQUE (proceso_id, fase, codigo_renipress, profesion_codigo)
);

CREATE INDEX cupo_plaza_profesion ON cupo_plaza (proceso_id, fase, profesion_codigo);

CREATE TABLE sala_viva (
  sala_id uuid PRIMARY KEY REFERENCES sala_programada (id),
  programa_id uuid NOT NULL REFERENCES programa_adjudicacion (id),
  proceso_id uuid NOT NULL REFERENCES proceso (id),
  fase text NOT NULL CHECK (fase IN ('REMUNERADA', 'EQUIVALENTE')),
  profesion text NOT NULL,
  estado text NOT NULL CHECK (estado IN ('PROGRAMADA', 'ABIERTA', 'PAUSADA', 'CERRADA')),
  turno_actual integer NOT NULL DEFAULT 0 CHECK (turno_actual >= 0),
  abierta_en timestamptz,
  cerrada_en timestamptz,
  motivo_pausa text,
  ultima_secuencia bigint NOT NULL DEFAULT 0,
  ultimo_hash text NOT NULL DEFAULT repeat('0', 64)
);

CREATE TABLE estado_turno_sala (
  turno_id uuid PRIMARY KEY REFERENCES turno_adjudicacion (id),
  sala_id uuid NOT NULL REFERENCES sala_viva (sala_id),
  numero_turno integer NOT NULL CHECK (numero_turno >= 1),
  estado text NOT NULL CHECK (estado IN ('PENDIENTE', 'EN_CURSO', 'ADJUDICADO', 'DESISTIDO', 'AUSENTE')),
  llamados integer NOT NULL DEFAULT 0 CHECK (llamados >= 0),
  intentos integer NOT NULL DEFAULT 0 CHECK (intentos >= 0),
  iniciado_en timestamptz,
  vence_en timestamptz,
  ampliaciones_segundos integer NOT NULL DEFAULT 0,
  resuelto_en timestamptz,
  UNIQUE (sala_id, numero_turno)
);

CREATE INDEX estado_turno_sala_orden ON estado_turno_sala (sala_id, numero_turno);

CREATE TABLE adjudicacion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  programa_id uuid NOT NULL REFERENCES programa_adjudicacion (id),
  sala_id uuid NOT NULL REFERENCES sala_viva (sala_id),
  turno_id uuid NOT NULL UNIQUE REFERENCES estado_turno_sala (turno_id),
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  usuario text NOT NULL,
  cupo_id uuid NOT NULL REFERENCES cupo_plaza (id),
  clave_idempotencia text NOT NULL,
  modo text NOT NULL CHECK (modo IN ('AUTONOMO', 'CONTINGENCIA')),
  registrador_usuario text,
  motivo_contingencia text,
  estado text NOT NULL DEFAULT 'VIGENTE' CHECK (estado IN ('VIGENTE', 'NULA', 'RENUNCIA_INJUSTIFICADA', 'ABANDONO')),
  huella_constancia text NOT NULL,
  adjudicado_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  UNIQUE (programa_id, expediente_id),
  UNIQUE (turno_id, clave_idempotencia),
  CHECK ((modo = 'AUTONOMO' AND registrador_usuario IS NULL) OR (modo = 'CONTINGENCIA' AND registrador_usuario IS NOT NULL AND length(btrim(COALESCE(motivo_contingencia, ''))) >= 5))
);

CREATE TABLE evento_sala (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sala_id uuid NOT NULL REFERENCES sala_viva (sala_id),
  secuencia bigint NOT NULL CHECK (secuencia >= 1),
  tipo text NOT NULL,
  actor text NOT NULL,
  rol text NOT NULL,
  payload jsonb NOT NULL,
  ocurrido_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  hash_anterior text NOT NULL,
  hash text NOT NULL,
  UNIQUE (sala_id, secuencia)
);

CREATE INDEX evento_sala_sse ON evento_sala (sala_id, id);

GRANT SELECT, INSERT, UPDATE ON cupo_plaza, sala_viva, estado_turno_sala, adjudicacion TO serums_api;
GRANT SELECT, INSERT ON evento_sala TO serums_api;
GRANT USAGE, SELECT ON SEQUENCE evento_sala_id_seq TO serums_api;

-- +goose Down
DROP TABLE evento_sala, adjudicacion, estado_turno_sala, sala_viva, cupo_plaza;
