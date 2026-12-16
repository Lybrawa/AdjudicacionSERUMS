-- +goose Up
CREATE TABLE reemplazo_inscripcion (LIKE archivo_actual_inscripcion INCLUDING ALL);
ALTER TABLE reemplazo_inscripcion ADD FOREIGN KEY (expediente_id,documento_id)
  REFERENCES documento_inscripcion(expediente_id,id);
CREATE TABLE subsanacion_inscripcion (
  expediente_id uuid PRIMARY KEY REFERENCES devolucion_inscripcion(expediente_id),
  id uuid NOT NULL UNIQUE,
  emitido_en timestamptz NOT NULL,
  datos_cifrados bytea NOT NULL,
  clave text NOT NULL
);
CREATE TABLE entrega_inscripcion (
  proceso_id uuid PRIMARY KEY REFERENCES apertura_inscripcion(proceso_id),
  id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
  version integer NOT NULL,
  instante timestamptz NOT NULL DEFAULT clock_timestamp(),
  inscritos integer NOT NULL,
  aptos integer NOT NULL,
  no_aptos integer NOT NULL,
  registros bytea NOT NULL,
  huella text NOT NULL,
  CHECK (inscritos=aptos+no_aptos)
);
CREATE TABLE aviso_inscripcion (
  expediente_id uuid REFERENCES cargo_inscripcion(expediente_id),
  evento text NOT NULL,
  intentos integer NOT NULL DEFAULT 0,
  enviado_en timestamptz,
  proximo_intento timestamptz NOT NULL DEFAULT now(),
  mensaje_cifrado bytea,
  PRIMARY KEY(expediente_id,evento)
);
GRANT SELECT,INSERT,UPDATE ON reemplazo_inscripcion, aviso_inscripcion TO serums_api;
GRANT SELECT,INSERT ON subsanacion_inscripcion, entrega_inscripcion TO serums_api;
-- +goose Down
DROP TABLE aviso_inscripcion, entrega_inscripcion, subsanacion_inscripcion, reemplazo_inscripcion;
