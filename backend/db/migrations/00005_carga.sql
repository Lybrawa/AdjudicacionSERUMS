-- +goose Up
CREATE TABLE carga (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id       uuid NOT NULL REFERENCES proceso (id),
  tipo             text NOT NULL CHECK (tipo IN ('OFERTA', 'PADRON')),
  institucion_id   text REFERENCES institucion (id),
  reapertura_id    uuid,
  nombre_archivo   text NOT NULL,
  formato          text NOT NULL CHECK (formato IN ('XLSX', 'CSV', 'OTRO')),  -- OTRO: extensión no admitida
  tamano_bytes     bigint NOT NULL CHECK (tamano_bytes >= 0),
  sha256_archivo   char(64),                             -- nulo si superó el tamaño máximo (no se lee entero)
  sha256_declarado char(64),
  contenido        bytea,                                -- cifrado (R-24)
  estado           text NOT NULL CHECK (estado IN ('RECHAZADA', 'CON_ERRORES', 'ACEPTADA', 'APROBADA', 'NO_APROBADA')),
  motivo_estado    text,
  filas_totales    integer NOT NULL DEFAULT 0,
  filas_con_error  integer NOT NULL DEFAULT 0,
  subido_por       text NOT NULL,
  subido_en        timestamptz NOT NULL DEFAULT now(),
  origen           text NOT NULL DEFAULT 'ARCHIVO' CHECK (origen IN ('ARCHIVO', 'RESTAURACION')),
  incidente_id     uuid
);
CREATE INDEX carga_proceso ON carga (proceso_id, tipo, subido_en DESC);

-- Solo cambia el estado (y su motivo) de ACEPTADA a APROBADA o NO_APROBADA (RN-029, R-18).
-- Las cargas de restauración se insertan ya como APROBADA: el disparador solo vigila cambios.
-- +goose StatementBegin
CREATE FUNCTION carga_solo_estado() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'las cargas no se borran' USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF OLD.estado <> 'ACEPTADA' OR NEW.estado NOT IN ('APROBADA', 'NO_APROBADA') THEN
    RAISE EXCEPTION 'transición de carga no permitida: % -> %', OLD.estado, NEW.estado
      USING ERRCODE = 'check_violation';
  END IF;
  IF (NEW.id, NEW.proceso_id, NEW.tipo, NEW.institucion_id, NEW.reapertura_id, NEW.nombre_archivo,
      NEW.formato, NEW.tamano_bytes, NEW.sha256_archivo, NEW.sha256_declarado, NEW.contenido,
      NEW.filas_totales, NEW.filas_con_error, NEW.subido_por, NEW.subido_en, NEW.origen,
      NEW.incidente_id)
     IS DISTINCT FROM
     (OLD.id, OLD.proceso_id, OLD.tipo, OLD.institucion_id, OLD.reapertura_id, OLD.nombre_archivo,
      OLD.formato, OLD.tamano_bytes, OLD.sha256_archivo, OLD.sha256_declarado, OLD.contenido,
      OLD.filas_totales, OLD.filas_con_error, OLD.subido_por, OLD.subido_en, OLD.origen,
      OLD.incidente_id) THEN
    RAISE EXCEPTION 'solo puede cambiar el estado de la carga' USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER carga_inmutable BEFORE UPDATE OR DELETE ON carga
  FOR EACH ROW EXECUTE FUNCTION carga_solo_estado();

CREATE TABLE carga_error (
  id            bigserial PRIMARY KEY,
  carga_id      uuid NOT NULL REFERENCES carga (id),
  fila          integer,
  columna       text NOT NULL DEFAULT '',
  valor         varchar(200) NOT NULL DEFAULT '',
  codigo_motivo text NOT NULL,
  motivo        text NOT NULL
);
CREATE INDEX carga_error_carga ON carga_error (carga_id, fila);

GRANT SELECT, INSERT, UPDATE ON carga TO serums_api;
GRANT SELECT, INSERT ON carga_error TO serums_api;
GRANT USAGE, SELECT ON SEQUENCE carga_error_id_seq TO serums_api;

-- +goose Down
DROP TABLE carga_error, carga;
DROP FUNCTION carga_solo_estado();
