-- +goose Up
CREATE TABLE dictamen_inscripcion (
  expediente_id uuid PRIMARY KEY REFERENCES expediente_inscripcion (id),
  asignacion_id uuid NOT NULL REFERENCES asignacion_inscripcion(id),
  registrado_en timestamptz NOT NULL,
  resultado text NOT NULL CHECK (resultado IN ('APTO','NO_APTO')),
  causal text,
  fundamento text,
  ppp text,
  clave text NOT NULL,
  CHECK ((resultado='APTO' AND ppp IS NOT NULL AND causal IS NULL AND fundamento IS NULL)
     OR (resultado='NO_APTO' AND ppp IS NULL AND causal IS NOT NULL AND fundamento IS NOT NULL))
);
GRANT SELECT, INSERT ON dictamen_inscripcion TO serums_api;

-- +goose Down
DROP TABLE dictamen_inscripcion;
