-- +goose Up
-- Corrección de un proceso congelado mediante resolución (data-model.md "Corrección", R-19).
CREATE TABLE resolucion (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id         uuid NOT NULL REFERENCES proceso (id),
  numero             text NOT NULL UNIQUE,
  fecha              date NOT NULL,
  tipo               text NOT NULL CHECK (tipo IN ('RECTIFICACION', 'MODIFICACION')),
  motivo             text NOT NULL,
  documento          bytea NOT NULL,                  -- PDF cifrado (R-24)
  documento_nombre   text NOT NULL,
  documento_sha256   char(64) NOT NULL,               -- sobre el PDF en claro (RN-038)
  documento_analisis text NOT NULL DEFAULT 'PENDIENTE'
                     CHECK (documento_analisis IN ('LIMPIO', 'INFECTADO', 'PENDIENTE')),   -- FR-083
  registrada_por     text NOT NULL,
  registrada_en      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE resolucion_cambio (
  resolucion_id uuid NOT NULL REFERENCES resolucion (id),
  elemento      text NOT NULL CHECK (elemento IN ('CONFIGURACION', 'OFERTA', 'PADRON')),
  clave         text NOT NULL,
  accion        text NOT NULL CHECK (accion IN ('AGREGAR', 'MODIFICAR', 'RETIRAR')),
  PRIMARY KEY (resolucion_id, elemento, clave)                                   -- RN-036
);

CREATE TABLE reapertura (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id            uuid NOT NULL REFERENCES proceso (id),
  resolucion_id         uuid NOT NULL REFERENCES resolucion (id),
  estado                text NOT NULL DEFAULT 'SOLICITADA'
                        CHECK (estado IN ('SOLICITADA', 'CONFIRMADA', 'RECHAZADA', 'CANCELADA', 'CERRADA')),
  solicitada_por        text NOT NULL,
  solicitada_en         timestamptz NOT NULL DEFAULT now(),
  decidida_por          text,
  decidida_en           timestamptz,
  motivo_rechazo        text,
  cerrada_en            timestamptz,
  cancelada_por         text,
  cancelada_en          timestamptz,
  motivo_cancelacion    text,
  documento_cancelacion bytea,                       -- PDF cifrado que sustenta la cancelación (RN-051)
  documento_cancelacion_sha256 char(64),
  CHECK (decidida_por IS NULL OR decidida_por <> solicitada_por),                 -- RN-031
  CHECK (estado <> 'RECHAZADA' OR length(btrim(motivo_rechazo)) > 0),
  CHECK (estado <> 'CANCELADA' OR (length(btrim(motivo_cancelacion)) > 0 AND documento_cancelacion IS NOT NULL))
);
-- RN-034: una resolución sirve para una sola reapertura no rechazada.
CREATE UNIQUE INDEX reapertura_resolucion_unica ON reapertura (resolucion_id) WHERE estado <> 'RECHAZADA';
-- RN-050: como máximo una reapertura en curso (solicitada o confirmada) por proceso.
CREATE UNIQUE INDEX reapertura_en_curso_unica ON reapertura (proceso_id) WHERE estado IN ('SOLICITADA', 'CONFIRMADA');

CREATE TABLE informe_cambio (
  reapertura_id  uuid NOT NULL REFERENCES reapertura (id),
  elemento       text NOT NULL,
  clave          text NOT NULL,
  accion         text NOT NULL,
  campos         text[] NOT NULL DEFAULT '{}',
  valor_anterior jsonb,
  valor_nuevo    jsonb,
  en_alcance     boolean NOT NULL,
  PRIMARY KEY (reapertura_id, elemento, clave)
);

-- RN-038: confirmada la reapertura, la resolución y su alcance no cambian.
-- +goose StatementBegin
CREATE FUNCTION resolucion_inmutable() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  rid uuid := coalesce(to_jsonb(OLD)->>'resolucion_id', to_jsonb(OLD)->>'id')::uuid;
BEGIN
  IF TG_TABLE_NAME = 'resolucion' AND TG_OP = 'UPDATE' THEN
    IF (NEW.id, NEW.proceso_id, NEW.numero, NEW.fecha, NEW.tipo, NEW.motivo, NEW.documento, NEW.documento_nombre,
          NEW.documento_sha256, NEW.registrada_por, NEW.registrada_en)
         IS NOT DISTINCT FROM
         (OLD.id, OLD.proceso_id, OLD.numero, OLD.fecha, OLD.tipo, OLD.motivo, OLD.documento, OLD.documento_nombre,
          OLD.documento_sha256, OLD.registrada_por, OLD.registrada_en) THEN
      RETURN NEW;   -- solo cambió el análisis antivirus del documento
    END IF;
  END IF;
  IF EXISTS (SELECT 1 FROM reapertura WHERE resolucion_id = rid AND estado IN ('CONFIRMADA', 'CERRADA', 'CANCELADA')) THEN
    RAISE EXCEPTION 'la resolución ya tiene una reapertura confirmada: no se modifica' USING ERRCODE = 'check_violation';
  END IF;
  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER resolucion_sin_cambios BEFORE UPDATE OR DELETE ON resolucion
  FOR EACH ROW EXECUTE FUNCTION resolucion_inmutable();
CREATE TRIGGER resolucion_cambio_sin_cambios BEFORE UPDATE OR DELETE ON resolucion_cambio
  FOR EACH ROW EXECUTE FUNCTION resolucion_inmutable();

-- Lo creado durante una corrección queda ligado a su reapertura.
ALTER TABLE configuracion_version ADD CONSTRAINT configuracion_reapertura FOREIGN KEY (reapertura_id) REFERENCES reapertura (id);
ALTER TABLE oferta_version ADD CONSTRAINT oferta_reapertura FOREIGN KEY (reapertura_id) REFERENCES reapertura (id);
ALTER TABLE padron_version ADD CONSTRAINT padron_reapertura FOREIGN KEY (reapertura_id) REFERENCES reapertura (id);
ALTER TABLE carga ADD CONSTRAINT carga_reapertura FOREIGN KEY (reapertura_id) REFERENCES reapertura (id);
ALTER TABLE huella ADD CONSTRAINT huella_reapertura FOREIGN KEY (reapertura_id) REFERENCES reapertura (id);

GRANT SELECT, INSERT, UPDATE ON resolucion, reapertura TO serums_api;
GRANT SELECT, INSERT, DELETE ON resolucion_cambio TO serums_api;
GRANT SELECT, INSERT ON informe_cambio TO serums_api;

-- +goose Down
ALTER TABLE huella DROP CONSTRAINT huella_reapertura;
ALTER TABLE carga DROP CONSTRAINT carga_reapertura;
ALTER TABLE padron_version DROP CONSTRAINT padron_reapertura;
ALTER TABLE oferta_version DROP CONSTRAINT oferta_reapertura;
ALTER TABLE configuracion_version DROP CONSTRAINT configuracion_reapertura;
DROP TABLE informe_cambio, reapertura, resolucion_cambio, resolucion;
DROP FUNCTION resolucion_inmutable();
