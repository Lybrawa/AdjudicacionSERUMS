package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
)

// RegistrarRechazo registra la entrada como RECHAZADO en su propia transacción y la confirma, para
// que el rechazo quede aunque la transacción de la operación se revierta (R-10, R-18).
func RegistrarRechazo(ctx context.Context, pool *pgxpool.Pool, e auditoria.Entrada) error {
	e.Resultado = auditoria.Rechazado
	return plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		return Registrar(ctx, tx, e)
	})
}

// Registrador adapta RegistrarRechazo a la interfaz que usan los middleware.
type Registrador struct{ pool *pgxpool.Pool }

// NuevoRegistrador crea un registrador de rechazos sobre el pool.
func NuevoRegistrador(pool *pgxpool.Pool) *Registrador { return &Registrador{pool: pool} }

// RegistrarRechazo registra la entrada como RECHAZADO.
func (r *Registrador) RegistrarRechazo(ctx context.Context, e auditoria.Entrada) error {
	return RegistrarRechazo(ctx, r.pool, e)
}
