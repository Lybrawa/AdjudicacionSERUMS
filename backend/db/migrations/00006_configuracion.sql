-- +goose Up
-- Configuración versionada del proceso (R-04, data-model.md "Configuración"). Cada versión es
-- inmutable: la API solo inserta, nunca actualiza ni borra.
CREATE TABLE configuracion_version (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id    uuid NOT NULL REFERENCES proceso (id),
  numero        integer NOT NULL CHECK (numero >= 1),
  motivo        text CHECK (numero = 1 OR length(btrim(motivo)) > 0),   -- RN-015
  origen        text NOT NULL DEFAULT 'NORMAL' CHECK (origen IN ('NORMAL', 'CORRECCION', 'RESTAURACION')),
  reapertura_id uuid,
  creado_por    text NOT NULL,
  creado_en     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT configuracion_numero_unico UNIQUE (proceso_id, numero)
);

CREATE TABLE regla_proceso (
  configuracion_version_id uuid NOT NULL REFERENCES configuracion_version (id),
  clave                    text NOT NULL REFERENCES clave_regla (clave),
  valor                    jsonb NOT NULL,
  norma                    text NOT NULL CHECK (length(btrim(norma)) > 0),   -- RN-003
  PRIMARY KEY (configuracion_version_id, clave)
);

-- Actividades del cronograma oficial (RN-048); se siembra desde db/seed/hitos_cronograma.csv.
CREATE TABLE hito_catalogo (
  codigo      text PRIMARY KEY,
  nombre      text NOT NULL,
  etapa       text NOT NULL CHECK (etapa IN ('CONVOCATORIA', 'INSCRIPCION', 'ADJUDICACION_REMUNERADA',
                                             'ADJUDICACION_EQUIVALENTE', 'INICIO_E_INDUCCION')),
  orden       integer NOT NULL UNIQUE,
  obligatorio boolean NOT NULL
);

CREATE TABLE hito_cronograma (
  configuracion_version_id uuid NOT NULL REFERENCES configuracion_version (id),
  hito                     text NOT NULL REFERENCES hito_catalogo (codigo),
  inicio                   timestamptz NOT NULL,
  fin                      timestamptz NOT NULL,
  PRIMARY KEY (configuracion_version_id, hito),
  CHECK (inicio < fin)
);

GRANT SELECT ON hito_catalogo TO serums_api;
GRANT SELECT, INSERT ON configuracion_version, regla_proceso, hito_cronograma TO serums_api;

-- +goose Down
DROP TABLE hito_cronograma, hito_catalogo, regla_proceso, configuracion_version;
