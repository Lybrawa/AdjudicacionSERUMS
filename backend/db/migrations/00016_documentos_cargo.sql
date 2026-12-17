-- +goose Up
CREATE TABLE documento_inscripcion (
  id uuid PRIMARY KEY,
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  tipo text NOT NULL CHECK (tipo IN ('COLEGIATURA','PPP')),
  sha256 char(64) NOT NULL,
  bytes integer NOT NULL CHECK (bytes BETWEEN 1 AND 1000000),
  clave_carga text NOT NULL,
  UNIQUE (expediente_id, clave_carga),
  UNIQUE (expediente_id, id)
);
CREATE TABLE archivo_actual_inscripcion (
  expediente_id uuid NOT NULL,
  documento_id uuid NOT NULL,
  tipo text NOT NULL CHECK (tipo IN ('COLEGIATURA','PPP')),
  PRIMARY KEY (expediente_id,tipo),
  FOREIGN KEY (expediente_id,documento_id) REFERENCES documento_inscripcion (expediente_id,id)
);
CREATE TABLE cargo_inscripcion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  expediente_id uuid NOT NULL UNIQUE REFERENCES expediente_inscripcion (id),
  emitido_en timestamptz NOT NULL,
  colegio_id uuid NOT NULL,
  ppp_id uuid NOT NULL,
  autoria_version text NOT NULL,
  datos_cifrados bytea NOT NULL,
  FOREIGN KEY (expediente_id,colegio_id) REFERENCES documento_inscripcion (expediente_id,id),
  FOREIGN KEY (expediente_id,ppp_id) REFERENCES documento_inscripcion (expediente_id,id)
);
CREATE TABLE verificacion_inscripcion (
  expediente_id uuid NOT NULL REFERENCES expediente_inscripcion (id),
  fuente text NOT NULL,
  estado text NOT NULL DEFAULT 'PENDIENTE',
  PRIMARY KEY (expediente_id,fuente)
);
GRANT SELECT, INSERT ON documento_inscripcion, cargo_inscripcion, verificacion_inscripcion TO serums_api;
GRANT SELECT, INSERT, UPDATE ON archivo_actual_inscripcion TO serums_api;
GRANT DELETE ON archivo_actual_inscripcion TO serums_api;

-- +goose Down
DROP TABLE verificacion_inscripcion, cargo_inscripcion, archivo_actual_inscripcion, documento_inscripcion;
