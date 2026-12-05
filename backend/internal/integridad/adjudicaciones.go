// Package integridad verifica las huellas contra lo guardado y lo publicado, abre incidentes,
// restaura y registra su resolución (R-22).
package integridad

import (
	"context"

	"serums/backend/internal/proceso"
)

// Adjudicaciones informa si el proceso ya tiene adjudicaciones y cuáles dependen de los registros
// alterados (RN-047). La implementa la funcionalidad 005; la 001 usa SinAdjudicaciones.
type Adjudicaciones interface {
	HayAdjudicaciones(ctx context.Context, procesoID string) (bool, error)
	DependientesDe(ctx context.Context, procesoID string, registros []proceso.Cambio) ([]string, error)
}

// SinAdjudicaciones responde siempre que no hay adjudicaciones.
type SinAdjudicaciones struct{}

// HayAdjudicaciones devuelve false.
func (SinAdjudicaciones) HayAdjudicaciones(context.Context, string) (bool, error) { return false, nil }

// DependientesDe devuelve una lista vacía.
func (SinAdjudicaciones) DependientesDe(context.Context, string, []proceso.Cambio) ([]string, error) {
	return nil, nil
}
