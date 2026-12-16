package postgres

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

func (r Revisores) Reasignar(ctx context.Context, a casosdeuso.AccionExpediente, v casosdeuso.Reasignacion) (item casosdeuso.EntradaBandeja, err error) {
	if !proceso.EsUUID(a.Expediente) {
		return item, casosdeuso.ExpedienteNoAsignado()
	}
	err = plataforma.EnTransaccion(ctx, r.Pool, func(tx pgx.Tx) error {
		p, err := procesobd.BloquearProceso(ctx, tx, a.Proceso, 0)
		if err != nil {
			return err
		}
		leer := func() (casosdeuso.EntradaBandeja, error) {
			res, err := escanearEntrada(tx.QueryRow(ctx, "SELECT e.id,"+estadoRevision+",c.emitido_en,e.version,COALESCE(a.revisor,'')"+bandejaDesde+
				" WHERE e.id=$1 AND e.proceso_id=$2", a.Expediente, a.Proceso))
			if errors.Is(err, pgx.ErrNoRows) {
				return res, casosdeuso.ExpedienteNoAsignado()
			}
			return res, err
		}
		antes, err := leer()
		if err != nil {
			return err
		}
		var revisor, motivo string
		err = tx.QueryRow(ctx, `SELECT revisor,motivo FROM asignacion_inscripcion
            WHERE expediente_id=$1 AND clave=$2`, a.Expediente, a.Clave).Scan(&revisor, &motivo)
		if err == nil {
			if revisor != v.Revisor || motivo != v.Motivo {
				return proceso.Invalido("IDEMPOTENCIA_EN_CONFLICTO", "Use una clave nueva para una reasignación distinta")
			}
			item = antes
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if p.Estado != proceso.ListoParaConvocar {
			return proceso.Conflicto("REVISION_BLOQUEADA", "El proceso no admite cambios")
		}
		if antes.Estado == "APTO" || antes.Estado == "NO_APTO" {
			return proceso.Conflicto("DICTAMEN_DEFINITIVO", "El expediente ya tiene un dictamen definitivo")
		}
		version, err := strconv.Atoi(antes.Version)
		if err != nil {
			return err
		}
		if err := proceso.ExigirVersionVista(a.Version, version); err != nil {
			return err
		}
		var permitido bool
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM revisor_inscripcion r JOIN expediente_inscripcion e ON e.id=$1
          WHERE r.usuario=$2 AND r.habilitado AND e.usuario<>r.usuario)`, a.Expediente, v.Revisor).Scan(&permitido)
		if err != nil {
			return err
		}
		if !permitido || antes.Revisor == v.Revisor {
			return proceso.Invalido("REVISOR_NO_HABILITADO", "Elija otro revisor habilitado distinto del titular")
		}
		if _, err = tx.Exec(ctx, "UPDATE asignacion_inscripcion SET terminada_en=clock_timestamp() WHERE expediente_id=$1 AND terminada_en IS NULL", a.Expediente); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO asignacion_inscripcion (expediente_id,revisor,motivo,clave) VALUES ($1,$2,$3,$4)",
			a.Expediente, v.Revisor, v.Motivo, a.Clave); err != nil {
			return err
		}
		a.Actor.Detalle = map[string]any{"revisor_anterior": antes.Revisor, "revisor_nuevo": v.Revisor, "motivo": v.Motivo}
		if err = auditarYVersionar(ctx, tx, a); err != nil {
			return err
		}
		item, err = leer()
		return err
	})
	return item, err
}
