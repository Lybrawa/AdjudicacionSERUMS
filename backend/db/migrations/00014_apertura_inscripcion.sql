-- +goose Up
CREATE TABLE apertura_inscripcion (
  proceso_id uuid PRIMARY KEY REFERENCES proceso (id),
  cierre integer NOT NULL CHECK (cierre > 0),
  configuracion_id uuid NOT NULL REFERENCES configuracion_version (id),
  padron_id uuid NOT NULL REFERENCES padron_version (id),
  abierta_en timestamptz NOT NULL,
  abierta_por text NOT NULL,
  CONSTRAINT apertura_actor_no_vacio CHECK (length(btrim(abierta_por)) > 0)
);
GRANT SELECT, INSERT ON apertura_inscripcion TO serums_api;

-- +goose StatementBegin
CREATE FUNCTION vetar_reapertura_con_inscripcion() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.estado IN ('SOLICITADA', 'CONFIRMADA') THEN
    PERFORM 1 FROM proceso WHERE id = NEW.proceso_id FOR UPDATE;
    IF EXISTS (SELECT FROM apertura_inscripcion WHERE proceso_id = NEW.proceso_id) THEN
      RAISE EXCEPTION 'La inscripción ya abrió' USING ERRCODE = '23514', CONSTRAINT = 'reapertura_inscripcion_abierta';
    END IF;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER vetar_reapertura_con_inscripcion BEFORE INSERT OR UPDATE OF estado ON reapertura
  FOR EACH ROW EXECUTE FUNCTION vetar_reapertura_con_inscripcion();

-- +goose Down
DROP TRIGGER vetar_reapertura_con_inscripcion ON reapertura;
DROP FUNCTION vetar_reapertura_con_inscripcion;
DROP TABLE apertura_inscripcion;
