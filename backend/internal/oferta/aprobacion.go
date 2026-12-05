package oferta

import (
	"context"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Acciones de auditoría de la decisión sobre la oferta.
const (
	AccionAprobar  = "OFERTA_APROBAR"
	AccionDevolver = "OFERTA_DEVOLVER"
)

// decidible bloquea el proceso y la versión y exige que sea la versión nacional vigente en borrador.
func decidible(ctx context.Context, tx pgx.Tx, procesoID, versionID string) (*proceso.Proceso, *Version, error) {
	p, err := proceso.BloquearProceso(ctx, tx, procesoID, 0)
	if err != nil {
		return nil, nil, err
	}
	if err := proceso.ExigirModificable(ctx, tx, p, proceso.ElementoOferta); err != nil {
		return nil, nil, err
	}
	v, err := VersionDe(ctx, tx, procesoID, versionID)
	if err != nil {
		return nil, nil, err
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM oferta_version WHERE id = $1 FOR UPDATE`, v.ID); err != nil {
		return nil, nil, err
	}
	switch {
	case v.Ambito != AmbitoNacional:
		return nil, nil, proceso.NuevoRechazo(http.StatusConflict, "VERSION_NO_NACIONAL",
			"Solo se decide sobre la oferta nacional; consolide primero las cargas de las instituciones")
	case v.Estado == EstadoReemplazada:
		return nil, nil, proceso.NuevoRechazo(http.StatusConflict, "VERSION_REEMPLAZADA",
			"Esta versión fue reemplazada por una carga nueva; revise la versión vigente")
	case v.Estado != EstadoBorrador:
		return nil, nil, proceso.NuevoRechazo(http.StatusConflict, "VERSION_NO_BORRADOR",
			"Solo se decide sobre una oferta en borrador; una oferta devuelta se corrige con una carga nueva (RN-058)")
	}
	return p, v, nil
}

// Aprobar aprueba la oferta nacional en borrador con el número de resolución (RN-009), por un
// Aprobador que no la cargó (RN-010, RN-056). La carga pasa a APROBADA.
func Aprobar(ctx context.Context, pool *pgxpool.Pool, procesoID, versionID, resolucion string, e auditoria.Entrada) (*Version, error) {
	resolucion = strings.TrimSpace(resolucion)
	if n := len([]rune(resolucion)); n < 3 || n > 80 {
		return nil, proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS",
			"El número de la resolución es obligatorio (de 3 a 80 caracteres)")
	}
	var v *Version
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		p, actual, err := decidible(ctx, tx, procesoID, versionID)
		if err != nil {
			return err
		}
		if actual.CreadoPor == e.Usuario {
			return proceso.NuevoRechazo(http.StatusForbidden, "AUTOR_NO_PUEDE_APROBAR",
				"Quien cargó la oferta no puede aprobarla")
		}
		if v, err = escanearVersion(tx.QueryRow(ctx, `UPDATE oferta_version SET estado = 'APROBADA', aprobado_por = $2,
			aprobado_en = now(), resolucion = $3 WHERE id = $1 RETURNING `+columnasVersion, versionID, e.Usuario, resolucion)); err != nil {
			return err
		}
		if v.CargaID != nil {
			if _, err := tx.Exec(ctx, `UPDATE carga SET estado = 'APROBADA' WHERE id = $1 AND estado = 'ACEPTADA'`, *v.CargaID); err != nil {
				return err
			}
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		e.Accion, e.Detalle = AccionAprobar, map[string]any{"proceso_id": procesoID, "numero": v.Numero, "resolucion": resolucion}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se arma dentro de la transacción: si algo falla, no queda nada aprobado.
		return conTotales(ctx, tx, []*Version{v})
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

// Devolver devuelve la oferta en borrador con observaciones (FR-015); se corrige con una carga nueva.
func Devolver(ctx context.Context, pool *pgxpool.Pool, procesoID, versionID, observaciones string, e auditoria.Entrada) (*Version, error) {
	observaciones = strings.TrimSpace(observaciones)
	if n := len([]rune(observaciones)); n < 5 || n > 4000 {
		return nil, proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS",
			"Las observaciones son obligatorias (de 5 a 4000 caracteres)")
	}
	var v *Version
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		p, _, err := decidible(ctx, tx, procesoID, versionID)
		if err != nil {
			return err
		}
		if v, err = escanearVersion(tx.QueryRow(ctx, `UPDATE oferta_version SET estado = 'DEVUELTA', observaciones = $2
			WHERE id = $1 RETURNING `+columnasVersion, versionID, observaciones)); err != nil {
			return err
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		e.Accion, e.Detalle = AccionDevolver, map[string]any{"proceso_id": procesoID, "numero": v.Numero}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		return conTotales(ctx, tx, []*Version{v})
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}
