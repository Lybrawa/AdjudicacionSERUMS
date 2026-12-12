package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/proceso"
)

// Operaciones son las operaciones sobre el proceso que usan los casos de uso de un elemento (oferta,
// padrón) dentro de su transacción. Implementa sus puertos Procesos.
type Operaciones struct {
	Tx       pgx.Tx
	Elemento proceso.Elemento
}

// Bloquear bloquea el proceso hasta el fin de la transacción.
func (o Operaciones) Bloquear(ctx context.Context, id string) (*proceso.Proceso, error) {
	return BloquearProceso(ctx, o.Tx, id, 0)
}

// ExigirModificable rechaza si el elemento no puede cambiar en el estado del proceso.
func (o Operaciones) ExigirModificable(ctx context.Context, p *proceso.Proceso) error {
	return ExigirModificable(ctx, o.Tx, p, o.Elemento)
}

// ReaperturaActiva devuelve la reapertura aprobada en curso, si la hay.
func (o Operaciones) ReaperturaActiva(ctx context.Context, id string) (*string, error) {
	return ReaperturaActiva(ctx, o.Tx, id)
}

// IncrementarVersion sube la versión del proceso (R-09).
func (o Operaciones) IncrementarVersion(ctx context.Context, p *proceso.Proceso) error {
	return IncrementarVersion(ctx, o.Tx, p)
}

// ProfesionesAdmitidas devuelve las profesiones de la configuración vigente.
func (o Operaciones) ProfesionesAdmitidas(ctx context.Context, id string) ([]string, error) {
	return ProfesionesAdmitidas(ctx, o.Tx, id)
}

// RangoNotas devuelve el rango de notas de la configuración vigente.
func (o Operaciones) RangoNotas(ctx context.Context, id string) (string, string, error) {
	return RangoNotas(ctx, o.Tx, id)
}
