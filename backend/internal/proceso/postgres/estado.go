package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/proceso"
)

const columnas = "id, anio, periodo, estado, estado_previo, version, creado_por, creado_en"

func escanear(f pgx.Row) (*proceso.Proceso, error) {
	var p proceso.Proceso
	err := f.Scan(&p.ID, &p.Anio, &p.Periodo, &p.Estado, &p.EstadoPrevio, &p.Version, &p.CreadoPor, &p.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, proceso.NoEncontrado("NO_ENCONTRADO", "El proceso no existe")
	}
	return &p, err
}

// BloquearProceso toma el proceso con SELECT … FOR UPDATE. Si versionEsperada > 0 y no coincide con
// la actual, devuelve VERSION_DESACTUALIZADA (R-09).
func BloquearProceso(ctx context.Context, tx pgx.Tx, id string, versionEsperada int) (*proceso.Proceso, error) {
	if !proceso.EsUUID(id) {
		return nil, proceso.NoEncontrado("NO_ENCONTRADO", "El proceso no existe")
	}
	p, err := escanear(tx.QueryRow(ctx, "SELECT "+columnas+" FROM proceso WHERE id = $1 FOR UPDATE", id))
	if err != nil {
		return nil, err
	}
	if versionEsperada > 0 && versionEsperada != p.Version {
		return nil, proceso.ExigirVersionVista(versionEsperada, p.Version)
	}
	return p, nil
}

// IncrementarVersion aumenta la versión del proceso tras un cambio.
func IncrementarVersion(ctx context.Context, tx pgx.Tx, p *proceso.Proceso) error {
	return tx.QueryRow(ctx, "UPDATE proceso SET version = version + 1 WHERE id = $1 RETURNING version", p.ID).Scan(&p.Version)
}

// PermisoCorreccion decide si un elemento puede cambiar durante una corrección. Lo provee el
// paquete de corrección (US7); mientras no exista, nada se desbloquea.
var PermisoCorreccion = func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, e proceso.Elemento) (bool, error) {
	return false, nil
}

// ExigirModificable comprueba que el elemento del proceso pueda cambiar. No audita: el manejador
// revierte la transacción y registra el rechazo en una propia.
func ExigirModificable(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, e proceso.Elemento) error {
	return proceso.ExigirModificableSegun(p, e, func() (bool, error) { return PermisoCorreccion(ctx, tx, p, e) })
}
