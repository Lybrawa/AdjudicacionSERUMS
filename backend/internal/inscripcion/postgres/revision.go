package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

type Revisores struct{ Pool *pgxpool.Pool }

func (r Revisores) MisProcesos(ctx context.Context, usuario string) ([]casosdeuso.ProcesoParaRevision, error) {
	rows, err := r.Pool.Query(ctx, `SELECT DISTINCT p.id,concat(p.anio,'-',p.periodo) AS nombre
        FROM asignacion_inscripcion a JOIN revisor_inscripcion r ON r.usuario=a.revisor AND r.habilitado
        JOIN expediente_inscripcion e ON e.id=a.expediente_id JOIN proceso p ON p.id=e.proceso_id
        WHERE a.revisor=$1 AND a.terminada_en IS NULL ORDER BY nombre DESC,p.id`, usuario)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lista := []casosdeuso.ProcesoParaRevision{}
	for rows.Next() {
		var p casosdeuso.ProcesoParaRevision
		if err := rows.Scan(&p.ID, &p.Nombre); err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, rows.Err()
}

const estadoRevision = `CASE WHEN di.resultado IS NOT NULL THEN di.resultado
    WHEN EXISTS(SELECT FROM subsanacion_inscripcion WHERE expediente_id=e.id) THEN 'SUBSANADO'
    WHEN de.expediente_id IS NOT NULL THEN 'OBSERVADO'
    WHEN a.id IS NULL THEN 'PENDIENTE_ASIGNACION' ELSE 'INSCRITO' END`

const bandejaDesde = ` FROM expediente_inscripcion e JOIN cargo_inscripcion c ON c.expediente_id=e.id
    LEFT JOIN asignacion_inscripcion a ON a.expediente_id=e.id AND a.terminada_en IS NULL
    LEFT JOIN devolucion_inscripcion de ON de.expediente_id=e.id
    LEFT JOIN dictamen_inscripcion di ON di.expediente_id=e.id `

func (r Revisores) Bandeja(ctx context.Context, id, usuario string, admin bool, estado, cursor string) (casosdeuso.Bandeja, error) {
	if !proceso.EsUUID(id) {
		return casosdeuso.Bandeja{}, casosdeuso.ExpedienteNoAsignado()
	}
	switch estado {
	case "", "SUBSANADO", "INSCRITO", "OBSERVADO", "PENDIENTE_ASIGNACION", "APTO", "NO_APTO":
	default:
		return casosdeuso.Bandeja{}, proceso.PeticionInvalida("FILTRO_INVALIDO", "Seleccione un estado válido")
	}
	var despues *time.Time
	var clave *string
	if cursor != "" {
		fecha, oid, ok := strings.Cut(cursor, "|")
		t, err := time.Parse(time.RFC3339Nano, fecha)
		if !ok || err != nil || !proceso.EsUUID(oid) {
			return casosdeuso.Bandeja{}, proceso.PeticionInvalida("CURSOR_INVALIDO", "Cursor de bandeja inválido")
		}
		despues, clave = &t, &oid
	}
	filas, err := r.Pool.Query(ctx, "SELECT e.id,"+estadoRevision+",c.emitido_en,e.version,COALESCE(a.revisor,'')"+bandejaDesde+
		` WHERE e.proceso_id=$1 AND ($2 OR (a.revisor=$3 AND EXISTS
            (SELECT FROM revisor_inscripcion rr WHERE rr.usuario=a.revisor AND rr.habilitado)))
            AND ($4='' OR (`+estadoRevision+`)=$4)
            AND ($5::timestamptz IS NULL OR (c.emitido_en,e.id)>($5::timestamptz,$6::uuid))
          ORDER BY c.emitido_en,e.id LIMIT 51`, id, admin, usuario, estado, despues, clave)
	if err != nil {
		return casosdeuso.Bandeja{}, err
	}
	defer filas.Close()
	b := casosdeuso.Bandeja{Items: []casosdeuso.EntradaBandeja{}}
	for filas.Next() {
		item, err := escanearEntrada(filas)
		if err != nil {
			return b, err
		}
		if len(b.Items) == 50 {
			ultimo := b.Items[49]
			b.Siguiente = ultimo.Recibido.UTC().Format(time.RFC3339Nano) + "|" + ultimo.Expediente
			break
		}
		if !admin {
			item.Revisor = ""
		}
		b.Items = append(b.Items, item)
	}
	return b, filas.Err()
}

func escanearEntrada(f pgx.Row) (i casosdeuso.EntradaBandeja, err error) {
	var version int
	err = f.Scan(&i.Expediente, &i.Estado, &i.Recibido, &version, &i.Revisor)
	i.Version = strconv.Itoa(version)
	return i, err
}

// asignacionActual verifica titularidad del revisor y estado de su habilitación.
func asignacionActual(ctx context.Context, q plataforma.Consultor, a casosdeuso.AccionExpediente) (string, error) {
	if !proceso.EsUUID(a.Proceso) || !proceso.EsUUID(a.Expediente) {
		return "", casosdeuso.ExpedienteNoAsignado()
	}
	var id string
	err := q.QueryRow(ctx, `SELECT a.id FROM asignacion_inscripcion a
        JOIN expediente_inscripcion e ON e.id=a.expediente_id
        JOIN revisor_inscripcion r ON r.usuario=a.revisor AND r.habilitado
        WHERE e.id=$1 AND e.proceso_id=$2 AND a.revisor=$3 AND a.terminada_en IS NULL`,
		a.Expediente, a.Proceso, a.Actor.Usuario).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", casosdeuso.ExpedienteNoAsignado()
	}
	return id, err
}

func (r Revisores) Detalle(ctx context.Context, a casosdeuso.AccionExpediente) (d casosdeuso.DetalleRevision, err error) {
	d = casosdeuso.DetalleRevision{
		Archivos: []casosdeuso.Archivo{}, Revisiones: []casosdeuso.Revision{}, Observaciones: []casosdeuso.Revision{},
		Pendientes: []string{}, Recepciones: []casosdeuso.Recepcion{},
	}
	err = pgx.BeginTxFunc(ctx, r.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		asignacion, err := asignacionActual(ctx, tx, a)
		if err != nil {
			return err
		}
		var recibo casosdeuso.Recepcion
		var publicada *string
		var dictamen string
		err = tx.QueryRow(ctx, `SELECT e.id,e.profesion,e.version,c.id,c.emitido_en,de.asignacion_id,h.inicio,h.fin,
            COALESCE(di.resultado,''),COALESCE(di.causal,''),COALESCE(di.ppp,''),
            EXISTS(SELECT FROM verificacion_inscripcion WHERE expediente_id=e.id AND estado='IMPEDIMENTO')
            FROM expediente_inscripcion e JOIN cargo_inscripcion c ON c.expediente_id=e.id
            JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id
            JOIN hito_cronograma h ON h.configuracion_version_id=ap.configuracion_id AND h.hito='SUBSANACION_OBSERVACIONES'
            LEFT JOIN devolucion_inscripcion de ON de.expediente_id=e.id
            LEFT JOIN dictamen_inscripcion di ON di.expediente_id=e.id WHERE e.id=$1`, a.Expediente).
			Scan(&d.ID, &d.Profesion, &d.Version, &recibo.ID, &recibo.Instante, &publicada, &d.VentanaSubsanacion.Inicio, &d.VentanaSubsanacion.Fin,
				&dictamen, &d.Causal, &d.PPP, &d.ImpedimentoConfirmado)
		if err != nil {
			return err
		}
		recibo.Clase = "INSCRIPCION"
		d.Recepciones = append(d.Recepciones, recibo)
		d.Estado = "INSCRITO"
		if publicada != nil {
			d.Estado = "OBSERVADO"
			lista, err := ultimasRevisiones(ctx, tx, *publicada)
			if err != nil {
				return err
			}
			for _, v := range lista {
				if v.Decision == casosdeuso.Observado {
					v.Decision = ""
					d.Observaciones = append(d.Observaciones, v)
				}
			}
		}
		var constancia casosdeuso.Recepcion
		err = tx.QueryRow(ctx, "SELECT id,emitido_en FROM subsanacion_inscripcion WHERE expediente_id=$1", a.Expediente).Scan(&constancia.ID, &constancia.Instante)
		if err == nil {
			constancia.Clase = "SUBSANACION"
			d.Recepciones = append(d.Recepciones, constancia)
			d.Estado = "SUBSANADO"
			d.Observaciones = []casosdeuso.Revision{}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if dictamen != "" {
			d.Estado = dictamen
		}
		archivos, err := archivosCargo(ctx, tx, a.Expediente)
		if err != nil {
			return err
		}
		for _, tipo := range []string{casosdeuso.Colegiatura, casosdeuso.PPP} {
			if f, ok := archivos[tipo]; ok {
				d.Archivos = append(d.Archivos, casosdeuso.Archivo{ID: f.ID, Tipo: tipo, Estado: "VALIDADO"})
			}
		}
		d.Revisiones, err = ultimasRevisiones(ctx, tx, asignacion)
		if err != nil {
			return err
		}
		filas, err := tx.Query(ctx, "SELECT fuente FROM verificacion_inscripcion WHERE expediente_id=$1 AND estado='PENDIENTE' ORDER BY fuente", a.Expediente)
		if err != nil {
			return err
		}
		pendientes, err := pgx.CollectRows(filas, pgx.RowTo[string])
		d.Pendientes = append(d.Pendientes, pendientes...)
		return err
	})
	return d, err
}

func ultimasRevisiones(ctx context.Context, q plataforma.Consultor, asignacion string) ([]casosdeuso.Revision, error) {
	filas, err := q.Query(ctx, `SELECT DISTINCT ON (documento_id) documento_id,decision,COALESCE(causal,''),COALESCE(detalle,'')
        FROM revision_pdf_inscripcion r WHERE asignacion_id=$1 AND EXISTS (SELECT FROM archivo_actual_inscripcion ac JOIN asignacion_inscripcion ai ON ai.expediente_id=ac.expediente_id WHERE ai.id=$1 AND ac.documento_id=r.documento_id) ORDER BY documento_id,id DESC`, asignacion)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	lista := []casosdeuso.Revision{}
	for filas.Next() {
		var v casosdeuso.Revision
		if err := filas.Scan(&v.Documento, &v.Decision, &v.Causal, &v.Explicacion); err != nil {
			return nil, err
		}
		lista = append(lista, v)
	}
	return lista, filas.Err()
}

func bloquearParaRevision(ctx context.Context, tx pgx.Tx, a casosdeuso.AccionExpediente) (string, error) {
	if !proceso.EsUUID(a.Expediente) {
		return "", casosdeuso.ExpedienteNoAsignado()
	}
	p, err := procesobd.BloquearProceso(ctx, tx, a.Proceso, 0)
	if err != nil {
		return "", err
	}
	asignacion, err := asignacionActual(ctx, tx, a)
	if err != nil {
		return "", err
	}
	if p.Estado != proceso.ListoParaConvocar {
		return "", proceso.Conflicto("REVISION_BLOQUEADA", "El proceso no admite cambios")
	}
	return asignacion, nil
}

func exigirRevisionInicial(ctx context.Context, tx pgx.Tx, a casosdeuso.AccionExpediente) (time.Time, error) {
	var version int
	var ahora time.Time
	var definida, admite, devuelto, definitivo bool
	err := tx.QueryRow(ctx, `SELECT e.version,reloj.ahora,h.inicio IS NOT NULL,
            COALESCE(reloj.ahora>=h.inicio AND reloj.ahora<h.fin AND reloj.ahora<s.inicio,false),
            EXISTS(SELECT FROM devolucion_inscripcion WHERE expediente_id=e.id),
            EXISTS(SELECT FROM dictamen_inscripcion WHERE expediente_id=e.id)
        FROM expediente_inscripcion e JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id
        LEFT JOIN hito_cronograma h ON h.configuracion_version_id=ap.configuracion_id AND h.hito='REVISION_INSCRIPCIONES'
        LEFT JOIN hito_cronograma s ON s.configuracion_version_id=ap.configuracion_id AND s.hito='SUBSANACION_OBSERVACIONES'
        CROSS JOIN (SELECT clock_timestamp() AS ahora) reloj WHERE e.id=$1`, a.Expediente).
		Scan(&version, &ahora, &definida, &admite, &devuelto, &definitivo)
	if err != nil {
		return time.Time{}, err
	}
	if err = proceso.ExigirVersionVista(a.Version, version); err != nil {
		return time.Time{}, err
	}
	if !definida || !admite {
		return time.Time{}, proceso.Conflicto("FUERA_DE_REVISION", "La revisión inicial está fuera de su ventana oficial")
	}
	if definitivo {
		return time.Time{}, proceso.Conflicto("DICTAMEN_DEFINITIVO", "El expediente ya tiene un dictamen definitivo")
	}
	if devuelto {
		return time.Time{}, proceso.Conflicto("EXPEDIENTE_DEVUELTO", "Las observaciones ya fueron notificadas")
	}
	return ahora, nil
}

func (r Revisores) RegistrarRevision(ctx context.Context, a casosdeuso.AccionExpediente, v casosdeuso.Revision) error {
	return plataforma.EnTransaccion(ctx, r.Pool, func(tx pgx.Tx) error {
		as, err := bloquearParaRevision(ctx, tx, a)
		if err != nil {
			return err
		}
		var previa casosdeuso.Revision
		err = tx.QueryRow(ctx, `SELECT documento_id,decision,COALESCE(causal,''),COALESCE(detalle,'')
            FROM revision_pdf_inscripcion WHERE asignacion_id=$1 AND clave=$2`, as, a.Clave).
			Scan(&previa.Documento, &previa.Decision, &previa.Causal, &previa.Explicacion)
		if err == nil {
			if previa != v {
				return proceso.Invalido("IDEMPOTENCIA_EN_CONFLICTO", "Use una clave nueva para una revisión distinta")
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var subsanado, final bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM subsanacion_inscripcion WHERE expediente_id=e.id),
 clock_timestamp()>=h.fin AND clock_timestamp()<f.inicio AND NOT EXISTS(SELECT FROM dictamen_inscripcion WHERE expediente_id=e.id)
 FROM expediente_inscripcion e JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id
 JOIN hito_cronograma h ON h.configuracion_version_id=ap.configuracion_id AND h.hito='SUBSANACION_OBSERVACIONES'
 JOIN hito_cronograma f ON f.configuracion_version_id=ap.configuracion_id AND f.hito='PUBLICACION_APTOS_NO_APTOS'
 WHERE e.id=$1`, a.Expediente).Scan(&subsanado, &final)
		if err != nil {
			return err
		}
		if subsanado {
			if !final {
				return proceso.Conflicto("FUERA_DE_REVISION", "La revisión final requiere un expediente pendiente dentro del plazo final")
			}
			var version int
			if err = tx.QueryRow(ctx, "SELECT version FROM expediente_inscripcion WHERE id=$1", a.Expediente).Scan(&version); err != nil {
				return err
			}
			if err = proceso.ExigirVersionVista(a.Version, version); err != nil {
				return err
			}
		} else if _, err = exigirRevisionInicial(ctx, tx, a); err != nil {
			return err
		}
		var vigente bool
		err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM archivo_actual_inscripcion WHERE expediente_id=$1 AND documento_id=$2)",
			a.Expediente, v.Documento).Scan(&vigente)
		if err != nil {
			return err
		}
		if !vigente {
			return proceso.Invalido("DOCUMENTO_INVALIDO", "El PDF no pertenece a este expediente")
		}
		if _, err = tx.Exec(ctx, `INSERT INTO revision_pdf_inscripcion(asignacion_id,documento_id,decision,causal,detalle,clave)
            VALUES($1,$2,$3,NULLIF($4,''),NULLIF($5,''),$6)`, as, v.Documento, v.Decision, v.Causal, v.Explicacion, a.Clave); err != nil {
			return err
		}
		a.Actor.Detalle = map[string]any{"documento_id": v.Documento, "decision": v.Decision, "causal": v.Causal}
		return auditarYVersionar(ctx, tx, a)
	})
}

func auditarYVersionar(ctx context.Context, tx pgx.Tx, a casosdeuso.AccionExpediente) error {
	if _, err := tx.Exec(ctx, "UPDATE expediente_inscripcion SET version=version+1 WHERE id=$1", a.Expediente); err != nil {
		return err
	}
	return auditoriabd.Registrar(ctx, tx, a.Actor)
}

func (r Revisores) Devolver(ctx context.Context, a casosdeuso.AccionExpediente) error {
	return plataforma.EnTransaccion(ctx, r.Pool, func(tx pgx.Tx) error {
		as, err := bloquearParaRevision(ctx, tx, a)
		if err != nil {
			return err
		}
		var mismo bool
		if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM devolucion_inscripcion WHERE expediente_id=$1 AND asignacion_id=$2 AND clave=$3)", a.Expediente, as, a.Clave).Scan(&mismo); err != nil || mismo {
			return err
		}
		ahora, err := exigirRevisionInicial(ctx, tx, a)
		if err != nil {
			return err
		}
		lista, err := ultimasRevisiones(ctx, tx, as)
		if err != nil {
			return err
		}
		if len(lista) != 2 {
			return proceso.Conflicto("REVISION_INCOMPLETA", "Revise ambos documentos antes de devolver")
		}
		if lista[0].Decision != casosdeuso.Observado && lista[1].Decision != casosdeuso.Observado {
			return proceso.Conflicto("SIN_OBSERVACIONES", "Para devolver se requiere al menos una observación")
		}
		if _, err = tx.Exec(ctx, `INSERT INTO devolucion_inscripcion(expediente_id,asignacion_id,registrada_en,clave)
            VALUES($1,$2,$3,$4)`, a.Expediente, as, ahora, a.Clave); err != nil {
			return err
		}
		if err = encolarAviso(ctx, tx, a.Expediente, "OBSERVADO"); err != nil {
			return err
		}
		return auditarYVersionar(ctx, tx, a)
	})
}
