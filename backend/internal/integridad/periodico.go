package integridad

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
)

// claveVerificador es la clave del bloqueo consultivo que elige a la única instancia que verifica.
const claveVerificador int64 = 0x5345_5255_4d53_0002

// VerificarTodos verifica cada proceso congelado si esta instancia obtiene el bloqueo consultivo
// (R-22): con varias instancias de la API solo una verifica. Devuelve cuántos procesos verificó y
// si tenía el bloqueo.
func (s *Servicio) VerificarTodos(ctx context.Context) (verificados int, obtenido bool, err error) {
	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return 0, false, err
	}
	defer conn.Release()
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, claveVerificador).Scan(&obtenido); err != nil {
		return 0, false, err
	}
	if !obtenido {
		return 0, false, nil
	}
	defer func() {
		sinCancelar := context.WithoutCancel(ctx)
		if _, errLiberar := conn.Exec(sinCancelar, `SELECT pg_advisory_unlock($1)`, claveVerificador); errLiberar != nil {
			// La conexión volvería al pool con el bloqueo tomado y nadie más verificaría: se cierra
			// para que PostgreSQL lo libere.
			_ = conn.Conn().Close(sinCancelar)
			err = errors.Join(err, fmt.Errorf("liberar el bloqueo del verificador: %w", errLiberar))
		}
	}()
	filas, err := conn.Query(ctx, `SELECT p.id FROM proceso p
		WHERE p.estado IN ('LISTO_PARA_CONVOCAR', 'EN_CORRECCION') AND EXISTS (SELECT 1 FROM huella h WHERE h.proceso_id = p.id)
		ORDER BY p.creado_en`)
	if err != nil {
		return 0, true, err
	}
	ids, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return 0, true, err
	}
	// Un proceso que no se pudo verificar no detiene a los demás, pero la pasada informa el error.
	var errs []error
	for _, id := range ids {
		if _, incidente, err := s.Verificar(ctx, id, OrigenPeriodica, auditoria.Entrada{Usuario: auditoria.UsuarioSistema}); err != nil {
			errs = append(errs, fmt.Errorf("proceso %s: %w", id, err))
		} else if incidente != nil {
			slog.Warn("la verificación periódica abrió un incidente de integridad", "proceso", id, "incidente", *incidente)
		}
	}
	return len(ids), true, errors.Join(errs...)
}

// TareaPeriodica es la función que el proceso en segundo plano ejecuta cada intervalo.
func (s *Servicio) TareaPeriodica(ctx context.Context) error {
	_, _, err := s.VerificarTodos(ctx)
	return err
}
