-- +goose Up
-- Oferta de plazas versionada (data-model.md "Oferta", R-04, RN-015).
CREATE TABLE oferta_version (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id    uuid NOT NULL REFERENCES proceso (id),
  numero        integer NOT NULL CHECK (numero >= 1),
  ambito        text NOT NULL,                       -- NACIONAL o el id de la institución (historia 6)
  estado        text NOT NULL CHECK (estado IN ('BORRADOR', 'APROBADA', 'DEVUELTA', 'REEMPLAZADA')),
  origen        text NOT NULL DEFAULT 'NORMAL' CHECK (origen IN ('NORMAL', 'CORRECCION', 'RESTAURACION')),
  reapertura_id uuid,
  carga_id      uuid REFERENCES carga (id),
  creado_por    text NOT NULL,
  creado_en     timestamptz NOT NULL DEFAULT now(),
  aprobado_por  text,
  aprobado_en   timestamptz,
  resolucion    text,
  observaciones text,
  CONSTRAINT oferta_numero_unico UNIQUE (proceso_id, ambito, numero),
  CONSTRAINT oferta_aprobacion CHECK (estado <> 'APROBADA' OR (aprobado_por IS NOT NULL AND aprobado_en IS NOT NULL
                                                                AND resolucion IS NOT NULL)),       -- RN-009
  CONSTRAINT oferta_autor_no_aprueba CHECK (aprobado_por IS NULL OR aprobado_por <> creado_por)  -- RN-010
);
-- Solo una versión no reemplazada por proceso y ámbito.
CREATE UNIQUE INDEX oferta_vigente_unica ON oferta_version (proceso_id, ambito) WHERE estado <> 'REEMPLAZADA';

CREATE TABLE plaza (
  oferta_version_id uuid NOT NULL REFERENCES oferta_version (id),
  fila_origen       integer NOT NULL,
  institucion_id    text NOT NULL REFERENCES institucion (id),                 -- RN-008
  codigo_renipress  text NOT NULL REFERENCES establecimiento (codigo_renipress),
  ubigeo            char(6) NOT NULL REFERENCES ubigeo (codigo),
  profesion_codigo  text NOT NULL REFERENCES profesion (codigo),
  modalidad         text NOT NULL CHECK (modalidad IN ('REMUNERADA', 'EQUIVALENTE')),   -- RN-007
  grado_dificultad  text NOT NULL REFERENCES grado_dificultad (codigo),
  cantidad          integer NOT NULL CHECK (cantidad > 0),
  CONSTRAINT plaza_unica UNIQUE (oferta_version_id, codigo_renipress, profesion_codigo, modalidad)   -- RN-021
);

GRANT SELECT, INSERT, UPDATE ON oferta_version TO serums_api;
GRANT SELECT, INSERT ON plaza TO serums_api;

-- +goose Down
DROP TABLE plaza, oferta_version;
