package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/plataforma"
)

// ReanalizarDocumentos vuelve a analizar hasta lote documentos de resolución pendientes (T183).
func ReanalizarDocumentos(ctx context.Context, pool *pgxpool.Pool, cif *plataforma.Cifrador, esc antivirus.Escaner, lote int) (int, error) {
	if esc == nil {
		return 0, nil
	}
	filas, err := pool.Query(ctx, `SELECT id, documento FROM resolucion WHERE documento_analisis = 'PENDIENTE'
		ORDER BY registrada_en LIMIT $1`, lote)
	if err != nil {
		return 0, err
	}
	type pendiente struct {
		id      string
		cifrado []byte
	}
	ps, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (pendiente, error) {
		var p pendiente
		return p, f.Scan(&p.id, &p.cifrado)
	})
	if err != nil {
		return 0, err
	}
	resueltos := 0
	for _, p := range ps {
		claro, err := cif.Descifrar(p.cifrado)
		if err != nil {
			return resueltos, err
		}
		r, err := esc.Analizar(ctx, claro)
		if errors.Is(err, antivirus.ErrNoDisponible) {
			return resueltos, nil
		}
		if err != nil {
			return resueltos, err
		}
		estado := antivirus.Limpio
		if r.Infectado {
			estado = antivirus.Infectado
		}
		if _, err := pool.Exec(ctx, `UPDATE resolucion SET documento_analisis = $2 WHERE id = $1 AND documento_analisis = 'PENDIENTE'`,
			p.id, estado); err != nil {
			return resueltos, err
		}
		resueltos++
	}
	return resueltos, nil
}
