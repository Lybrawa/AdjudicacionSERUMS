// Package padron maneja el padrón de postulantes habilitados: doble carga, comparación, aprobación
// y rechazo (historia 3).
package padron

// Columnas son los encabezados de contracts/plantilla-padron.md, en orden.
var Columnas = []string{"proceso", "tipo_documento", "numero_documento", "apellido_paterno",
	"apellido_materno", "nombres", "profesion", "nota", "nacio_en_extranjero"}
