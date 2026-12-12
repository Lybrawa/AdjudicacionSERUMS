package oferta

import (
	"sort"
	"strings"

	"serums/backend/internal/carga"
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

// UnirErrores junta dos listas de errores ordenadas por fila, conservando el orden de cada fila.
func UnirErrores(a, b []carga.ErrorFila) []carga.ErrorFila {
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
