package publicacion

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Encolar arma la siguiente fila del proceso, la firma y la guarda en la transacción del llamador
// (patrón outbox, R-21): si la transacción se confirma, la fila se publicará; si no, no existe.
// huellas usa las claves configuracion, oferta y padron.
func (f *Firmante) Encolar(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, tipo string, huellas map[string]string,
	resolucion *string, descripcion string) (*Fila, error) {
	var secuencia int
	var anterior *string
	err := tx.QueryRow(ctx, `SELECT secuencia, hash FROM publicacion WHERE proceso_id = $1 ORDER BY secuencia DESC LIMIT 1`,
		p.ID).Scan(&secuencia, &anterior)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	fila, err := f.NuevaFila(p.Nombre(), secuencia+1, tipo, time.Now().UTC().Truncate(time.Second), huellas, resolucion, descripcion, anterior)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO publicacion (proceso_id, secuencia, tipo, contenido, contenido_txt, hash_anterior, hash, firma)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, p.ID, fila.Secuencia, tipo, json.RawMessage(fila.JSON), string(fila.JSON),
		fila.HashAnterior, fila.Hash, fila.Firma)
	return fila, err
}

// HuellasPorClave convierte las huellas de un cierre a las claves de la fila pública.
func HuellasPorClave(hs []proceso.HuellaGuardada) map[string]string {
	out := map[string]string{}
	for _, h := range hs {
		switch h.Elemento {
		case proceso.ElementoConfiguracion:
			out["configuracion"] = h.Valor
		case proceso.ElementoOferta:
			out["oferta"] = h.Valor
		case proceso.ElementoPadron:
			out["padron"] = h.Valor
		}
	}
	return out
}

// Activar conecta la publicación con el cierre: cada cierre inicial encola su fila CIERRE (T122).
func Activar(f *Firmante) {
	if f == nil {
		proceso.DespuesDeCerrar = nil
		return
	}
	proceso.DespuesDeCerrar = func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, info proceso.CierreInfo, huellas []proceso.HuellaGuardada) error {
		if info.ReaperturaID != nil {
			// Cierre de una corrección: fila CORRECCION con el número de la resolución (RN-035).
			_, err := f.Encolar(ctx, tx, p, TipoCorreccion, HuellasPorClave(huellas), info.Resolucion,
				"Corrección ordenada por resolución de la DIGEP")
			return err
		}
		_, err := f.Encolar(ctx, tx, p, TipoCierre, HuellasPorClave(huellas), nil, "Cierre de la preparación del proceso")
		return err
	}
}

// Publicacion es una fila con su estado de envío (esquema Publicacion del contrato).
type Publicacion struct {
	Secuencia    int             `json:"secuencia"`
	Tipo         string          `json:"tipo"`
	Contenido    json.RawMessage `json:"contenido"`
	HashAnterior *string         `json:"hash_anterior"`
	Hash         string          `json:"hash"`
	Firma        string          `json:"firma"`
	Publicada    bool            `json:"publicada"`
	CommitSHA    *string         `json:"commit_sha"`
}

// Listar devuelve las filas del proceso, en orden, con su estado de envío.
func Listar(ctx context.Context, q plataforma.Consultor, procesoID string) ([]Publicacion, error) {
	filas, err := q.Query(ctx, `SELECT p.secuencia, p.tipo, p.contenido_txt, p.hash_anterior, p.hash, p.firma,
		e.commit_sha IS NOT NULL OR e.id IS NOT NULL, e.commit_sha
		FROM publicacion p
		LEFT JOIN LATERAL (SELECT id, commit_sha FROM publicacion_envio
		  WHERE proceso_id = p.proceso_id AND secuencia = p.secuencia AND resultado = 'OK' ORDER BY id LIMIT 1) e ON true
		WHERE p.proceso_id = $1 ORDER BY p.secuencia`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (Publicacion, error) {
		var p Publicacion
		var contenido string
		err := f.Scan(&p.Secuencia, &p.Tipo, &contenido, &p.HashAnterior, &p.Hash, &p.Firma, &p.Publicada, &p.CommitSHA)
		p.Contenido = json.RawMessage(contenido)
		return p, err
	})
}
