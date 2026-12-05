// Package correccion maneja la corrección de un proceso congelado mediante una resolución de la
// DIGEP: resoluciones con su alcance, reaperturas, desbloqueo, comparación al cerrar y
// cancelación (historia 7, R-19).
package correccion

import (
	"fmt"
	"regexp"
	"strings"

	"serums/backend/internal/proceso"
)

var (
	reRegla    = regexp.MustCompile(`^regla:[a-z][a-z0-9_]*$`)
	reHito     = regexp.MustCompile(`^hito:[A-Z][A-Z0-9_]*$`)
	rePlaza    = regexp.MustCompile(`^[0-9]{8}\|[A-Z][A-Z0-9_]*\|(REMUNERADA|EQUIVALENTE)$`)
	rePostulan = regexp.MustCompile(`^[A-Za-z0-9]{8,12}\|[A-Z][A-Z0-9_]*$`)
	acciones   = map[string]bool{proceso.AccionAgregar: true, proceso.AccionModificar: true, proceso.AccionRetirar: true}
)

// ValidarAlcance comprueba cada cambio del alcance de una resolución (RN-036): elemento y acción
// válidos, clave con el formato de su elemento (data-model.md) y sin repetir (elemento, clave).
// Devuelve un mensaje por cambio inválido.
func ValidarAlcance(alcance []proceso.Cambio) []string {
	if len(alcance) == 0 {
		return []string{"El alcance debe tener al menos un cambio"}
	}
	var errs []string
	vistos := map[string]bool{}
	for i, c := range alcance {
		donde := fmt.Sprintf("cambio %d (%s %s)", i+1, c.Elemento, c.Clave)
		var valida bool
		switch c.Elemento {
		case proceso.ElementoConfiguracion:
			valida = reRegla.MatchString(c.Clave) || reHito.MatchString(c.Clave)
		case proceso.ElementoOferta:
			valida = rePlaza.MatchString(c.Clave)
		case proceso.ElementoPadron:
			valida = rePostulan.MatchString(c.Clave)
		default:
			errs = append(errs, donde+": el elemento debe ser CONFIGURACION, OFERTA o PADRON")
			continue
		}
		switch {
		case !valida:
			errs = append(errs, donde+": la clave no tiene el formato del elemento")
		case !acciones[c.Accion]:
			errs = append(errs, donde+": la acción debe ser AGREGAR, MODIFICAR o RETIRAR")
		case vistos[string(c.Elemento)+"|"+c.Clave]:
			errs = append(errs, donde+": el registro está repetido en el alcance")
		}
		vistos[string(c.Elemento)+"|"+c.Clave] = true
	}
	return errs
}

// ElementosDesbloqueados son los elementos con al menos un cambio en el alcance (RN-032).
func ElementosDesbloqueados(alcance []proceso.Cambio) []proceso.Elemento {
	var out []proceso.Elemento
	for _, e := range proceso.ElementosCierre {
		for _, c := range alcance {
			if c.Elemento == e {
				out = append(out, e)
				break
			}
		}
	}
	return out
}

// normalizarAlcance limpia espacios de las claves.
func normalizarAlcance(alcance []proceso.Cambio) []proceso.Cambio {
	out := make([]proceso.Cambio, len(alcance))
	for i, c := range alcance {
		out[i] = proceso.Cambio{Elemento: proceso.Elemento(strings.TrimSpace(string(c.Elemento))),
			Clave: strings.TrimSpace(c.Clave), Accion: strings.TrimSpace(c.Accion)}
	}
	return out
}
