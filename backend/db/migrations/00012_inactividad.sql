-- +goose Up
-- Cierre de la sesión tras 15 minutos sin peticiones (RNF-22, R-02).
ALTER TABLE sesion ADD COLUMN ultimo_uso timestamptz NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE sesion DROP COLUMN ultimo_uso;
