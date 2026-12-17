package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

// VerificacionesSimuladas solo consume respuestas cargadas para el prototipo.
type VerificacionesSimuladas struct {
	Pool *pgxpool.Pool
}

func (v VerificacionesSimuladas) Atender(ctx context.Context) error {
	filas, err := v.Pool.Query(ctx, `SELECT DISTINCT e.proceso_id
        FROM verificacion_inscripcion v JOIN expediente_inscripcion e ON e.id=v.expediente_id
        JOIN proceso p ON p.id=e.proceso_id AND p.estado='LISTO_PARA_CONVOCAR'
        WHERE v.estado='PENDIENTE' AND v.proximo_intento<=clock_timestamp()
        ORDER BY e.proceso_id LIMIT 25`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := v.atenderProceso(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

type consultaSimulada struct {
	expediente, fuente, respuesta string
	intentos                      int
}

func (v VerificacionesSimuladas) atenderProceso(ctx context.Context, id string) error {
	return plataforma.EnTransaccion(ctx, v.Pool, func(tx pgx.Tx) error {
		// Orden de bloqueos compartido con los cambios del expediente y el circuito de integridad.
		p, err := procesobd.BloquearProceso(ctx, tx, id, 0)
		if err != nil {
			return err
		}
		if p.Estado != proceso.ListoParaConvocar {
			return nil
		}
		filas, err := tx.Query(ctx, `SELECT v.expediente_id,v.fuente,COALESCE(r.resultado,'INDISPONIBLE'),v.intentos
            FROM verificacion_inscripcion v JOIN expediente_inscripcion e ON e.id=v.expediente_id
            LEFT JOIN respuesta_simulada_inscripcion r ON r.usuario=e.usuario AND r.fuente=v.fuente
            WHERE e.proceso_id=$1 AND v.estado='PENDIENTE' AND v.proximo_intento<=clock_timestamp()
            ORDER BY v.proximo_intento,v.expediente_id,v.fuente LIMIT 50 FOR UPDATE OF v SKIP LOCKED`, id)
		if err != nil {
			return err
		}
		var lote []consultaSimulada
		for filas.Next() {
			var c consultaSimulada
			if err := filas.Scan(&c.expediente, &c.fuente, &c.respuesta, &c.intentos); err != nil {
				filas.Close()
				return err
			}
			lote = append(lote, c)
		}
		filas.Close()
		if err := filas.Err(); err != nil {
			return err
		}
		for _, c := range lote {
			if err := resolverSimulacion(ctx, tx, c); err != nil {
				return err
			}
		}
		return nil
	})
}

func resolverSimulacion(ctx context.Context, tx pgx.Tx, c consultaSimulada) error {
	if c.respuesta == "INDISPONIBLE" {
		segundos := min(300, 15<<min(c.intentos, 5))
		if _, err := tx.Exec(ctx, `UPDATE verificacion_inscripcion SET intentos=intentos+1,
            proximo_intento=clock_timestamp()+make_interval(secs => $3::double precision)
            WHERE expediente_id=$1 AND fuente=$2`, c.expediente, c.fuente, segundos); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE verificacion_inscripcion SET estado=$3,intentos=intentos+1,
            resuelta_en=clock_timestamp() WHERE expediente_id=$1 AND fuente=$2`, c.expediente, c.fuente, c.respuesta); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE expediente_inscripcion SET version=version+1 WHERE id=$1`, c.expediente); err != nil {
			return err
		}
	}
	return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{Usuario: auditoria.UsuarioSistema,
		Accion: "VERIFICAR_INSCRIPCION_SIMULADA", ElementoTipo: "expediente", ElementoID: c.expediente,
		Detalle: map[string]any{"fuente": c.fuente, "respuesta": c.respuesta, "intento": c.intentos + 1}})
}
