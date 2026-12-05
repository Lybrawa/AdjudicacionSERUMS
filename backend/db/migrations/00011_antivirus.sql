-- +goose Up
-- Análisis antivirus de los archivos subidos antes de permitir su descarga (RNF-10, FR-083, R-07).
ALTER TABLE carga ADD COLUMN analisis_antivirus text NOT NULL DEFAULT 'PENDIENTE'
  CHECK (analisis_antivirus IN ('LIMPIO', 'INFECTADO', 'PENDIENTE'));
CREATE INDEX carga_pendiente_analisis ON carga (subido_en) WHERE analisis_antivirus = 'PENDIENTE';

-- La carga sigue siendo inmutable salvo dos cambios: el estado de ACEPTADA a APROBADA o
-- NO_APROBADA (RN-029, R-18) y el análisis de PENDIENTE a LIMPIO o INFECTADO, cada uno por separado.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION carga_solo_estado() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'las cargas no se borran' USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF NEW.analisis_antivirus IS DISTINCT FROM OLD.analisis_antivirus THEN
    IF OLD.analisis_antivirus <> 'PENDIENTE' OR NEW.analisis_antivirus NOT IN ('LIMPIO', 'INFECTADO')
       OR NEW.estado IS DISTINCT FROM OLD.estado OR NEW.motivo_estado IS DISTINCT FROM OLD.motivo_estado THEN
      RAISE EXCEPTION 'el análisis antivirus solo pasa de PENDIENTE a LIMPIO o INFECTADO'
        USING ERRCODE = 'check_violation';
    END IF;
  ELSIF OLD.estado <> 'ACEPTADA' OR NEW.estado NOT IN ('APROBADA', 'NO_APROBADA') THEN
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
    RAISE EXCEPTION 'solo puede cambiar el estado o el análisis de la carga' USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION carga_solo_estado() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'las cargas no se borran' USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF OLD.estado <> 'ACEPTADA' OR NEW.estado NOT IN ('APROBADA', 'NO_APROBADA') THEN
    RAISE EXCEPTION 'transición de carga no permitida: % -> %', OLD.estado, NEW.estado
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
DROP INDEX carga_pendiente_analisis;
ALTER TABLE carga DROP COLUMN analisis_antivirus;
