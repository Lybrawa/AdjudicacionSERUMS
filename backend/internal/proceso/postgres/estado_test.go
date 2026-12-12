package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

func crearProceso(t *testing.T, b *testutil.BaseDePrueba, estado string) string {
	t.Helper()
	var id string
	err := b.Duenio.QueryRow(context.Background(),
		`INSERT INTO proceso (anio, periodo, estado, creado_por) VALUES (2026, 'II', $1, 'admin1') RETURNING id`,
		estado).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// RN-017, R-09, R-18
func TestEstadoDelProceso(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()

	t.Run("en preparación se permite cambiar", func(t *testing.T) {
		id := crearProceso(t, b, "EN_PREPARACION")
		err := plataforma.EnTransaccion(ctx, b.API, func(tx pgx.Tx) error {
			p, err := procesopg.BloquearProceso(ctx, tx, id, 1)
			if err != nil {
				return err
			}
			return procesopg.ExigirModificable(ctx, tx, p, proceso.ElementoOferta)
		})
		if err != nil {
			t.Fatalf("en EN_PREPARACION debe permitirse: %v", err)
		}
		b.EjecutarSQL(t, "DELETE FROM proceso WHERE id = '"+id+"'")
	})

	t.Run("listo para convocar se rechaza con PROCESO_CONGELADO", func(t *testing.T) {
		id := crearProceso(t, b, "LISTO_PARA_CONVOCAR")
		err := plataforma.EnTransaccion(ctx, b.API, func(tx pgx.Tx) error {
			p, err := procesopg.BloquearProceso(ctx, tx, id, 0)
			if err != nil {
				return err
			}
			return procesopg.ExigirModificable(ctx, tx, p, proceso.ElementoConfiguracion)
		})
		var r *proceso.Rechazo
		if !errors.As(err, &r) || r.Codigo != "PROCESO_CONGELADO" || r.Tipo != proceso.TipoConflicto {
			t.Fatalf("esperaba Rechazo PROCESO_CONGELADO 409, obtuve %v", err)
		}

		// El manejador revierte y registra el rechazo en su propia transacción.
		if err := auditoriapg.RegistrarRechazo(ctx, b.API, auditoria.Entrada{
			Usuario: "admin1", Rol: "administrador_funcional", Accion: "CONFIGURACION_GUARDAR",
			ElementoTipo: "proceso", ElementoID: id, Detalle: map[string]any{"codigo": r.Codigo},
		}); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := b.API.QueryRow(ctx,
			`SELECT count(*) FROM auditoria WHERE elemento_id = $1 AND resultado = 'RECHAZADO'
			   AND detalle->>'codigo' = 'PROCESO_CONGELADO'`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("el rechazo debe quedar auditado y confirmado, hay %d entradas", n)
		}
		b.EjecutarSQL(t, "DELETE FROM proceso WHERE id = '"+id+"'")
	})

	t.Run("versión distinta a la esperada da VERSION_DESACTUALIZADA", func(t *testing.T) {
		id := crearProceso(t, b, "EN_PREPARACION")
		err := plataforma.EnTransaccion(ctx, b.API, func(tx pgx.Tx) error {
			_, err := procesopg.BloquearProceso(ctx, tx, id, 7)
			return err
		})
		var r *proceso.Rechazo
		if !errors.As(err, &r) || r.Codigo != "VERSION_DESACTUALIZADA" || r.Tipo != proceso.TipoConflicto {
			t.Fatalf("esperaba Rechazo VERSION_DESACTUALIZADA 409, obtuve %v", err)
		}
	})

	t.Run("proceso inexistente da 404", func(t *testing.T) {
		err := plataforma.EnTransaccion(ctx, b.API, func(tx pgx.Tx) error {
			_, err := procesopg.BloquearProceso(ctx, tx, "00000000-0000-4000-8000-000000000000", 0)
			return err
		})
		var r *proceso.Rechazo
		if !errors.As(err, &r) || !r.EsNoEncontrado() {
			t.Fatalf("esperaba 404, obtuve %v", err)
		}
	})
}
