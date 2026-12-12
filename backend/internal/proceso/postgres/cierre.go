package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// DespuesDeCerrar, si no es nil, se llama dentro de la transacción del cierre con las huellas
// recién calculadas. La publicación (historia 8) lo usa para encolar la fila CIERRE o CORRECCION.
var DespuesDeCerrar func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, info proceso.CierreInfo, huellas []proceso.HuellaGuardada) error

// AntesDeRecerrar lo provee el paquete de corrección (historia 7): con el proceso EN_CORRECCION
// compara lo congelado con lo corregido, exige que coincida con el alcance de la resolución
// (RN-037), guarda el informe de cambios y cierra la reapertura. Devuelve la reapertura y el número
// de la resolución.
var AntesDeRecerrar func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso) (reaperturaID, resolucion string, err error)

// ReaperturaActiva devuelve la reapertura CONFIRMADA del proceso, si la hay.
func ReaperturaActiva(ctx context.Context, q plataforma.Consultor, procesoID string) (*string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id FROM reapertura WHERE proceso_id = $1 AND estado = 'CONFIRMADA'`, procesoID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// Incoherencias reúne lo que de la oferta y el padrón aprobados no cumple la configuración
// vigente (RN-016).
func Incoherencias(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error) {
	var out []string
	for _, e := range proceso.ElementosCierre {
		f := Fuentes[e]
		if f.Incoherencias == nil {
			continue
		}
		xs, err := f.Incoherencias(ctx, q, procesoID)
		if err != nil {
			return nil, err
		}
		out = append(out, xs...)
	}
	return out, nil
}
