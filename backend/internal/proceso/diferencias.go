package proceso

import (
	"sort"
	"strings"
)

// Acciones de un cambio sobre un registro (RN-036).
const (
	AccionAgregar   = "AGREGAR"
	AccionModificar = "MODIFICAR"
	AccionRetirar   = "RETIRAR"
)

// Cambio es un registro que difiere entre dos versiones de un elemento (esquema CambioAlcance).
type Cambio struct {
	Elemento Elemento `json:"elemento"`
	Clave    string   `json:"clave"`
	Accion   string   `json:"accion"`
}

// CamposCanonicos separa una línea de la forma canónica en sus campos y deshace los escapes.
func CamposCanonicos(linea string) []string {
	linea = strings.TrimSuffix(linea, "\n")
	var campos []string
	var b strings.Builder
	escape := false
	for _, r := range linea {
		switch {
		case escape:
			switch r {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			default:
				b.WriteRune(r)
			}
			escape = false
		case r == '\\':
			escape = true
		case r == '|':
			campos = append(campos, b.String())
			b.Reset()
		default:
			b.WriteRune(r)
		}
	}
	return append(campos, b.String())
}

// LineasCanonicas separa una forma canónica en líneas (sin la línea vacía final).
func LineasCanonicas(texto string) []string {
	texto = strings.TrimSuffix(texto, "\n")
	if texto == "" {
		return nil
	}
	return strings.Split(texto, "\n")
}

// esHito distingue las líneas de hitos (códigos en mayúsculas) de las de reglas (claves en
// minúsculas) en la forma canónica de la configuración.
func esHito(campo string) bool { return campo != "" && campo == strings.ToUpper(campo) }

// ClaveCanonica devuelve la clave de alcance de una línea canónica (data-model.md, "Corrección").
func ClaveCanonica(e Elemento, campos []string) string {
	switch e {
	case ElementoConfiguracion:
		if esHito(campos[0]) {
			return "hito:" + campos[0]
		}
		return "regla:" + campos[0]
	case ElementoOferta:
		return campos[1] + "|" + campos[3] + "|" + campos[4]
	case ElementoPadron:
		return campos[1] + "|" + campos[5]
	}
	return ""
}

// DiferenciasCanonicas compara dos formas canónicas del mismo elemento y devuelve los registros
// agregados, modificados y retirados, ordenados por clave (RN-037; informe de impacto, RN-047).
func DiferenciasCanonicas(e Elemento, antes, despues string) []Cambio {
	indexar := func(texto string) map[string]string {
		m := map[string]string{}
		for _, l := range LineasCanonicas(texto) {
			m[ClaveCanonica(e, CamposCanonicos(l))] = l
		}
		return m
	}
	a, d := indexar(antes), indexar(despues)
	var cambios []Cambio
	for k, l := range a {
		switch otra, ok := d[k]; {
		case !ok:
			cambios = append(cambios, Cambio{Elemento: e, Clave: k, Accion: AccionRetirar})
		case otra != l:
			cambios = append(cambios, Cambio{Elemento: e, Clave: k, Accion: AccionModificar})
		}
	}
	for k := range d {
		if _, ok := a[k]; !ok {
			cambios = append(cambios, Cambio{Elemento: e, Clave: k, Accion: AccionAgregar})
		}
	}
	sort.Slice(cambios, func(i, j int) bool { return cambios[i].Clave < cambios[j].Clave })
	return cambios
}
