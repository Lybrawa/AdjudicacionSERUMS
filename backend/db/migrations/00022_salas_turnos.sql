-- +goose Up
CREATE TABLE conductor_sala_habilitado (
  usuario text PRIMARY KEY CHECK (length(btrim(usuario)) > 0),
  nombre text NOT NULL CHECK (length(btrim(nombre)) > 0),
  habilitado boolean NOT NULL DEFAULT true
);

INSERT INTO conductor_sala_habilitado (usuario, nombre, habilitado) VALUES
  ('conductor1', 'Conductor de Sala 1 (Sintético)', true),
  ('conductor2', 'Conductor de Sala 2 (Sintético)', true),
  ('conductor3', 'Conductor de Sala 3 (Sintético)', true)
ON CONFLICT DO NOTHING;

CREATE TABLE programa_adjudicacion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id uuid NOT NULL REFERENCES proceso (id),
  fase text NOT NULL CHECK (fase IN ('REMUNERADA', 'EQUIVALENTE')),
  calculo_id uuid NOT NULL UNIQUE REFERENCES calculo_merito (id),
  estado text NOT NULL CHECK (estado IN ('BORRADOR', 'APROBADO', 'PUBLICADO')),
  programado_por text NOT NULL,
  actualizado_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  aprobado_por text,
  aprobado_en timestamptz,
  resolucion_aprobacion text,
  publicado_por text,
  publicado_en timestamptz,
  huella_entrega text,
  CHECK (aprobado_por IS NULL OR aprobado_por <> programado_por)
);

CREATE TABLE sala_programada (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  programa_id uuid NOT NULL REFERENCES programa_adjudicacion (id) ON DELETE CASCADE,
  profesion text NOT NULL,
  nombre text NOT NULL CHECK (length(btrim(nombre)) > 0),
  puesto_desde integer NOT NULL CHECK (puesto_desde >= 1),
  puesto_hasta integer NOT NULL CHECK (puesto_hasta >= puesto_desde),
  inicio timestamptz NOT NULL,
  fin timestamptz NOT NULL CHECK (fin > inicio),
  conductor_usuario text NOT NULL REFERENCES conductor_sala_habilitado (usuario)
);

CREATE INDEX sala_programada_programa ON sala_programada (programa_id, profesion, puesto_desde);

CREATE TABLE turno_adjudicacion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  programa_id uuid NOT NULL REFERENCES programa_adjudicacion (id) ON DELETE CASCADE,
  sala_id uuid NOT NULL REFERENCES sala_programada (id) ON DELETE CASCADE,
  posicion_id uuid NOT NULL REFERENCES posicion_merito (id),
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  usuario text NOT NULL,
  profesion text NOT NULL,
  puesto_merito integer NOT NULL CHECK (puesto_merito >= 1),
  numero_turno integer NOT NULL CHECK (numero_turno >= 1),
  UNIQUE (programa_id, expediente_id),
  UNIQUE (sala_id, numero_turno)
);

CREATE INDEX turno_adjudicacion_usuario ON turno_adjudicacion (programa_id, usuario);

CREATE TABLE aviso_merito (
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  fase text NOT NULL CHECK (fase IN ('REMUNERADA', 'EQUIVALENTE')),
  evento text NOT NULL CHECK (evento IN ('MERITO_PUBLICADO', 'TURNO_PUBLICADO')),
  intentos integer NOT NULL DEFAULT 0,
  enviado_en timestamptz,
  proximo_intento timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (expediente_id, fase, evento)
);

GRANT SELECT ON conductor_sala_habilitado TO serums_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON sala_programada TO serums_api;
GRANT SELECT, INSERT, UPDATE ON programa_adjudicacion, aviso_merito TO serums_api;
GRANT SELECT, INSERT ON turno_adjudicacion TO serums_api;

-- +goose Down
DROP TABLE aviso_merito, turno_adjudicacion, sala_programada, programa_adjudicacion, conductor_sala_habilitado;
