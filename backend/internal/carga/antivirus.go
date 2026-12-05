package carga

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/plataforma"
)

// AnalizarAntivirus analiza el archivo antes de procesarlo (FR-083, R-07). Devuelve el estado del
// análisis y, si está infectado, el error que rechaza el archivo completo. Si el antivirus no
// responde, el archivo sigue su curso y queda PENDIENTE: el antivirus no entra en la ruta crítica.
func AnalizarAntivirus(ctx context.Context, esc antivirus.Escaner, contenido []byte) (string, *ErrorArchivo) {
	if esc == nil {
		return antivirus.Pendiente, nil
	}
	r, err := esc.Analizar(ctx, contenido)
	if err != nil {
		slog.Warn("el antivirus no respondió; el archivo queda pendiente de análisis", "error", err)
		return antivirus.Pendiente, nil
	}
	if r.Infectado {
		return antivirus.Infectado, errArchivo("ARCHIVO_INFECTADO",
			"El archivo contiene software malicioso ("+r.Firma+") y no se procesa")
	}
	return antivirus.Limpio, nil
}

// Reanalizar vuelve a analizar hasta lote cargas pendientes (T181). Se detiene en cuanto el
// antivirus no responde. Devuelve cuántas resolvió.
func Reanalizar(ctx context.Context, pool *pgxpool.Pool, cif *plataforma.Cifrador, esc antivirus.Escaner, lote int) (int, error) {
	if esc == nil {
		return 0, nil
	}
	filas, err := pool.Query(ctx, `SELECT id, contenido FROM carga WHERE analisis_antivirus = 'PENDIENTE'
		AND contenido IS NOT NULL ORDER BY subido_en LIMIT $1`, lote)
	if err != nil {
		return 0, err
	}
	type pendiente struct {
		id      string
		cifrado []byte
	}
	ps, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (pendiente, error) {
		var p pendiente
		err := f.Scan(&p.id, &p.cifrado)
		return p, err
	})
	if err != nil {
		return 0, err
	}
	resueltas := 0
	for _, p := range ps {
		claro, err := Descifrar(cif, p.cifrado)
		if err != nil {
			return resueltas, err
		}
		r, err := esc.Analizar(ctx, claro)
		if errors.Is(err, antivirus.ErrNoDisponible) {
			return resueltas, nil
		}
		if err != nil {
			return resueltas, err
		}
		estado := antivirus.Limpio
		if r.Infectado {
			estado = antivirus.Infectado
			slog.Warn("un archivo ya cargado resultó infectado; no se podrá descargar", "carga", p.id, "firma", r.Firma)
		}
		if _, err := pool.Exec(ctx, `UPDATE carga SET analisis_antivirus = $2 WHERE id = $1 AND analisis_antivirus = 'PENDIENTE'`,
			p.id, estado); err != nil {
			return resueltas, err
		}
		resueltas++
	}
	return resueltas, nil
}
