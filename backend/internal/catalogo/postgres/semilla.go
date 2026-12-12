// Package postgres guarda los catálogos en PostgreSQL (adaptador, ADR 0001).
package postgres

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/catalogo"
	"serums/backend/internal/catalogo/casosdeuso"
)

var sentencias = map[string]string{
	catalogo.Instituciones: `INSERT INTO institucion (id, nombre, nombre_normalizado, tipo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
	catalogo.Ubigeo: `INSERT INTO ubigeo (codigo, departamento, provincia, distrito, departamento_normalizado,
		provincia_normalizada, distrito_normalizado) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`,
	catalogo.Establecimientos: `INSERT INTO establecimiento (codigo_renipress, nombre, ubigeo, institucion_id) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
	catalogo.Profesiones:      `INSERT INTO profesion (codigo, nombre, nombre_normalizado) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
	catalogo.Grados:           `INSERT INTO grado_dificultad (codigo) VALUES ($1) ON CONFLICT DO NOTHING`,
	catalogo.ClavesRegla:      `INSERT INTO clave_regla (clave, tipo_valor, obligatoria, descripcion) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
	catalogo.Hitos:            `INSERT INTO hito_catalogo (codigo, nombre, etapa, orden, obligatorio) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
}

// Destino implementa casosdeuso.Destino con lotes de pgx en la transacción dada.
type Destino struct{ Tx pgx.Tx }

// Insertar guarda las filas del archivo en un solo lote.
func (d Destino) Insertar(ctx context.Context, archivo string, filas [][]any) error {
	sql, ok := sentencias[archivo]
	if !ok {
		return fmt.Errorf("archivo de semilla desconocido: %s", archivo)
	}
	lote := &pgx.Batch{}
	for _, f := range filas {
		lote.Queue(sql, f...)
	}
	return d.Tx.SendBatch(ctx, lote).Close()
}

// Sembrar carga los catálogos desde los CSV de db/seed en la transacción dada.
func Sembrar(ctx context.Context, tx pgx.Tx, fsys fs.FS) error {
	return casosdeuso.Sembrar(ctx, Destino{Tx: tx}, fsys)
}
