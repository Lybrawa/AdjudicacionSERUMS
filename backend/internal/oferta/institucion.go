package oferta

import (
	"context"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
)

// Historia 6: cada institución ofertante carga solo sus plazas. Su carga parcial es una versión con
// ámbito = su institución; el Administrador funcional las consolida en la oferta NACIONAL.

// ValidarInstitucion marca con INSTITUCION_AJENA cada fila cuya institución es otra que la de quien
// carga (RN-008). Las filas con una institución desconocida o vacía ya las marca Validar.
func ValidarInstitucion(cat *Catalogo, filas []carga.Fila, institucion string) []carga.ErrorFila {
	var errs []carga.ErrorFila
	for _, f := range filas {
		valor := strings.TrimSpace(f.Valores[cInstitucion])
		id, ok := cat.instituciones[carga.Normalizar(valor)]
		if !ok || id == institucion {
			continue
		}
		fila := f.Numero
		errs = append(errs, carga.ErrorFila{Fila: &fila, Columna: Columnas[cInstitucion], Valor: f.Valores[cInstitucion],
			Codigo: "INSTITUCION_AJENA", Motivo: "La fila es de la institución " + id + "; solo puede cargar plazas de " + institucion})
	}
	return errs
}

// unirErrores junta dos listas de errores ordenadas por fila, conservando el orden de cada fila.
func unirErrores(a, b []carga.ErrorFila) []carga.ErrorFila {
	if len(b) == 0 {
		return a
	}
	todos := append(append([]carga.ErrorFila{}, a...), b...)
	fila := func(e carga.ErrorFila) int {
		if e.Fila == nil {
			return 0
		}
		return *e.Fila
	}
	sort.SliceStable(todos, func(i, j int) bool { return fila(todos[i]) < fila(todos[j]) })
	return todos
}

// AvanceInstitucion es una fila del avance de carga por institución.
type AvanceInstitucion struct {
	InstitucionID string  `json:"institucion_id"`
	Nombre        string  `json:"nombre"`
	Cargo         bool    `json:"cargo"`
	VersionID     *string `json:"version_id"`
	TotalPlazas   int     `json:"total_plazas"`
}

// Avance devuelve, por cada institución del catálogo, si tiene una carga parcial vigente y cuántas
// plazas suma.
func Avance(ctx context.Context, q plataforma.Consultor, procesoID string) ([]AvanceInstitucion, error) {
	filas, err := q.Query(ctx, `SELECT i.id, i.nombre, v.id, coalesce(sum(p.cantidad), 0)::int
		FROM institucion i
		LEFT JOIN oferta_version v ON v.proceso_id = $1 AND v.ambito = i.id AND v.estado <> 'REEMPLAZADA'
		LEFT JOIN plaza p ON p.oferta_version_id = v.id
		GROUP BY i.id, i.nombre, v.id ORDER BY i.nombre`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (AvanceInstitucion, error) {
		var x AvanceInstitucion
		err := f.Scan(&x.InstitucionID, &x.Nombre, &x.VersionID, &x.TotalPlazas)
		x.Cargo = x.VersionID != nil
		return x, err
	})
}
