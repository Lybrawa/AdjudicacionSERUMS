package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/padron"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// CanonicoVersion devuelve la forma canónica del padrón de una versión: los registros de su carga
// A, idénticos a los de la B (R-12, R-17).
func CanonicoVersion(ctx context.Context, q plataforma.Consultor, versionID string) (string, error) {
	var cargaA string
	if err := q.QueryRow(ctx, `SELECT carga_a_id FROM padron_version WHERE id = $1`, versionID).Scan(&cargaA); err != nil {
		return "", err
	}
	ps, err := postulantesDe(ctx, q, cargaA)
	if err != nil {
		return "", err
	}
	return proceso.CanonicoPadron(padron.Canonicos(ps))
}

func aprobadoVigente(ctx context.Context, q plataforma.Consultor, procesoID string) (string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id FROM padron_version WHERE proceso_id = $1 AND estado = 'APROBADO'
		ORDER BY numero DESC LIMIT 1`, procesoID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// incoherencias dice qué registros del padrón aprobado no cumplen la configuración vigente
// (profesiones admitidas y rango de notas, RN-016).
func incoherencias(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error) {
	version, err := aprobadoVigente(ctx, q, procesoID)
	if err != nil || version == "" {
		return nil, err
	}
	admitidas, err := procesopg.ProfesionesAdmitidas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	notaMin, notaMax, err := procesopg.RangoNotas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	var out []string
	filas, err := q.Query(ctx, `SELECT p.profesion_codigo, count(*)::int FROM postulante_habilitado p
		JOIN padron_version v ON v.carga_a_id = p.carga_id
		WHERE v.id = $1 AND NOT (p.profesion_codigo = ANY($2)) GROUP BY 1 ORDER BY 1`, version, admitidas)
	if err != nil {
		return nil, err
	}
	for filas.Next() {
		var prof string
		var n int
		if err := filas.Scan(&prof, &n); err != nil {
			filas.Close()
			return nil, err
		}
		out = append(out, fmt.Sprintf("El padrón aprobado tiene %d registros de %s, profesión que la configuración ya no admite", n, prof))
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return nil, err
	}
	if notaMin != "" && notaMax != "" {
		var n int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM postulante_habilitado p JOIN padron_version v ON v.carga_a_id = p.carga_id
			WHERE v.id = $1 AND (p.nota < $2::numeric OR p.nota > $3::numeric)`, version, notaMin, notaMax).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, fmt.Sprintf("El padrón aprobado tiene %d registros con la nota fuera del rango %s a %s de la configuración", n, notaMin, notaMax))
		}
	}
	return out, nil
}

func init() {
	procesopg.Fuentes[proceso.ElementoPadron] = procesopg.FuenteElemento{
		Vigente: aprobadoVigente, Canonico: CanonicoVersion, Incoherencias: incoherencias,
		CanonicoArchivo: canonicoArchivo, Restaurar: restaurar,
	}
}
