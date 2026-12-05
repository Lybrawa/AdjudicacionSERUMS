package correccion

import (
	"net/http"
	"strings"

	"serums/backend/internal/proceso"
)

// columnas de cada línea canónica, en orden (data-model.md, "Forma canónica").
var (
	columnasRegla  = []string{"clave", "valor", "norma"}
	columnasHito   = []string{"hito", "inicio", "fin"}
	columnasOferta = []string{"institucion_id", "codigo_renipress", "ubigeo", "profesion_codigo", "modalidad", "grado_dificultad", "cantidad"}
	columnasPadron = []string{"tipo_documento", "numero_documento", "apellido_paterno", "apellido_materno", "nombres", "profesion_codigo", "nota", "nacio_en_extranjero"}
)

func columnasDe(e proceso.Elemento, campos []string) []string {
	switch e {
	case proceso.ElementoOferta:
		return columnasOferta
	case proceso.ElementoPadron:
		return columnasPadron
	}
	if len(campos) > 0 && campos[0] == strings.ToUpper(campos[0]) {
		return columnasHito
	}
	return columnasRegla
}

// CambioDetallado es un cambio con sus campos y valores (esquema de InformeCambios.cambios).
type CambioDetallado struct {
	proceso.Cambio
	Campos        []string          `json:"campos"`
	ValorAnterior map[string]string `json:"valor_anterior"`
	ValorNuevo    map[string]string `json:"valor_nuevo"`
	EnAlcance     bool              `json:"en_alcance"`
}

func registro(e proceso.Elemento, linea string) map[string]string {
	campos := proceso.CamposCanonicos(linea)
	cols := columnasDe(e, campos)
	m := make(map[string]string, len(cols))
	for i, c := range cols {
		if i < len(campos) {
			m[c] = campos[i]
		}
	}
	return m
}

// Detallar compara dos formas canónicas del mismo elemento y devuelve cada cambio con los campos
// que difieren y sus valores anterior y nuevo.
func Detallar(e proceso.Elemento, antes, despues string) []CambioDetallado {
	indexar := func(texto string) map[string]string {
		m := map[string]string{}
		for _, l := range proceso.LineasCanonicas(texto) {
			m[proceso.ClaveCanonica(e, proceso.CamposCanonicos(l))] = l
		}
		return m
	}
	a, d := indexar(antes), indexar(despues)
	var out []CambioDetallado
	for _, c := range proceso.DiferenciasCanonicas(e, antes, despues) {
		det := CambioDetallado{Cambio: c, Campos: []string{}}
		if l, ok := a[c.Clave]; ok {
			det.ValorAnterior = registro(e, l)
		}
		if l, ok := d[c.Clave]; ok {
			det.ValorNuevo = registro(e, l)
		}
		if det.ValorAnterior != nil && det.ValorNuevo != nil {
			for _, col := range columnasDe(e, proceso.CamposCanonicos(a[c.Clave])) {
				if det.ValorAnterior[col] != det.ValorNuevo[col] {
					det.Campos = append(det.Campos, col)
				}
			}
		}
		out = append(out, det)
	}
	return out
}

// Informe es el resultado de cotejar los cambios con el alcance (esquema InformeCambios).
type Informe struct {
	CoincideConAlcance bool              `json:"coincide_con_alcance"`
	Cambios            []CambioDetallado `json:"cambios"`
	Faltantes          []proceso.Cambio  `json:"faltantes"`
}

func claveCambio(c proceso.Cambio) string { return string(c.Elemento) + "|" + c.Clave + "|" + c.Accion }

// Cotejar marca qué cambios están en el alcance y cuáles del alcance faltan (RN-037).
func Cotejar(alcance []proceso.Cambio, cambios []CambioDetallado) *Informe {
	declarados := map[string]bool{}
	for _, c := range alcance {
		declarados[claveCambio(c)] = true
	}
	hechos := map[string]bool{}
	inf := &Informe{CoincideConAlcance: true, Cambios: []CambioDetallado{}, Faltantes: []proceso.Cambio{}}
	for _, c := range cambios {
		c.EnAlcance = declarados[claveCambio(c.Cambio)]
		hechos[claveCambio(c.Cambio)] = true
		inf.CoincideConAlcance = inf.CoincideConAlcance && c.EnAlcance
		inf.Cambios = append(inf.Cambios, c)
	}
	for _, c := range alcance {
		if !hechos[claveCambio(c)] {
			inf.Faltantes = append(inf.Faltantes, c)
			inf.CoincideConAlcance = false
		}
	}
	return inf
}

// Error devuelve el rechazo del cierre cuando los cambios no coinciden con el alcance, con el
// informe para mostrar qué sobra o qué falta (FR-061).
func (inf *Informe) Error() error {
	if inf.CoincideConAlcance {
		return nil
	}
	codigo, detalle := "CAMBIO_DECLARADO_FALTANTE", "Falta hacer un cambio que la resolución declara"
	for _, c := range inf.Cambios {
		if !c.EnAlcance {
			codigo, detalle = "CAMBIO_FUERA_DE_ALCANCE", "Hay un cambio que la resolución no autoriza"
			break
		}
	}
	r := proceso.NuevoRechazo(http.StatusUnprocessableEntity, codigo, detalle+"; revise el informe de cambios")
	r.Extra = map[string]any{"informe": inf}
	return r
}
