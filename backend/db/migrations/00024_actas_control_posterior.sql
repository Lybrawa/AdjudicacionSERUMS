-- +goose Up
CREATE TABLE acta_sala (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  sala_id uuid NOT NULL UNIQUE REFERENCES sala_viva (sala_id),
  total_turnos integer NOT NULL CHECK (total_turnos >= 0),
  adjudicados integer NOT NULL CHECK (adjudicados >= 0),
  desistidos integer NOT NULL CHECK (desistidos >= 0),
  ausentes integer NOT NULL CHECK (ausentes >= 0),
  hash_bitacora_final text NOT NULL,
  huella_acta text NOT NULL,
  rotulo_firma text NOT NULL DEFAULT 'FIRMA NO CUALIFICADA — PROTOTIPO ACADÉMICO SERUMS',
  firmantes jsonb NOT NULL,
  cerrada_por text NOT NULL,
  emitida_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  CHECK (total_turnos = adjudicados + desistidos + ausentes)
);

CREATE TABLE control_posterior_adjudicacion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  adjudicacion_id uuid NOT NULL REFERENCES adjudicacion (id),
  tipo text NOT NULL CHECK (tipo IN ('NULIDAD', 'ABANDONO', 'RENUNCIA_INJUSTIFICADA')),
  resolucion text NOT NULL CHECK (length(btrim(resolucion)) >= 3),
  motivo text NOT NULL CHECK (length(btrim(motivo)) >= 5),
  registrado_por text NOT NULL,
  rol text NOT NULL,
  registrado_en timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE inhabilitacion_serums (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  usuario text NOT NULL,
  tipo_documento text NOT NULL,
  numero_documento text NOT NULL,
  proceso_origen_id uuid NOT NULL REFERENCES proceso (id),
  causal text NOT NULL CHECK (causal IN ('ABANDONO', 'RENUNCIA_INJUSTIFICADA', 'NULIDAD_FALSEDAD')),
  procesos_inhabilitacion integer NOT NULL CHECK (procesos_inhabilitacion >= 1),
  control_id uuid NOT NULL REFERENCES control_posterior_adjudicacion (id),
  registrada_en timestamptz NOT NULL DEFAULT clock_timestamp()
);

GRANT SELECT, INSERT ON acta_sala, control_posterior_adjudicacion, inhabilitacion_serums TO serums_api;

-- +goose Down
DROP TABLE inhabilitacion_serums, control_posterior_adjudicacion, acta_sala;
