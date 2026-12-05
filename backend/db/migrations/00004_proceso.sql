-- +goose Up
CREATE TYPE estado_proceso AS ENUM (
  'EN_PREPARACION', 'LISTO_PARA_CONVOCAR', 'EN_CORRECCION', 'INTEGRIDAD_COMPROMETIDA'
);

CREATE TABLE proceso (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  anio          smallint NOT NULL CHECK (anio BETWEEN 2000 AND 2100),
  periodo       text NOT NULL CHECK (periodo IN ('I', 'II')),
  estado        estado_proceso NOT NULL DEFAULT 'EN_PREPARACION',
  estado_previo estado_proceso,
  version       integer NOT NULL DEFAULT 1,
  creado_por    text NOT NULL,
  creado_en     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT proceso_unico UNIQUE (anio, periodo)                -- RN-001
);

GRANT SELECT, INSERT, UPDATE ON proceso TO serums_api;

-- +goose Down
DROP TABLE proceso;
DROP TYPE estado_proceso;
