package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

type Entrega struct {
	casosdeuso.Cierre
	Proceso   string
	Instante  time.Time
	Registros json.RawMessage
}

const leerEntrega = `SELECT id,version,inscritos,aptos,no_aptos,huella,instante,registros FROM entrega_inscripcion WHERE proceso_id=$1`

func entregaDesde(f pgx.Row, id string) (e Entrega, err error) {
	e.Proceso = id
	var datos []byte
	err = f.Scan(&e.ID, &e.Version, &e.Inscritos, &e.Aptos, &e.NoAptos, &e.Huella, &e.Instante, &datos)
	e.Registros = datos
	return
}

func (r Revisores) Resumen(ctx context.Context, id string) (s casosdeuso.ResumenRevision, err error) {
	if !proceso.EsUUID(id) {
		return s, casosdeuso.ProcesoNoDisponible()
	}
	err = r.Pool.QueryRow(ctx, `SELECT clock_timestamp()>=i.fin,clock_timestamp()>=f.inicio,
 COALESCE(ent.id::text,''),COALESCE(ent.version,0),COALESCE(ent.huella,''),
 count(c.id),count(*) FILTER(WHERE d.resultado='APTO'),count(*) FILTER(WHERE d.resultado='NO_APTO'),
 count(c.id) FILTER(WHERE EXISTS(SELECT FROM verificacion_inscripcion v WHERE v.expediente_id=e.id AND v.estado='PENDIENTE'))
 FROM apertura_inscripcion ap
 JOIN hito_cronograma i ON i.configuracion_version_id=ap.configuracion_id AND i.hito='INSCRIPCION'
 JOIN hito_cronograma f ON f.configuracion_version_id=ap.configuracion_id AND f.hito='PUBLICACION_APTOS_NO_APTOS'
 LEFT JOIN entrega_inscripcion ent ON ent.proceso_id=ap.proceso_id
 LEFT JOIN expediente_inscripcion e ON e.proceso_id=ap.proceso_id
 LEFT JOIN cargo_inscripcion c ON c.expediente_id=e.id
 LEFT JOIN dictamen_inscripcion d ON d.expediente_id=c.expediente_id
 WHERE ap.proceso_id=$1 GROUP BY i.fin,f.inicio,ent.id,ent.version,ent.huella`, id).
		Scan(&s.InscripcionTerminada, &s.PlazoVencido, &s.ID, &s.Version, &s.Huella, &s.Inscritos, &s.Aptos, &s.NoAptos, &s.VerificacionesPendientes)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, casosdeuso.ProcesoNoDisponible()
	}
	return
}

// EntregaParaMerito solo devuelve la versión congelada, sin recalcular los registros.
func (r Revisores) EntregaParaMerito(ctx context.Context, id string, version int) (Entrega, error) {
	e, err := entregaDesde(r.Pool.QueryRow(ctx, leerEntrega+" AND version=$2", id, version), id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Entrega{}, proceso.Conflicto("PENDIENTE", "Aún no existe esa entrega")
	}
	return e, err
}

func (r Revisores) Cerrar(ctx context.Context, a casosdeuso.AccionExpediente) (c casosdeuso.Cierre, err error) {
	if !proceso.EsUUID(a.Proceso) {
		return c, casosdeuso.ProcesoNoDisponible()
	}
	err = plataforma.EnTransaccion(ctx, r.Pool, func(tx pgx.Tx) error {
		p, err := procesobd.BloquearProceso(ctx, tx, a.Proceso, 0)
		if err != nil {
			return err
		}
		previa, err := entregaDesde(tx.QueryRow(ctx, leerEntrega, a.Proceso), a.Proceso)
		if err == nil {
			c = previa.Cierre
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err = proceso.ExigirVersionVista(a.Version, p.Version); err != nil {
			return err
		}
		var vencido bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM apertura_inscripcion ap JOIN hito_cronograma h
 ON h.configuracion_version_id=ap.configuracion_id AND h.hito='INSCRIPCION'
 WHERE ap.proceso_id=$1 AND clock_timestamp()>=h.fin)`, a.Proceso).Scan(&vencido)
		if err != nil {
			return err
		}
		if !vencido || p.Estado != proceso.ListoParaConvocar {
			return proceso.Conflicto("CIERRE_NO_DISPONIBLE", "El proceso debe estar habilitado y la inscripción debe haber terminado")
		}
		var pendientes int
		err = tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE d.resultado='APTO'),count(*) FILTER(WHERE d.resultado='NO_APTO'),
 count(*) FILTER(WHERE EXISTS(SELECT FROM verificacion_inscripcion v WHERE v.expediente_id=e.id AND v.estado='PENDIENTE'))
 FROM expediente_inscripcion e JOIN cargo_inscripcion c ON c.expediente_id=e.id
 LEFT JOIN dictamen_inscripcion d ON d.expediente_id=e.id WHERE e.proceso_id=$1`, a.Proceso).Scan(&c.Inscritos, &c.Aptos, &c.NoAptos, &pendientes)
		if err != nil {
			return err
		}
		if pendientes > 0 || c.Inscritos != c.Aptos+c.NoAptos {
			return proceso.Conflicto("REVISION_PENDIENTE", "Faltan dictámenes o verificaciones externas. Revise la bandeja antes de cerrar")
		}
		var registros []byte
		var total int
		err = tx.QueryRow(ctx, `SELECT count(*),COALESCE(jsonb_agg(jsonb_build_object(
 'expedienteId',e.id,'cargaId',h.carga_id,'fila',h.fila_origen,'profesion',e.profesion,
 'nota',h.nota::text,'ppp',d.ppp,'inscritoEn',c.emitido_en) ORDER BY e.id),'[]'::jsonb)::text
 FROM expediente_inscripcion e JOIN cargo_inscripcion c ON c.expediente_id=e.id
 JOIN dictamen_inscripcion d ON d.expediente_id=e.id AND d.resultado='APTO'
 JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id JOIN padron_version pv ON pv.id=ap.padron_id
 JOIN identidad_postulante i ON i.usuario=e.usuario JOIN postulante_habilitado h ON h.carga_id=pv.carga_a_id
 AND h.tipo_documento=i.tipo_documento AND h.numero_documento=i.numero_documento AND h.profesion_codigo=e.profesion
 WHERE e.proceso_id=$1`, a.Proceso).Scan(&total, &registros)
		if err != nil {
			return err
		}
		if total != c.Aptos {
			return proceso.Conflicto("PADRON_INCONSISTENTE", "Revise las referencias al padrón congelado")
		}
		suma := sha256.Sum256(registros)
		c.Huella = hex.EncodeToString(suma[:])
		c.Version = 1
		err = tx.QueryRow(ctx, `INSERT INTO entrega_inscripcion(proceso_id,version,inscritos,aptos,no_aptos,huella,registros)
 VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`, a.Proceso, c.Version, c.Inscritos, c.Aptos, c.NoAptos, c.Huella, registros).Scan(&c.ID)
		if err != nil {
			return err
		}
		if err = procesobd.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		a.Actor.Detalle = map[string]any{"entrega_id": c.ID, "aptos": c.Aptos, "no_aptos": c.NoAptos, "huella": c.Huella}
		return auditoriabd.Registrar(ctx, tx, a.Actor)
	})
	return
}
