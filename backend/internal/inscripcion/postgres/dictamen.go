package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

func (r Revisores) Dictaminar(ctx context.Context, a casosdeuso.AccionExpediente, v casosdeuso.Decision) error {
	return plataforma.EnTransaccion(ctx, r.Pool, func(tx pgx.Tx) error {
		as, err := bloquearParaRevision(ctx, tx, a)
		if err != nil {
			return err
		}
		var previa casosdeuso.Decision
		var clave string
		err = tx.QueryRow(ctx, `SELECT resultado,COALESCE(causal,''),COALESCE(fundamento,''),COALESCE(ppp,''),clave
            FROM dictamen_inscripcion WHERE expediente_id=$1`, a.Expediente).
			Scan(&previa.Resultado, &previa.Causal, &previa.Fundamento, &previa.PPP, &clave)
		if err == nil {
			if clave == a.Clave && previa == v {
				return nil
			}
			return proceso.Conflicto("DICTAMEN_DEFINITIVO", "El expediente ya tiene un dictamen definitivo")
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var version, favorables, impedimentos int
		var ahora time.Time
		var admite, observado, subsanado, vencido bool
		err = tx.QueryRow(ctx, `SELECT e.version,reloj.ahora,
            COALESCE((reloj.ahora>=h.inicio AND reloj.ahora<h.fin AND reloj.ahora<s.inicio)
                OR (reloj.ahora>=s.fin AND reloj.ahora<f.inicio)
                OR (reloj.ahora>=f.inicio AND EXISTS(SELECT FROM verificacion_inscripcion vv
                    WHERE vv.expediente_id=e.id AND vv.resuelta_en>=f.inicio)),false),
            EXISTS(SELECT FROM devolucion_inscripcion WHERE expediente_id=e.id),
            EXISTS(SELECT FROM subsanacion_inscripcion WHERE expediente_id=e.id),reloj.ahora>=s.fin,
            (SELECT COUNT(*) FROM verificacion_inscripcion WHERE expediente_id=e.id AND estado='FAVORABLE'),
            (SELECT COUNT(*) FROM verificacion_inscripcion WHERE expediente_id=e.id AND estado='IMPEDIMENTO')
            FROM expediente_inscripcion e JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id
            LEFT JOIN hito_cronograma h ON h.configuracion_version_id=ap.configuracion_id AND h.hito='REVISION_INSCRIPCIONES'
            LEFT JOIN hito_cronograma s ON s.configuracion_version_id=ap.configuracion_id AND s.hito='SUBSANACION_OBSERVACIONES'
            LEFT JOIN hito_cronograma f ON f.configuracion_version_id=ap.configuracion_id AND f.hito='PUBLICACION_APTOS_NO_APTOS'
            CROSS JOIN (SELECT clock_timestamp() AS ahora) reloj WHERE e.id=$1`, a.Expediente).
			Scan(&version, &ahora, &admite, &observado, &subsanado, &vencido, &favorables, &impedimentos)
		if err != nil {
			return err
		}
		if err = proceso.ExigirVersionVista(a.Version, version); err != nil {
			return err
		}
		if !admite {
			return proceso.Conflicto("FUERA_DE_DICTAMEN", "El cronograma no admite el dictamen en este momento")
		}
		if v.Resultado == "APTO" {
			if favorables != 5 || impedimentos != 0 {
				return proceso.Conflicto("VERIFICACIONES_PENDIENTES", "Apto exige cinco verificaciones favorables")
			}
			if observado && !subsanado {
				return proceso.Conflicto("SUBSANACION_PENDIENTE", "El expediente observado necesita revisión de la subsanación")
			}
			lista, err := ultimasRevisiones(ctx, tx, as)
			if err != nil {
				return err
			}
			if len(lista) != 2 || lista[0].Decision != casosdeuso.Conforme || lista[1].Decision != casosdeuso.Conforme {
				return proceso.Conflicto("REVISION_INCOMPLETA", "Para declarar apto, ambos PDF deben estar conformes")
			}
		} else if v.Causal == "SIN_SUBSANACION" {
			if !observado || subsanado || !vencido {
				return proceso.Conflicto("PLAZO_INVALIDO", "Se requiere una devolución vencida sin subsanar")
			}
		} else if v.Causal == "CORRECCION_INSUFICIENTE" {
			lista, err := ultimasRevisiones(ctx, tx, as)
			if err != nil {
				return err
			}
			if !subsanado || !vencido || len(lista) != 2 || (lista[0].Decision != casosdeuso.Observado && lista[1].Decision != casosdeuso.Observado) {
				return proceso.Conflicto("REVISION_INCOMPLETA", "Revise los dos documentos y fundamente la corrección insuficiente")
			}
		} else if impedimentos == 0 {
			return proceso.Conflicto("IMPEDIMENTO_NO_CONFIRMADO", "El expediente no tiene un impedimento confirmado")
		}
		if _, err = tx.Exec(ctx, `INSERT INTO dictamen_inscripcion
            (expediente_id,asignacion_id,registrado_en,resultado,causal,fundamento,ppp,clave)
            VALUES($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),$8)`,
			a.Expediente, as, ahora, v.Resultado, v.Causal, v.Fundamento, v.PPP, a.Clave); err != nil {
			return err
		}
		if err = encolarAviso(ctx, tx, a.Expediente, v.Resultado); err != nil {
			return err
		}
		a.Actor.Detalle = map[string]any{"resultado": v.Resultado, "causal": v.Causal}
		return auditarYVersionar(ctx, tx, a)
	})
}
