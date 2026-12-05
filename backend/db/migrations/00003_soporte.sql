-- +goose Up
CREATE TABLE sesion (
  id_hash         char(64) PRIMARY KEY,           -- SHA-256 del identificador aleatorio de 256 bits
  usuario         text NOT NULL,
  roles           text[] NOT NULL,
  institucion_id  text,
  csrf            text NOT NULL,
  tokens_cifrados bytea NOT NULL,
  creada_en       timestamptz NOT NULL DEFAULT now(),
  expira_en       timestamptz NOT NULL
);
CREATE INDEX sesion_expira ON sesion (expira_en);

-- Estado temporal del inicio de sesión OIDC: state, nonce y verificador PKCE (R-02).
CREATE TABLE inicio_sesion (
  state       text PRIMARY KEY,
  nonce       text NOT NULL,
  verificador text NOT NULL,
  creado_en   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE idempotencia (
  clave     text NOT NULL,
  usuario   text NOT NULL,
  operacion text NOT NULL,
  estado    integer NOT NULL,
  cabeceras jsonb NOT NULL DEFAULT '{}'::jsonb,
  respuesta bytea NOT NULL,
  creada_en timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (clave, usuario)
);

GRANT SELECT, INSERT, UPDATE, DELETE ON sesion, inicio_sesion, idempotencia TO serums_api;

-- +goose Down
DROP TABLE idempotencia, inicio_sesion, sesion;
