-- +goose Up
-- Publicación de huellas (R-21) e incidentes de integridad (R-22).
CREATE TABLE publicacion (
  proceso_id    uuid NOT NULL REFERENCES proceso (id),
  secuencia     integer NOT NULL CHECK (secuencia >= 1),
  tipo          text NOT NULL CHECK (tipo IN ('CIERRE', 'CORRECCION', 'INCIDENTE', 'INCIDENTE_RESUELTO')),
  contenido     jsonb NOT NULL,              -- la fila pública exacta
  contenido_txt text NOT NULL,               -- la misma fila en JSON canónico, tal como se publica
  hash_anterior char(64),
  hash          char(64) NOT NULL,
  firma         text NOT NULL,
  creada_en     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (proceso_id, secuencia),
  CHECK ((secuencia = 1) = (hash_anterior IS NULL))
);

-- +goose StatementBegin
CREATE FUNCTION publicacion_solo_insercion() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'las filas publicadas no se modifican ni se borran' USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER publicacion_inmutable BEFORE UPDATE OR DELETE OR TRUNCATE ON publicacion
  FOR EACH STATEMENT EXECUTE FUNCTION publicacion_solo_insercion();

CREATE TABLE publicacion_envio (
  id          bigserial PRIMARY KEY,
  proceso_id  uuid NOT NULL,
  secuencia   integer NOT NULL,
  intento     integer NOT NULL,
  resultado   text NOT NULL CHECK (resultado IN ('OK', 'ERROR')),
  commit_sha  text,
  detalle     text,
  ocurrido_en timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (proceso_id, secuencia) REFERENCES publicacion (proceso_id, secuencia)
);
CREATE INDEX publicacion_envio_fila ON publicacion_envio (proceso_id, secuencia, resultado);

CREATE TABLE incidente (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id            uuid NOT NULL REFERENCES proceso (id),
  detectado_en          timestamptz NOT NULL DEFAULT now(),
  origen                text NOT NULL,                          -- PERIODICA, PASO:<paso>, MANUAL
  elementos             text[] NOT NULL,
  estado_proceso_previo estado_proceso NOT NULL,
  hay_adjudicaciones    boolean NOT NULL DEFAULT false,
  evidencia             bytea NOT NULL,                         -- comprimida y cifrada (R-24)
  informe_impacto       jsonb NOT NULL DEFAULT '{}',
  estado                text NOT NULL DEFAULT 'ABIERTO'
                        CHECK (estado IN ('ABIERTO', 'RESTAURADO', 'ESPERANDO_RESOLUCION', 'RESUELTO')),
  fuente_restauracion   text CHECK (fuente_restauracion IN ('SNAPSHOT', 'ARCHIVO_ORIGINAL')),
  restaurado_por        text,
  restaurado_en         timestamptz,
  resolucion_numero     text,
  resolucion_descripcion text,
  resuelto_por          text,
  resuelto_en           timestamptz,
  CHECK (estado <> 'RESUELTO' OR (resolucion_numero IS NOT NULL AND resuelto_por IS NOT NULL))
);
-- Un solo incidente sin resolver por proceso a la vez.
CREATE UNIQUE INDEX incidente_abierto_unico ON incidente (proceso_id) WHERE estado IN ('ABIERTO', 'ESPERANDO_RESOLUCION');

CREATE TABLE aviso (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  rol_destino  text NOT NULL CHECK (rol_destino IN ('aprobador_digep', 'auditor')),
  proceso_id   uuid NOT NULL REFERENCES proceso (id),
  incidente_id uuid REFERENCES incidente (id),
  texto        text NOT NULL,
  creado_en    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE aviso_lectura (
  aviso_id uuid NOT NULL REFERENCES aviso (id),
  usuario  text NOT NULL,
  leido_en timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (aviso_id, usuario)
);

GRANT SELECT, INSERT ON publicacion, publicacion_envio, aviso, aviso_lectura TO serums_api;
GRANT SELECT, INSERT, UPDATE ON incidente TO serums_api;
GRANT USAGE, SELECT ON SEQUENCE publicacion_envio_id_seq TO serums_api;

-- +goose Down
DROP TABLE aviso_lectura, aviso, incidente, publicacion_envio, publicacion;
DROP FUNCTION publicacion_solo_insercion();
