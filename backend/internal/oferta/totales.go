package oferta

import (
	"context"

	"serums/backend/internal/plataforma"
)

// Totales de una versión por profesión, modalidad e institución (FR-013).
type Totales struct {
	Total          int            `json:"total"`
	PorProfesion   map[string]int `json:"por_profesion"`
	PorModalidad   map[string]int `json:"por_modalidad"`
	PorInstitucion map[string]int `json:"por_institucion"`
}

func nuevosTotales() Totales {
	return Totales{PorProfesion: map[string]int{}, PorModalidad: map[string]int{}, PorInstitucion: map[string]int{}}
}

func (t *Totales) sumar(profesion, modalidad, institucion string, cantidad int) {
	t.Total += cantidad
	t.PorProfesion[profesion] += cantidad
	t.PorModalidad[modalidad] += cantidad
	t.PorInstitucion[institucion] += cantidad
}

// TotalesDePlazas calcula los totales de plazas ya validadas.
func TotalesDePlazas(plazas []Plaza) Totales {
	t := nuevosTotales()
	for _, p := range plazas {
		t.sumar(p.Profesion, p.Modalidad, p.InstitucionID, p.Cantidad)
	}
	return t
}

const sqlTotales = `SELECT oferta_version_id, profesion_codigo, modalidad, institucion_id, sum(cantidad)::int
	FROM plaza WHERE oferta_version_id = ANY($1)
	GROUP BY oferta_version_id, profesion_codigo, modalidad, institucion_id`

// TotalesDeVersiones calcula en la base los totales de cada versión.
func TotalesDeVersiones(ctx context.Context, q plataforma.Consultor, ids []string) (map[string]Totales, error) {
	out := make(map[string]Totales, len(ids))
	for _, id := range ids {
		out[id] = nuevosTotales()
	}
	filas, err := q.Query(ctx, sqlTotales, ids)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	for filas.Next() {
		var id, prof, mod, inst string
		var n int
		if err := filas.Scan(&id, &prof, &mod, &inst, &n); err != nil {
			return nil, err
		}
		t := out[id]
		t.sumar(prof, mod, inst, n)
		out[id] = t
	}
	return out, filas.Err()
}
