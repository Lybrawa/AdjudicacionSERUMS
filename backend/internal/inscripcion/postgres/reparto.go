package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

type Reparto struct{ Pool *pgxpool.Pool }

// repartirPendientes exige el bloqueo del proceso. Las cargas se recalculan entre asignaciones.
func repartirPendientes(ctx context.Context, tx pgx.Tx, procesoID string) error {
	filas, err := tx.Query(ctx, `SELECT e.id,e.usuario FROM expediente_inscripcion e
        JOIN cargo_inscripcion c ON c.expediente_id=e.id
        LEFT JOIN asignacion_inscripcion a ON a.expediente_id=e.id AND a.terminada_en IS NULL
        WHERE e.proceso_id=$1 AND a.id IS NULL ORDER BY c.emitido_en,e.id LIMIT 50`, procesoID)
	if err != nil {
		return err
	}
	type pendiente struct{ id, titular string }
	var expedientes []pendiente
	for filas.Next() {
		var p pendiente
		if err := filas.Scan(&p.id, &p.titular); err != nil {
			filas.Close()
			return err
		}
		expedientes = append(expedientes, p)
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return err
	}
	for _, p := range expedientes {
		var revisor string
		err := tx.QueryRow(ctx, `SELECT r.usuario FROM revisor_inscripcion r
            LEFT JOIN asignacion_inscripcion a ON a.revisor=r.usuario AND a.terminada_en IS NULL
            LEFT JOIN expediente_inscripcion e ON e.id=a.expediente_id AND e.proceso_id=$1
            LEFT JOIN dictamen_inscripcion di ON di.expediente_id=e.id
            WHERE r.habilitado AND r.usuario<>$2
            GROUP BY r.usuario ORDER BY COUNT(e.id) FILTER (WHERE di.expediente_id IS NULL),MAX(a.asignada_en) NULLS FIRST,r.usuario LIMIT 1`,
			procesoID, p.titular).Scan(&revisor)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO asignacion_inscripcion (expediente_id,revisor) VALUES ($1,$2)`, p.id, revisor); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE expediente_inscripcion SET version=version+1 WHERE id=$1`, p.id); err != nil {
			return err
		}
		if err := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{Usuario: auditoria.UsuarioSistema, Accion: "ASIGNAR_REVISION",
			ElementoTipo: "expediente", ElementoID: p.id, Detalle: map[string]any{"revisor": revisor}}); err != nil {
			return err
		}
	}
	return nil
}

func (r Reparto) AtenderPendientes(ctx context.Context) error {
	filas, err := r.Pool.Query(ctx, `SELECT DISTINCT e.proceso_id
        FROM expediente_inscripcion e JOIN proceso p ON p.id=e.proceso_id AND p.estado='LISTO_PARA_CONVOCAR'
        JOIN cargo_inscripcion c ON c.expediente_id=e.id
        WHERE NOT EXISTS (SELECT FROM asignacion_inscripcion a WHERE a.expediente_id=e.id AND a.terminada_en IS NULL)
        AND EXISTS (SELECT FROM revisor_inscripcion rr WHERE rr.habilitado AND rr.usuario<>e.usuario) LIMIT 25`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := plataforma.EnTransaccion(ctx, r.Pool, func(tx pgx.Tx) error {
			p, err := procesobd.BloquearProceso(ctx, tx, id, 0)
			if err != nil {
				return err
			}
			if p.Estado != proceso.ListoParaConvocar {
				return nil
			}
			return repartirPendientes(ctx, tx, id)
		}); err != nil {
			return err
		}
	}
	return nil
}
