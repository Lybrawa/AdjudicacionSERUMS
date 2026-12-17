package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/inscripcion"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

type Aperturas struct{ Pool *pgxpool.Pool }

func (a Aperturas) FechaApertura(ctx context.Context, id string) (*time.Time, error) {
	var fecha time.Time
	err := a.Pool.QueryRow(ctx, "SELECT abierta_en FROM apertura_inscripcion WHERE proceso_id = $1", id).Scan(&fecha)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &fecha, nil
}

func (a Aperturas) Abrir(ctx context.Context, id string, version int, entrada auditoria.Entrada) (resultado casosdeuso.Apertura, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		p, err := procesobd.BloquearProceso(ctx, tx, id, version)
		if err != nil {
			return err
		}
		if p.Estado != proceso.ListoParaConvocar {
			return proceso.Conflicto("PROCESO_NO_DISPONIBLE", "El estado del proceso cambió")
		}
		var abierta, reapertura bool
		err = tx.QueryRow(ctx, `SELECT
            EXISTS (SELECT FROM apertura_inscripcion WHERE proceso_id = $1),
            EXISTS (SELECT FROM reapertura WHERE proceso_id = $1 AND estado IN ('SOLICITADA', 'CONFIRMADA'))`, id).Scan(&abierta, &reapertura)
		if err != nil {
			return err
		}
		if abierta {
			return proceso.Conflicto("INSCRIPCION_YA_ABIERTA", "La apertura solo se registra una vez")
		}
		if reapertura {
			return proceso.Conflicto("REAPERTURA_PENDIENTE", "Resuelva la reapertura antes de abrir la inscripción")
		}
		var c inscripcion.Cronograma
		var cierre int
		var configuracion, padron string
		err = tx.QueryRow(ctx, `SELECT conf.cierre, conf.version_id, pad.version_id,
            i.inicio, i.fin, s.inicio, s.fin, f.inicio
            FROM huella conf
            JOIN huella pad ON pad.proceso_id = conf.proceso_id AND pad.cierre = conf.cierre AND pad.elemento = 'PADRON'
            JOIN hito_cronograma i ON i.configuracion_version_id = conf.version_id AND i.hito = 'INSCRIPCION'
            JOIN hito_cronograma s ON s.configuracion_version_id = conf.version_id AND s.hito = 'SUBSANACION_OBSERVACIONES'
            JOIN hito_cronograma f ON f.configuracion_version_id = conf.version_id AND f.hito = 'PUBLICACION_APTOS_NO_APTOS'
            WHERE conf.proceso_id = $1 AND conf.elemento = 'CONFIGURACION'
              AND conf.cierre = (SELECT max(cierre) FROM huella WHERE proceso_id = $1)`, id).
			Scan(&cierre, &configuracion, &padron, &c.Inscripcion.Inicio, &c.Inscripcion.Fin, &c.Subsanacion.Inicio, &c.Subsanacion.Fin, &c.PublicacionDefinitiva)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.Conflicto("CRONOGRAMA_INSCRIPCION_INVALIDO", "Faltan hitos obligatorios del último cierre")
		}
		if err != nil {
			return err
		}
		var ahora time.Time
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&ahora); err != nil {
			return err
		}
		if err := c.ValidarApertura(ahora); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO apertura_inscripcion (proceso_id, cierre, configuracion_id, padron_id, abierta_en, abierta_por)
            VALUES ($1, $2, $3, $4, $5, $6)`, id, cierre, configuracion, padron, ahora, entrada.Usuario); err != nil {
			return err
		}
		if err := procesobd.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		if err := auditoriabd.Registrar(ctx, tx, entrada); err != nil {
			return err
		}
		resultado = casosdeuso.Apertura{ProcesoID: id, AbiertaEn: ahora.UTC().Format(time.RFC3339Nano),
			Inscripcion: c.Inscripcion, Subsanacion: c.Subsanacion, Version: p.Version}
		return nil
	})
	return resultado, err
}
