-- +goose Up
CREATE TABLE revisor_inscripcion (
  usuario text PRIMARY KEY CHECK (length(btrim(usuario)) > 0),
  habilitado boolean NOT NULL DEFAULT true
);
CREATE TABLE asignacion_inscripcion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  revisor text NOT NULL REFERENCES revisor_inscripcion (usuario),
  asignada_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  terminada_en timestamptz,
  motivo text,
  clave text,
  UNIQUE (expediente_id, clave)
);
CREATE UNIQUE INDEX asignacion_inscripcion_activa ON asignacion_inscripcion (expediente_id) WHERE terminada_en IS NULL;
CREATE INDEX asignacion_inscripcion_carga ON asignacion_inscripcion (revisor, expediente_id) WHERE terminada_en IS NULL;
CREATE TABLE revision_pdf_inscripcion (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  asignacion_id uuid NOT NULL REFERENCES asignacion_inscripcion (id),
  documento_id uuid NOT NULL REFERENCES documento_inscripcion (id),
  decision text NOT NULL CHECK (decision IN ('CONFORME','OBSERVADO')),
  causal text,
  detalle text,
  clave text NOT NULL,
  UNIQUE (asignacion_id, clave),
  CHECK ((decision='CONFORME' AND causal IS NULL AND detalle IS NULL) OR
         (decision='OBSERVADO' AND causal IS NOT NULL AND detalle IS NOT NULL))
);
CREATE INDEX revision_inscripcion_ultima ON revision_pdf_inscripcion (asignacion_id,documento_id,id DESC);
CREATE TABLE devolucion_inscripcion (
  expediente_id uuid PRIMARY KEY REFERENCES expediente_inscripcion (id),
  asignacion_id uuid NOT NULL REFERENCES asignacion_inscripcion (id),
  registrada_en timestamptz NOT NULL,
  clave text NOT NULL
);
GRANT SELECT ON revisor_inscripcion TO serums_api;
GRANT SELECT, INSERT, UPDATE ON asignacion_inscripcion TO serums_api;
GRANT SELECT, INSERT ON revision_pdf_inscripcion, devolucion_inscripcion TO serums_api;
GRANT USAGE, SELECT ON SEQUENCE revision_pdf_inscripcion_id_seq TO serums_api;

-- +goose Down
DROP TABLE devolucion_inscripcion, revision_pdf_inscripcion, asignacion_inscripcion, revisor_inscripcion;
