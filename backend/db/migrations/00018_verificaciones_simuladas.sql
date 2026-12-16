-- +goose Up
ALTER TABLE verificacion_inscripcion
  ADD COLUMN intentos integer NOT NULL DEFAULT 0 CHECK (intentos >= 0),
  ADD COLUMN proximo_intento timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN resuelta_en timestamptz,
  ADD CONSTRAINT verificacion_estado_valido CHECK (estado IN ('PENDIENTE','FAVORABLE','IMPEDIMENTO')),
  ADD CONSTRAINT verificacion_resuelta CHECK ((estado='PENDIENTE') = (resuelta_en IS NULL));

-- Datos de simulación cargados por el dueño del esquema para cuentas sintéticas.
CREATE TABLE respuesta_simulada_inscripcion (
  usuario text NOT NULL REFERENCES identidad_postulante (usuario),
  fuente text NOT NULL CHECK (fuente IN ('identidad','título','colegiatura','antecedentes','impedimentos')),
  resultado text NOT NULL CHECK (resultado IN ('FAVORABLE','IMPEDIMENTO','INDISPONIBLE')),
  PRIMARY KEY (usuario,fuente)
);
CREATE INDEX verificacion_inscripcion_pendiente ON verificacion_inscripcion (proximo_intento,expediente_id)
  WHERE estado='PENDIENTE';
GRANT SELECT ON respuesta_simulada_inscripcion TO serums_api;
GRANT UPDATE (estado,intentos,proximo_intento,resuelta_en) ON verificacion_inscripcion TO serums_api;

-- +goose Down
REVOKE UPDATE (estado,intentos,proximo_intento,resuelta_en) ON verificacion_inscripcion FROM serums_api;
DROP INDEX verificacion_inscripcion_pendiente;
DROP TABLE respuesta_simulada_inscripcion;
ALTER TABLE verificacion_inscripcion
  DROP CONSTRAINT verificacion_resuelta,
  DROP CONSTRAINT verificacion_estado_valido,
  DROP COLUMN resuelta_en,
  DROP COLUMN proximo_intento,
  DROP COLUMN intentos;
