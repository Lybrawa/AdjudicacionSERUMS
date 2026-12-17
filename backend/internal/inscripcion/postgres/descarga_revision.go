package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

func (d Documentos) Archivo(ctx context.Context, a casosdeuso.AccionExpediente, id string, comoPostulante, comoRevisor bool) (pdf []byte, err error) {
	if !proceso.EsUUID(id) || !proceso.EsUUID(a.Expediente) {
		return nil, casosdeuso.ExpedienteNoAsignado()
	}
	err = plataforma.EnTransaccion(ctx, d.Pool, func(tx pgx.Tx) error {
		// Conserva la asignación hasta terminar la lectura y registrar su auditoría.
		if _, err := procesobd.BloquearProceso(ctx, tx, a.Proceso, 0); err != nil {
			return err
		}
		permitido := false
		if comoPostulante {
			err := titular(ctx, tx, a)
			if _, ok := proceso.ComoRechazo(err); err != nil && !ok {
				return err
			}
			permitido = err == nil
		}
		if !permitido && comoRevisor {
			if _, err := asignacionActual(ctx, tx, a); err != nil {
				return err
			}
			permitido = true
		}
		if !permitido {
			return casosdeuso.ExpedienteNoAsignado()
		}
		var huella string
		err := tx.QueryRow(ctx, `SELECT d.sha256 FROM documento_inscripcion d
            JOIN archivo_actual_inscripcion a ON a.expediente_id=d.expediente_id AND a.documento_id=d.id
            WHERE d.id=$1 AND d.expediente_id=$2`, id, a.Expediente).Scan(&huella)
		if errors.Is(err, pgx.ErrNoRows) {
			return casosdeuso.ExpedienteNoAsignado()
		}
		if err != nil {
			return err
		}
		for _, copia := range []Copia{d.Principal, d.Replica} {
			cifrado, err := copia.Leer(ctx, id)
			if err != nil {
				continue
			}
			claro, err := d.Cifrador.Descifrar(cifrado)
			if err == nil && huellaPDF(claro) == huella {
				pdf = claro
				a.Actor.Detalle = map[string]any{"documento_id": id, "finalidad": "revision_documental"}
				return auditoriabd.Registrar(ctx, tx, a.Actor)
			}
		}
		return casosdeuso.ErrCustodia
	})
	return pdf, err
}
