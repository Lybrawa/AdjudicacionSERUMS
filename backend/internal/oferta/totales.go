package oferta

// Totales de una versión por profesión, modalidad e institución (FR-013).
type Totales struct {
	Total          int            `json:"total"`
	PorProfesion   map[string]int `json:"por_profesion"`
	PorModalidad   map[string]int `json:"por_modalidad"`
	PorInstitucion map[string]int `json:"por_institucion"`
}

// NuevosTotales devuelve totales en cero.
func NuevosTotales() Totales {
	return Totales{PorProfesion: map[string]int{}, PorModalidad: map[string]int{}, PorInstitucion: map[string]int{}}
}

// Sumar añade una cantidad de plazas a los totales.
func (t *Totales) Sumar(profesion, modalidad, institucion string, cantidad int) {
	t.Total += cantidad
	t.PorProfesion[profesion] += cantidad
	t.PorModalidad[modalidad] += cantidad
	t.PorInstitucion[institucion] += cantidad
}

// TotalesDePlazas calcula los totales de plazas ya validadas.
func TotalesDePlazas(plazas []Plaza) Totales {
	t := NuevosTotales()
	for _, p := range plazas {
		t.Sumar(p.Profesion, p.Modalidad, p.InstitucionID, p.Cantidad)
	}
	return t
}
