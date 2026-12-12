package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// CanonicoVersion devuelve la forma canónica de las plazas de una versión (R-12).
func CanonicoVersion(ctx context.Context, q plataforma.Consultor, versionID string) (string, error) {
	filas, err := q.Query(ctx, `SELECT institucion_id, codigo_renipress, ubigeo, profesion_codigo, modalidad,
		grado_dificultad, cantidad FROM plaza WHERE oferta_version_id = $1`, versionID)
	if err != nil {
		return "", err
	}
	plazas, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (proceso.PlazaCanon, error) {
		var p proceso.PlazaCanon
		err := f.Scan(&p.InstitucionID, &p.CodigoRenipress, &p.Ubigeo, &p.ProfesionCodigo, &p.Modalidad, &p.GradoDificultad, &p.Cantidad)
		return p, err
	})
	if err != nil {
		return "", err
	}
	return proceso.CanonicoOferta(plazas), nil
}

func aprobadaVigente(ctx context.Context, q plataforma.Consultor, procesoID string) (string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id FROM oferta_version WHERE proceso_id = $1 AND ambito = 'NACIONAL'
		AND estado = 'APROBADA'`, procesoID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// incoherencias dice qué plazas de la oferta aprobada no cumplen la configuración vigente
// (profesiones admitidas y fases, RN-016).
func incoherencias(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error) {
	version, err := aprobadaVigente(ctx, q, procesoID)
	if err != nil || version == "" {
		return nil, err
	}
	admitidas, err := procesopg.ProfesionesAdmitidas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	fases, err := procesopg.ListaRegla(ctx, q, procesoID, "fases")
	if err != nil {
		return nil, err
	}
	var out []string
	consultas := []struct {
		columna, texto string
		validos        []string
	}{
		{"profesion_codigo", "La oferta aprobada tiene %d plazas de %s, profesión que la configuración ya no admite", admitidas},
		{"modalidad", "La oferta aprobada tiene %d plazas de modalidad %s, que no está en las fases de la configuración", fases},
	}
	for _, c := range consultas {
		filas, err := q.Query(ctx, `SELECT `+c.columna+`, sum(cantidad)::int FROM plaza
			WHERE oferta_version_id = $1 AND NOT (`+c.columna+` = ANY($2)) GROUP BY 1 ORDER BY 1`, version, c.validos)
		if err != nil {
			return nil, err
		}
		for filas.Next() {
			var valor string
			var n int
			if err := filas.Scan(&valor, &n); err != nil {
				filas.Close()
				return nil, err
			}
			out = append(out, fmt.Sprintf(c.texto, n, strings.TrimSpace(valor)))
		}
		filas.Close()
		if err := filas.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func init() {
	procesopg.Fuentes[proceso.ElementoOferta] = procesopg.FuenteElemento{
		Vigente: aprobadaVigente, Canonico: CanonicoVersion, Incoherencias: incoherencias,
		CanonicoArchivo: canonicoArchivo, Restaurar: restaurar,
	}
}
