-- +goose Up
CREATE TABLE auditoria (
  id            bigserial PRIMARY KEY,
  ocurrido_en   timestamptz NOT NULL DEFAULT now(),
  usuario       text NOT NULL,
  rol           text NOT NULL,
  ip            text NOT NULL DEFAULT '',
  accion        text NOT NULL,
  elemento_tipo text NOT NULL DEFAULT '',
  elemento_id   text NOT NULL DEFAULT '',
  resultado     text NOT NULL CHECK (resultado IN ('PERMITIDO', 'RECHAZADO')),
  detalle       jsonb NOT NULL DEFAULT '{}'::jsonb,
  hash_anterior char(64) NOT NULL,
  hash          char(64) NOT NULL
);

-- Solo inserción (R-10, RNF-12): sin permisos de cambio y con un disparador que los rechaza.
-- +goose StatementBegin
CREATE FUNCTION auditoria_inmutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'la auditoría es de solo inserción' USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER auditoria_sin_cambios BEFORE UPDATE OR DELETE ON auditoria
  FOR EACH ROW EXECUTE FUNCTION auditoria_inmutable();
CREATE TRIGGER auditoria_sin_truncate BEFORE TRUNCATE ON auditoria
  FOR EACH STATEMENT EXECUTE FUNCTION auditoria_inmutable();

REVOKE ALL ON auditoria FROM serums_api;
GRANT SELECT, INSERT ON auditoria TO serums_api;
GRANT USAGE, SELECT ON SEQUENCE auditoria_id_seq TO serums_api;

-- +goose Down
DROP TABLE auditoria;
DROP FUNCTION auditoria_inmutable();
