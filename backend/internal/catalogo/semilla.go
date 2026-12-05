// Package catalogo carga y consulta los catálogos: instituciones, establecimientos, ubigeo,
// profesiones, grados de dificultad y claves de regla.
package catalogo

import (
	"context"
	"encoding/csv"
	"fmt"
	"io/fs"
	"path"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
)

func leerCSV(fsys fs.FS, nombre string) ([][]string, error) {
	f, err := fsys.Open(path.Join("seed", nombre))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", nombre, err)
	}
	if len(filas) < 2 {
		return nil, fmt.Errorf("%s está vacío", nombre)
	}
	return filas[1:], nil
}

// Sembrar carga los catálogos desde los CSV de db/seed; las filas existentes no se tocan. Las
// columnas normalizadas se calculan con carga.Normalizar (RN-020).
func Sembrar(ctx context.Context, tx pgx.Tx, fsys fs.FS) error {
	pasos := []struct {
		archivo string
		sql     string
		args    func(f []string) []any
	}{
		{"instituciones.csv", `INSERT INTO institucion (id, nombre, nombre_normalizado, tipo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			func(f []string) []any { return []any{f[0], f[1], carga.Normalizar(f[1]), f[2]} }},
		{"ubigeo.csv", `INSERT INTO ubigeo (codigo, departamento, provincia, distrito, departamento_normalizado,
			provincia_normalizada, distrito_normalizado) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`,
			func(f []string) []any {
				return []any{f[0], f[1], f[2], f[3], carga.Normalizar(f[1]), carga.Normalizar(f[2]), carga.Normalizar(f[3])}
			}},
		{"establecimientos.csv", `INSERT INTO establecimiento (codigo_renipress, nombre, ubigeo, institucion_id) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			func(f []string) []any { return []any{f[0], f[1], f[2], f[3]} }},
		{"profesiones.csv", `INSERT INTO profesion (codigo, nombre, nombre_normalizado) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			func(f []string) []any { return []any{f[0], f[1], carga.Normalizar(f[1])} }},
		{"grados.csv", `INSERT INTO grado_dificultad (codigo) VALUES ($1) ON CONFLICT DO NOTHING`,
			func(f []string) []any { return []any{f[0]} }},
		{"claves_regla.csv", `INSERT INTO clave_regla (clave, tipo_valor, obligatoria, descripcion) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			func(f []string) []any { return []any{f[0], f[1], f[2] == "true", f[3]} }},
		{"hitos_cronograma.csv", `INSERT INTO hito_catalogo (codigo, nombre, etapa, orden, obligatorio) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			func(f []string) []any { return []any{f[0], f[1], f[2], f[3], f[4] == "true"} }},
	}
	for _, p := range pasos {
		filas, err := leerCSV(fsys, p.archivo)
		if err != nil {
			return err
		}
		lote := &pgx.Batch{}
		for _, f := range filas {
			lote.Queue(p.sql, p.args(f)...)
		}
		if err := tx.SendBatch(ctx, lote).Close(); err != nil {
			return fmt.Errorf("%s: %w", p.archivo, err)
		}
	}
	return nil
}
