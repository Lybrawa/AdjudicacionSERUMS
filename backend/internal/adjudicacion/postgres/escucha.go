package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/adjudicacion"
)

// EscucharEventos mantiene una conexión PostgreSQL LISTEN sala_eventos y reenvía cada notificación
// al HubSSE local para sincronizar las 3 instancias de la API sin Redis ni NATS (RNF-04).
func EscucharEventos(ctx context.Context, pool *pgxpool.Pool, hub *adjudicacion.HubSSE) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "LISTEN sala_eventos"); err != nil {
		return err
	}
	for {
		noti, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			return err
		}
		var meta struct {
			ID     int64  `json:"id"`
			SalaID string `json:"salaId"`
			Tipo   string `json:"tipo"`
		}
		if json.Unmarshal([]byte(noti.Payload), &meta) == nil && meta.SalaID != "" {
			hub.Publicar(adjudicacion.MensajeSSE{
				ID:     meta.ID,
				SalaID: meta.SalaID,
				Tipo:   meta.Tipo,
				Datos:  []byte(noti.Payload),
			})
		}
	}
}
