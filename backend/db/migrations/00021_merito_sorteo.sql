-- +goose Up
CREATE TABLE calculo_merito (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id uuid NOT NULL REFERENCES proceso (id),
  fase text NOT NULL CHECK (fase IN ('REMUNERADA', 'EQUIVALENTE')),
  entrega_id uuid NOT NULL REFERENCES entrega_inscripcion (id),
  entrega_version integer NOT NULL,
  configuracion_id uuid NOT NULL REFERENCES configuracion_version (id),
  estado text NOT NULL CHECK (estado IN ('BORRADOR', 'APROBADO', 'PUBLICADO')),
  total_aptos integer NOT NULL CHECK (total_aptos >= 0),
  total_no_aptos integer NOT NULL CHECK (total_no_aptos >= 0),
  empates_pendientes integer NOT NULL DEFAULT 0 CHECK (empates_pendientes >= 0),
  huella_calculo text NOT NULL,
  calculado_por text NOT NULL,
  calculado_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  aprobado_por text,
  aprobado_en timestamptz,
  resolucion_aprobacion text,
  publicado_por text,
  publicado_en timestamptz,
  huella_publicacion text,
  UNIQUE (proceso_id, fase, entrega_version),
  CHECK (aprobado_por IS NULL OR aprobado_por <> calculado_por)
);

CREATE TABLE posicion_merito (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  calculo_id uuid NOT NULL REFERENCES calculo_merito (id),
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  usuario text NOT NULL,
  profesion text NOT NULL,
  tipo_documento text NOT NULL,
  documento_enmascarado text NOT NULL,
  nombre_completo text NOT NULL,
  nota_evaluacion numeric(8,4) NOT NULL,
  ppp_verificado numeric(8,4) NOT NULL,
  bonificacion_aplicada numeric(8,4) NOT NULL DEFAULT 0,
  puntaje_final numeric(10,4) NOT NULL,
  inscrito_en timestamptz NOT NULL,
  grupo_empate text,
  puesto integer NOT NULL CHECK (puesto >= 1),
  empate_pendiente boolean NOT NULL DEFAULT false,
  sorteo_acta_id uuid,
  UNIQUE (calculo_id, expediente_id),
  UNIQUE (calculo_id, profesion, puesto) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX posicion_merito_orden ON posicion_merito (calculo_id, profesion, puesto);
CREATE INDEX posicion_merito_usuario ON posicion_merito (calculo_id, usuario);

CREATE TABLE acta_sorteo_merito (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  calculo_id uuid NOT NULL REFERENCES calculo_merito (id),
  profesion text NOT NULL,
  grupo_clave text NOT NULL,
  semilla_publica text NOT NULL CHECK (length(btrim(semilla_publica)) >= 4),
  algoritmo text NOT NULL DEFAULT 'SHA256-SERUMS-V1',
  participantes jsonb NOT NULL,
  resultado jsonb NOT NULL,
  huella_acta text NOT NULL,
  ejecutado_por text NOT NULL,
  ejecutado_en timestamptz NOT NULL DEFAULT clock_timestamp(),
  UNIQUE (calculo_id, profesion, grupo_clave)
);

CREATE TABLE listado_merito_publicado (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  calculo_id uuid NOT NULL UNIQUE REFERENCES calculo_merito (id),
  proceso_id uuid NOT NULL REFERENCES proceso (id),
  fase text NOT NULL CHECK (fase IN ('REMUNERADA', 'EQUIVALENTE')),
  listado_aptos jsonb NOT NULL,
  listado_no_aptos jsonb NOT NULL,
  huella text NOT NULL,
  publicado_por text NOT NULL,
  publicado_en timestamptz NOT NULL DEFAULT clock_timestamp()
);

GRANT SELECT, INSERT, UPDATE ON calculo_merito, posicion_merito TO serums_api;
GRANT SELECT, INSERT ON acta_sorteo_merito, listado_merito_publicado TO serums_api;

-- +goose Down
DROP TABLE listado_merito_publicado, acta_sorteo_merito, posicion_merito, calculo_merito;
