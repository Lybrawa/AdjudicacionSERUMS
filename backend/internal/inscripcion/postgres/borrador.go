package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/inscripcion"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/padron"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

type Postulantes struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
}

func (a Postulantes) MisProcesos(ctx context.Context, usuario string) ([]casosdeuso.ProcesoParaRevision, error) {
	rows, err := a.Pool.Query(ctx, `SELECT DISTINCT p.id,concat(p.anio,'-',p.periodo) AS nombre
 FROM apertura_inscripcion a JOIN proceso p ON p.id=a.proceso_id
 JOIN padron_version v ON v.id=a.padron_id
 JOIN identidad_postulante t ON t.usuario=$1
 JOIN postulante_habilitado h ON h.carga_id=v.carga_a_id AND h.tipo_documento=t.tipo_documento
 AND h.numero_documento=t.numero_documento ORDER BY nombre DESC,p.id`, usuario)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[casosdeuso.ProcesoParaRevision])
}

func (a Postulantes) Perfil(ctx context.Context, id, usuario string) (casosdeuso.Perfil, error) {
	return perfilPostulante(ctx, a.Pool, id, usuario)
}

func perfilPostulante(ctx context.Context, q plataforma.Consultor, id, usuario string) (casosdeuso.Perfil, error) {
	filas, err := q.Query(ctx, `SELECT concat_ws(' ', h.nombres, nullif(h.apellido_paterno,''), nullif(h.apellido_materno,'')),
        h.numero_documento,h.profesion_codigo,i.inicio,i.fin,s.inicio,s.fin
        FROM apertura_inscripcion a
        JOIN padron_version v ON v.id = a.padron_id
        JOIN identidad_postulante t ON t.usuario = $2
        JOIN postulante_habilitado h ON h.carga_id=v.carga_a_id AND h.tipo_documento=t.tipo_documento
            AND h.numero_documento=t.numero_documento
        JOIN hito_cronograma i ON i.configuracion_version_id=a.configuracion_id AND i.hito='INSCRIPCION'
        JOIN hito_cronograma s ON s.configuracion_version_id=a.configuracion_id AND s.hito='SUBSANACION_OBSERVACIONES'
        WHERE a.proceso_id=$1 ORDER BY h.profesion_codigo`, id, usuario)
	if err != nil {
		return casosdeuso.Perfil{}, err
	}
	defer filas.Close()
	var p casosdeuso.Perfil
	for filas.Next() {
		var documento, profesion string
		if err := filas.Scan(&p.Nombre, &documento, &profesion, &p.Inscripcion.Inicio, &p.Inscripcion.Fin,
			&p.Subsanacion.Inicio, &p.Subsanacion.Fin); err != nil {
			return casosdeuso.Perfil{}, err
		}
		p.Documento = padron.Enmascarar(documento)
		p.Profesiones = append(p.Profesiones, profesion)
	}
	if err := filas.Err(); err != nil {
		return casosdeuso.Perfil{}, err
	}
	if len(p.Profesiones) == 0 {
		return casosdeuso.Perfil{}, casosdeuso.ProcesoNoDisponible()
	}
	return p, nil
}

func (a Postulantes) Borrador(ctx context.Context, id, usuario string) (casosdeuso.Borrador, error) {
	borrador, _, err := a.leerBorrador(ctx, a.Pool, id, usuario)
	if err != nil {
		return borrador, err
	}
	rows, err := a.Pool.Query(ctx, `SELECT documento_id,tipo FROM archivo_actual_inscripcion WHERE expediente_id=$1 ORDER BY tipo`, borrador.ID)
	if err != nil {
		return borrador, err
	}
	defer rows.Close()
	for rows.Next() {
		var f casosdeuso.Archivo
		if err := rows.Scan(&f.ID, &f.Tipo); err != nil {
			return borrador, err
		}
		f.Estado = "VALIDADO"
		borrador.Archivos = append(borrador.Archivos, f)
	}
	if err := rows.Err(); err != nil {
		return borrador, err
	}
	rows.Close()
	var r casosdeuso.Recepcion
	err = a.Pool.QueryRow(ctx, "SELECT id,emitido_en FROM cargo_inscripcion WHERE expediente_id=$1", borrador.ID).Scan(&r.ID, &r.Instante)
	if errors.Is(err, pgx.ErrNoRows) {
		return borrador, nil
	}
	if err != nil {
		return borrador, err
	}
	r.Clase = "INSCRIPCION"
	borrador.Recepcion = &r
	err = a.Pool.QueryRow(ctx, `SELECT resultado,COALESCE(causal,''),COALESCE(ppp,'')
		FROM dictamen_inscripcion WHERE expediente_id=$1`, borrador.ID).
		Scan(&borrador.Dictamen.Resultado, &borrador.Dictamen.Causal, &borrador.Dictamen.PPP)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return borrador, err
	}
	pendientes, err := a.Pool.Query(ctx, "SELECT fuente FROM verificacion_inscripcion WHERE expediente_id=$1 AND estado='PENDIENTE' ORDER BY fuente", borrador.ID)
	if err != nil {
		return borrador, err
	}
	borrador.Pendientes, err = pgx.CollectRows(pendientes, pgx.RowTo[string])
	if err != nil {
		return borrador, err
	}
	var asignacion string
	var ventana inscripcion.Periodo
	err = a.Pool.QueryRow(ctx, `SELECT d.asignacion_id,h.inicio,h.fin FROM devolucion_inscripcion d
        JOIN expediente_inscripcion e ON e.id=d.expediente_id
        JOIN apertura_inscripcion ap ON ap.proceso_id=e.proceso_id
        JOIN hito_cronograma h ON h.configuracion_version_id=ap.configuracion_id AND h.hito='SUBSANACION_OBSERVACIONES'
        WHERE d.expediente_id=$1`, borrador.ID).Scan(&asignacion, &ventana.Inicio, &ventana.Fin)
	if errors.Is(err, pgx.ErrNoRows) {
		return borrador, nil
	}
	if err != nil {
		return borrador, err
	}
	lista, err := ultimasRevisiones(ctx, a.Pool, asignacion)
	if err != nil {
		return borrador, err
	}
	for _, v := range lista {
		if v.Decision == casosdeuso.Observado {
			v.Decision = ""
			borrador.Observaciones = append(borrador.Observaciones, v)
		}
	}
	borrador.VentanaSubsanacion = &ventana
	var recibo casosdeuso.Recepcion
	recibo.Clase = "SUBSANACION"
	err = a.Pool.QueryRow(ctx, "SELECT id,emitido_en FROM subsanacion_inscripcion WHERE expediente_id=$1", borrador.ID).Scan(&recibo.ID, &recibo.Instante)
	if err == nil {
		borrador.Constancia = &recibo
		borrador.Observaciones = nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return borrador, err
	} else if borrador.Dictamen.Resultado == "" {
		if err = a.Pool.QueryRow(ctx, "SELECT clock_timestamp()>=$1::timestamptz AND clock_timestamp()<$2::timestamptz", ventana.Inicio, ventana.Fin).Scan(&borrador.PuedeSubsanar); err != nil {
			return borrador, err
		}
		filas, err := a.Pool.Query(ctx, "SELECT documento_id,tipo,'VALIDADO' FROM reemplazo_inscripcion WHERE expediente_id=$1", borrador.ID)
		if err != nil {
			return borrador, err
		}
		borrador.Reemplazos, err = pgx.CollectRows(filas, pgx.RowToStructByPos[casosdeuso.Archivo])
		if err != nil {
			return borrador, err
		}
	}
	return borrador, nil
}

func (a Postulantes) leerBorrador(ctx context.Context, q plataforma.Consultor, id, usuario string) (casosdeuso.Borrador, string, error) {
	var b casosdeuso.Borrador
	var cifrado []byte
	var clave string
	err := q.QueryRow(ctx, `SELECT id,profesion,paso,contacto_cifrado,version,clave_guardado
        FROM expediente_inscripcion WHERE proceso_id=$1 AND usuario=$2`, id, usuario).
		Scan(&b.ID, &b.Datos.Profesion, &b.Datos.Paso, &cifrado, &b.Version, &clave)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, "", casosdeuso.SinBorrador()
	}
	if err != nil {
		return b, "", err
	}
	claro, err := a.Cifrador.Descifrar(cifrado)
	if err != nil {
		return b, "", err
	}
	var contacto casosdeuso.Datos
	if err := json.Unmarshal(claro, &contacto); err != nil {
		return b, "", err
	}
	b.Datos.Correo, b.Datos.Celular = contacto.Correo, contacto.Celular
	return b, clave, nil
}

func (a Postulantes) Guardar(ctx context.Context, id, usuario string, d casosdeuso.Datos, version int, clave string) (b casosdeuso.Borrador, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		p, err := procesopg.BloquearProceso(ctx, tx, id, 0)
		if err != nil {
			return err
		}
		perfil, err := perfilPostulante(ctx, tx, id, usuario)
		if err != nil {
			return err
		}
		if !slices.Contains(perfil.Profesiones, d.Profesion) {
			return proceso.Invalido("PROFESION_NO_HABILITADA", "Elija una profesión de su padrón")
		}
		var emitido bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM cargo_inscripcion c JOIN expediente_inscripcion e ON e.id=c.expediente_id
 WHERE e.proceso_id=$1 AND e.usuario=$2)`, id, usuario).Scan(&emitido); err != nil {
			return err
		}
		if emitido {
			return proceso.Conflicto("INSCRIPCION_CONFIRMADA", "Ya existe un cargo de inscripción")
		}
		anterior, anteriorClave, err := a.leerBorrador(ctx, tx, id, usuario)
		rechazo, esRechazo := proceso.ComoRechazo(err)
		nuevo := esRechazo && rechazo.Codigo == "BORRADOR_NO_ENCONTRADO"
		if err != nil && !nuevo {
			return err
		}
		if !nuevo && anteriorClave == clave {
			if anterior.Datos != d {
				return proceso.Invalido("IDEMPOTENCIA_EN_CONFLICTO", "Use una clave nueva para un contenido distinto")
			}
			b = anterior
			return nil
		}
		var ahora time.Time
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&ahora); err != nil {
			return err
		}
		if p.Estado != proceso.ListoParaConvocar || !perfil.Inscripcion.Incluye(ahora) {
			return proceso.Conflicto("INSCRIPCION_CERRADA", "El proceso no admite cambios de inscripción en este momento")
		}
		if (nuevo && version != 0) || (!nuevo && version != anterior.Version) {
			return proceso.Precondicion("VERSION_DESACTUALIZADA", "Vuelva a consultar el estado del borrador")
		}
		claro, err := json.Marshal(casosdeuso.Datos{Correo: d.Correo, Celular: d.Celular})
		if err != nil {
			return err
		}
		cifrado := a.Cifrador.Cifrar(claro)
		b.Datos = d
		if nuevo {
			return tx.QueryRow(ctx, `INSERT INTO expediente_inscripcion
                (proceso_id,usuario,profesion,paso,contacto_cifrado,clave_guardado)
                VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,version`, id, usuario, d.Profesion, d.Paso, cifrado, clave).Scan(&b.ID, &b.Version)
		}
		if anterior.Datos.Profesion != d.Profesion {
			if _, err := tx.Exec(ctx, "DELETE FROM archivo_actual_inscripcion WHERE expediente_id=$1", anterior.ID); err != nil {
				return err
			}
		}
		return tx.QueryRow(ctx, `UPDATE expediente_inscripcion SET profesion=$2,paso=$3,contacto_cifrado=$4,
            clave_guardado=$5,version=version+1 WHERE id=$1 RETURNING id,version`, anterior.ID, d.Profesion, d.Paso, cifrado, clave).Scan(&b.ID, &b.Version)
	})
	return b, err
}
