// Package postgres guarda en PostgreSQL las respuestas idempotentes de la API (adaptador, ADR 0001).
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/httpapi"
)

// Idempotencia usa la tabla idempotencia; las filas se purgan a las 24 h.
type Idempotencia struct{ Pool *pgxpool.Pool }

// Buscar devuelve la respuesta guardada en las últimas 24 h.
func (a Idempotencia) Buscar(ctx context.Context, clave, usuario string) (*httpapi.RespuestaGuardada, error) {
	var r httpapi.RespuestaGuardada
	var cab []byte
	err := a.Pool.QueryRow(ctx, `SELECT operacion, estado, cabeceras, respuesta FROM idempotencia
		WHERE clave = $1 AND usuario = $2 AND creada_en > now() - interval '24 hours'`, clave, usuario).
		Scan(&r.Operacion, &r.Estado, &cab, &r.Cuerpo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(cab, &r.Cabeceras)
	return &r, nil
}

// Guardar registra la respuesta; si ya existe una para la clave, se conserva la primera.
func (a Idempotencia) Guardar(ctx context.Context, clave, usuario string, r httpapi.RespuestaGuardada) error {
	cab, _ := json.Marshal(r.Cabeceras)
	_, err := a.Pool.Exec(ctx, `INSERT INTO idempotencia (clave, usuario, operacion, estado, cabeceras, respuesta)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (clave, usuario) DO UPDATE SET operacion = EXCLUDED.operacion, estado = EXCLUDED.estado,
		  cabeceras = EXCLUDED.cabeceras, respuesta = EXCLUDED.respuesta, creada_en = now()
		WHERE idempotencia.creada_en <= now() - interval '24 hours'`,
		clave, usuario, r.Operacion, r.Estado, cab, r.Cuerpo)
	return err
}

// Purgar elimina las claves de más de 24 h.
func (a Idempotencia) Purgar(ctx context.Context) error {
	_, err := a.Pool.Exec(ctx, "DELETE FROM idempotencia WHERE creada_en <= now() - interval '24 hours'")
	return err
}
