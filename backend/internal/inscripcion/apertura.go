// Package inscripcion reúne las reglas de negocio de los expedientes SERUMS.
package inscripcion

import (
	"time"

	"serums/backend/internal/proceso"
)

// Periodo representa un intervalo del cronograma. Incluye el inicio y excluye el fin.
type Periodo struct {
	Inicio time.Time `json:"inicio"`
	Fin    time.Time `json:"fin"`
}

// Incluye informa si el instante oficial cae dentro del periodo.
func (p Periodo) Incluye(instante time.Time) bool {
	return !instante.Before(p.Inicio) && instante.Before(p.Fin)
}

// Cronograma contiene los hitos que delimitan la inscripción y la revisión final.
type Cronograma struct {
	Inscripcion           Periodo
	Subsanacion           Periodo
	PublicacionDefinitiva time.Time
}

// ValidarApertura exige un cronograma utilizable y una apertura dentro del periodo oficial.
func (c Cronograma) ValidarApertura(ahora time.Time) error {
	if c.Inscripcion.Inicio.IsZero() || c.Subsanacion.Inicio.IsZero() ||
		!c.Inscripcion.Inicio.Before(c.Inscripcion.Fin) ||
		!c.Subsanacion.Inicio.Before(c.Subsanacion.Fin) ||
		c.Subsanacion.Inicio.Before(c.Inscripcion.Fin) ||
		!c.Subsanacion.Fin.Before(c.PublicacionDefinitiva) {
		return proceso.Conflicto("CRONOGRAMA_INSCRIPCION_INVALIDO", "El cronograma debe definir periodos de inscripción y subsanación sin solapamiento y reservar tiempo de revisión antes de la publicación definitiva")
	}
	if !c.Inscripcion.Incluye(ahora) {
		return proceso.Conflicto("FUERA_DEL_PERIODO_INSCRIPCION", "La apertura debe registrarse dentro del periodo oficial de inscripción")
	}
	return nil
}
