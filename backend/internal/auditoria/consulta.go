package auditoria

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
)

// EntradaJSON es el esquema EntradaAuditoria del contrato.
type EntradaJSON struct {
	ID           int64          `json:"id"`
	OcurridoEn   time.Time      `json:"ocurrido_en"`
	Usuario      string         `json:"usuario"`
	Rol          string         `json:"rol"`
	IP           string         `json:"ip,omitempty"`
	Accion       string         `json:"accion"`
	ElementoTipo string         `json:"elemento_tipo"`
	ElementoID   string         `json:"elemento_id"`
	Resultado    string         `json:"resultado"`
	Detalle      map[string]any `json:"detalle,omitempty"`
	Hash         string         `json:"hash"`
}

// Una entrada pertenece al proceso si el proceso es el elemento, si aparece en la ruta rechazada
// por el middleware o si el detalle lo nombra (cargas, versiones y descargas).
const filtroProceso = `(elemento_id = $1 OR elemento_id LIKE '%' || $1 || '%' OR detalle->>'proceso_id' = $1)
	AND ($2 = '' OR accion = $2) AND ($3 = '' OR resultado = $3)`

// Consultar devuelve una página de la auditoría del proceso, la más reciente primero (FR-064).
func Consultar(ctx context.Context, q plataforma.Consultor, procesoID, accion, resultado string, pagina, tamano int) ([]EntradaJSON, int, error) {
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE `+filtroProceso, procesoID, accion, resultado).Scan(&total); err != nil {
		return nil, 0, err
	}
	filas, err := q.Query(ctx, `SELECT id, ocurrido_en, usuario, rol, ip, accion, elemento_tipo, elemento_id, resultado,
		detalle, hash FROM auditoria WHERE `+filtroProceso+` ORDER BY id DESC LIMIT $4 OFFSET $5`,
		procesoID, accion, resultado, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, 0, err
	}
	entradas, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (EntradaJSON, error) {
		var e EntradaJSON
		var detalle []byte
		err := f.Scan(&e.ID, &e.OcurridoEn, &e.Usuario, &e.Rol, &e.IP, &e.Accion, &e.ElementoTipo, &e.ElementoID,
			&e.Resultado, &detalle, &e.Hash)
		if err == nil && len(detalle) > 0 {
			err = json.Unmarshal(detalle, &e.Detalle)
		}
		e.OcurridoEn = e.OcurridoEn.UTC()
		return e, err
	})
	return entradas, total, err
}
