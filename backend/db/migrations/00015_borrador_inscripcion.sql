-- +goose Up
CREATE TABLE identidad_postulante (
  usuario text PRIMARY KEY CHECK (length(btrim(usuario)) > 0),
  tipo_documento text NOT NULL CHECK (tipo_documento IN ('DNI', 'CE')),
  numero_documento text NOT NULL,
  UNIQUE (tipo_documento, numero_documento)
);
CREATE TABLE expediente_inscripcion (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  proceso_id uuid NOT NULL REFERENCES apertura_inscripcion (proceso_id),
  usuario text NOT NULL REFERENCES identidad_postulante (usuario),
  profesion text NOT NULL REFERENCES profesion (codigo),
  paso smallint NOT NULL CHECK (paso BETWEEN 1 AND 3),
  contacto_cifrado bytea NOT NULL,
  version integer NOT NULL DEFAULT 1 CHECK (version > 0),
  clave_guardado text NOT NULL,
  UNIQUE (proceso_id, usuario)
);
GRANT SELECT ON identidad_postulante TO serums_api;
GRANT SELECT, INSERT, UPDATE ON expediente_inscripcion TO serums_api;

-- +goose Down
DROP TABLE expediente_inscripcion;
DROP TABLE identidad_postulante;
