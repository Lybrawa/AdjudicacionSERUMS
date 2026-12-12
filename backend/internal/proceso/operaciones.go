package proceso

import (
	"fmt"
)

// ExigirVersionVista compara la versión del proceso que vio el usuario con la actual (R-09).
func ExigirVersionVista(vista, actual int) error {
	if vista != actual {
		return Conflicto("VERSION_DESACTUALIZADA", fmt.Sprintf("El proceso cambió (versión %d); vuelva a cargar los datos", actual))
	}
	return nil
}

// OrigenDe es el origen de una versión nueva: CORRECCION si el proceso está en corrección y
// NORMAL en otro caso.
func OrigenDe(estado string) string {
	if estado == EnCorreccion {
		return "CORRECCION"
	}
	return "NORMAL"
}
