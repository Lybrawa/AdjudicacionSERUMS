package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Los originales del cargo delimitan la única ronda de observaciones publicada.
const observados = `WITH ultimas AS (
 SELECT DISTINCT ON (r.documento_id) r.documento_id,r.decision,d.tipo
 FROM devolucion_inscripcion de JOIN cargo_inscripcion c USING(expediente_id)
 JOIN revision_pdf_inscripcion r ON r.asignacion_id=de.asignacion_id AND r.documento_id IN(c.colegio_id,c.ppp_id)
 JOIN documento_inscripcion d ON d.id=r.documento_id
 WHERE de.expediente_id=$1 ORDER BY r.documento_id,r.id DESC
) `

func ventanaReemplazo(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, a casosdeuso.AccionExpediente, tipo string) (time.Time, error) {
	var version int
	var ahora, inicio, fin time.Time
	var permitido bool
	err := tx.QueryRow(ctx, observados+`SELECT e.version,clock_timestamp(),h.inicio,h.fin,
 EXISTS(SELECT FROM ultimas WHERE decision='OBSERVADO' AND ($2='' OR tipo=$2))
 AND NOT EXISTS(SELECT FROM dictamen_inscripcion WHERE expediente_id=e.id)
 AND NOT EXISTS(SELECT FROM subsanacion_inscripcion WHERE expediente_id=e.id)
 FROM expediente_inscripcion e JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id
 JOIN hito_cronograma h ON h.configuracion_version_id=ap.configuracion_id AND h.hito='SUBSANACION_OBSERVACIONES'
 WHERE e.id=$1`, a.Expediente, tipo).Scan(&version, &ahora, &inicio, &fin, &permitido)
	if err != nil {
		return ahora, err
	}
	if err = proceso.ExigirVersionVista(a.Version, version); err != nil {
		return ahora, err
	}
	if !permitido || p.Estado != proceso.ListoParaConvocar || ahora.Before(inicio) || !ahora.Before(fin) {
		return ahora, proceso.Conflicto("SUBSANACION_CERRADA", "Solo puede reemplazar documentos observados durante el plazo de subsanación")
	}
	return ahora, nil
}

func (d Documentos) Subsanar(ctx context.Context, a casosdeuso.AccionExpediente, ids []string) (r casosdeuso.Recepcion, version int, err error) {
	r.Clase = "SUBSANACION"
	err = plataforma.EnTransaccion(ctx, d.Pool, func(tx pgx.Tx) error {
		p, err := d.bloquear(ctx, tx, a)
		if err != nil {
			return err
		}
		// Tras confirmar, la revisión final ya no determina el conjunto recibido.
		consulta := observados + `SELECT COALESCE(re.documento_id::text,'') FROM ultimas u
 LEFT JOIN reemplazo_inscripcion re ON re.expediente_id=$1 AND re.tipo=u.tipo WHERE u.decision='OBSERVADO'`
		err = tx.QueryRow(ctx, `SELECT s.id,s.emitido_en,e.version FROM subsanacion_inscripcion s JOIN expediente_inscripcion e ON e.id=s.expediente_id WHERE e.id=$1`, a.Expediente).Scan(&r.ID, &r.Instante, &version)
		if err == nil {
			consulta = "SELECT documento_id::text FROM reemplazo_inscripcion WHERE expediente_id=$1"
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		rows, err := tx.Query(ctx, consulta, a.Expediente)
		if err != nil {
			return err
		}
		requeridos, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		slices.Sort(requeridos)
		if len(requeridos) == 0 || requeridos[0] == "" || !slices.Equal(slices.Sorted(slices.Values(ids)), requeridos) {
			return proceso.Invalido("REEMPLAZOS_INCOMPLETOS", "Confirme un reemplazo vigente por cada documento observado")
		}
		if r.ID != "" {
			return nil
		}
		if _, err = ventanaReemplazo(ctx, tx, p, a, ""); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE archivo_actual_inscripcion a SET documento_id=r.documento_id FROM reemplazo_inscripcion r
 WHERE r.expediente_id=$1 AND a.expediente_id=r.expediente_id AND a.tipo=r.tipo`, a.Expediente); err != nil {
			return err
		}
		archivos, err := archivosCargo(ctx, tx, a.Expediente)
		if err != nil {
			return err
		}
		for _, archivo := range archivos {
			if slices.Contains(ids, archivo.ID) {
				if err = d.cotejarCopias(ctx, archivo); err != nil {
					return err
				}
			}
		}
		var profesion string
		if err = tx.QueryRow(ctx, "SELECT profesion FROM expediente_inscripcion WHERE id=$1", a.Expediente).Scan(&profesion); err != nil {
			return err
		}
		r.Instante, err = ventanaReemplazo(ctx, tx, p, a, "")
		if err != nil {
			return err
		}
		r.ID = uuid.NewString()
		pdf, err := d.Firma.Constancia(r.ID, a.Proceso, a.Expediente, profesion, archivos[casosdeuso.Colegiatura].Huella, archivos[casosdeuso.PPP].Huella, r.Instante)
		if err != nil {
			return casosdeuso.ErrFirma
		}
		datos, err := json.Marshal(reciboDatos{PDF: pdf})
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO subsanacion_inscripcion(expediente_id,id,emitido_en,datos_cifrados,clave) VALUES($1,$2,$3,$4,$5)`, a.Expediente, r.ID, r.Instante, d.Cifrador.Cifrar(datos), a.Clave); err != nil {
			return err
		}
		if err = encolarAviso(ctx, tx, a.Expediente, "SUBSANADO"); err != nil {
			return err
		}
		version = a.Version + 1
		return auditarYVersionar(ctx, tx, a)
	})
	return
}
