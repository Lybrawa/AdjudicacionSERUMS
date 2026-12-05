-- +goose Up
-- Rol con el que se conecta la API. Si ya existe (entorno local con init.sh) no se toca.
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'serums_api') THEN
    CREATE ROLE serums_api NOLOGIN;
  END IF;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA public TO serums_api;

CREATE TABLE institucion (
  id                 text PRIMARY KEY,
  nombre             text NOT NULL,
  nombre_normalizado text NOT NULL,
  tipo               text NOT NULL
);

CREATE TABLE ubigeo (
  codigo                   char(6) PRIMARY KEY CHECK (codigo ~ '^[0-9]{6}$'),
  departamento             text NOT NULL,
  provincia                text NOT NULL,
  distrito                 text NOT NULL,
  departamento_normalizado text NOT NULL,
  provincia_normalizada    text NOT NULL,
  distrito_normalizado     text NOT NULL
);

CREATE TABLE establecimiento (
  codigo_renipress text PRIMARY KEY,
  nombre           text NOT NULL,
  ubigeo           char(6) NOT NULL REFERENCES ubigeo (codigo),
  institucion_id   text NOT NULL REFERENCES institucion (id)
);

CREATE TABLE profesion (
  codigo             text PRIMARY KEY,
  nombre             text NOT NULL,
  nombre_normalizado text NOT NULL
);

CREATE TABLE grado_dificultad (
  codigo text PRIMARY KEY CHECK (codigo IN ('GD-1', 'GD-2', 'GD-3', 'GD-4', 'GD-5'))
);

CREATE TABLE clave_regla (
  clave       text PRIMARY KEY,
  tipo_valor  text NOT NULL,
  obligatoria boolean NOT NULL,
  descripcion text NOT NULL
);

GRANT SELECT ON institucion, ubigeo, establecimiento, profesion, grado_dificultad, clave_regla TO serums_api;

-- +goose Down
DROP TABLE clave_regla, grado_dificultad, profesion, establecimiento, ubigeo, institucion;
