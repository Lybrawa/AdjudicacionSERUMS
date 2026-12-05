-- +goose Up
-- Huellas de integridad de cada cierre (data-model.md "Huella de integridad", R-12, RN-017, RN-035).
CREATE TABLE huella (
  proceso_id    uuid NOT NULL REFERENCES proceso (id),
  cierre        integer NOT NULL CHECK (cierre >= 1),
  elemento      text NOT NULL CHECK (elemento IN ('CONFIGURACION', 'OFERTA', 'PADRON')),
  version_id    uuid NOT NULL,
  algoritmo     text NOT NULL DEFAULT 'SHA-256' CHECK (algoritmo = 'SHA-256'),
  valor         char(64) NOT NULL CHECK (valor ~ '^[0-9a-f]{64}$'),
  snapshot      bytea NOT NULL,              -- forma canónica comprimida con gzip y cifrada (R-24)
  reapertura_id uuid,
  incidente_id  uuid,
  calculada_en  timestamptz NOT NULL DEFAULT now(),
  calculada_por text NOT NULL,
  PRIMARY KEY (proceso_id, cierre, elemento)
);

-- Solo inserción: las huellas de cierres anteriores se conservan sin cambios.
-- +goose StatementBegin
CREATE FUNCTION huella_solo_insercion() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'las huellas no se modifican ni se borran' USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER huella_inmutable BEFORE UPDATE OR DELETE OR TRUNCATE ON huella
  FOR EACH STATEMENT EXECUTE FUNCTION huella_solo_insercion();

GRANT SELECT, INSERT ON huella TO serums_api;

-- +goose Down
DROP TABLE huella;
DROP FUNCTION huella_solo_insercion();
