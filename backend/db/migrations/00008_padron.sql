-- +goose Up
-- Padrón con doble carga (data-model.md "Padrón", R-17).
CREATE TABLE padron_version (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id     uuid NOT NULL REFERENCES proceso (id),
  numero         integer NOT NULL CHECK (numero >= 1),
  estado         text NOT NULL CHECK (estado IN ('ESPERANDO_SEGUNDA_CARGA', 'PENDIENTE_APROBACION', 'APROBADO',
                                                 'NO_APROBADO', 'REEMPLAZADO')),
  origen         text NOT NULL DEFAULT 'NORMAL' CHECK (origen IN ('NORMAL', 'CORRECCION', 'RESTAURACION')),
  reapertura_id  uuid,
  carga_a_id     uuid NOT NULL REFERENCES carga (id),
  carga_b_id     uuid REFERENCES carga (id),
  coinciden      boolean,
  decidido_por   text,
  decidido_en    timestamptz,
  motivo_rechazo text,
  creado_en      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT padron_numero_unico UNIQUE (proceso_id, numero),
  CONSTRAINT padron_cargas_distintas CHECK (carga_b_id IS NULL OR carga_b_id <> carga_a_id),
  -- RN-027: aprobado solo con dos cargas que coinciden (salvo la restauración, RN-046).
  CONSTRAINT padron_aprobado_coincide CHECK (estado <> 'APROBADO' OR origen = 'RESTAURACION'
                                             OR (carga_b_id IS NOT NULL AND coinciden)),
  CONSTRAINT padron_rechazo_motivo CHECK (estado <> 'NO_APROBADO' OR length(btrim(motivo_rechazo)) > 0)   -- RN-028
);
-- Una sola versión en curso por proceso (RN-053).
CREATE UNIQUE INDEX padron_en_curso_unico ON padron_version (proceso_id)
  WHERE estado IN ('ESPERANDO_SEGUNDA_CARGA', 'PENDIENTE_APROBACION');

-- Registros de cada carga. Sin columnas de salud ni de discapacidad (RN-018). La API no puede
-- modificarlos: solo SELECT e INSERT (RN-012).
CREATE TABLE postulante_habilitado (
  carga_id            uuid NOT NULL REFERENCES carga (id),
  fila_origen         integer NOT NULL,
  tipo_documento      text NOT NULL CHECK (tipo_documento IN ('DNI', 'CE')),
  numero_documento    text NOT NULL,
  apellido_paterno    text NOT NULL,
  apellido_materno    text NOT NULL,
  nombres             text NOT NULL,
  profesion_codigo    text NOT NULL REFERENCES profesion (codigo),
  nota                numeric(6, 4) NOT NULL,
  nacio_en_extranjero boolean NOT NULL,                                       -- RN-013
  CONSTRAINT postulante_unico UNIQUE (carga_id, numero_documento, profesion_codigo),   -- RN-023
  CONSTRAINT postulante_apellido CHECK (apellido_paterno <> '' OR apellido_materno <> '')
);

CREATE TABLE comparacion_diferencia (
  padron_version_id uuid NOT NULL REFERENCES padron_version (id),
  numero_documento  text NOT NULL,
  profesion_codigo  text NOT NULL,
  tipo              text NOT NULL CHECK (tipo IN ('SOLO_EN_A', 'SOLO_EN_B', 'VALORES_DISTINTOS')),
  campos            text[] NOT NULL DEFAULT '{}',
  PRIMARY KEY (padron_version_id, numero_documento, profesion_codigo)
);

GRANT SELECT, INSERT, UPDATE ON padron_version TO serums_api;
GRANT SELECT, INSERT ON postulante_habilitado, comparacion_diferencia TO serums_api;

-- +goose Down
DROP TABLE comparacion_diferencia, postulante_habilitado, padron_version;
