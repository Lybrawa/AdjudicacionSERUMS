package casosdeuso

import (
	"context"

	"serums/backend/internal/publicacion"
)

// Registro lee las filas guardadas con su estado de envío.
type Registro interface {
	Listar(ctx context.Context, procesoID string) ([]publicacion.Publicacion, error)
}

// Consultas son los casos de uso de lectura de la página pública.
type Consultas struct{ Registro Registro }

// Listar devuelve las filas del proceso, en orden, con su estado de envío; nunca nil.
func (c *Consultas) Listar(ctx context.Context, procesoID string) ([]publicacion.Publicacion, error) {
	ps, err := c.Registro.Listar(ctx, procesoID)
	if err == nil && ps == nil {
		ps = []publicacion.Publicacion{}
	}
	return ps, err
}
