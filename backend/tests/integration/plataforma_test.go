package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/tests/testutil"
)

// El pool se abre contra PostgreSQL real y EnTransaccion revierte tanto ante un error como ante un
// pánico, sin dejar nada a medias.
func TestPlataformaPoolYTransacciones(t *testing.T) {
	ctx := context.Background()
	base := testutil.Postgres(t)
	pool, err := plataforma.NuevoPool(ctx, base.URLAPI)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	base.EjecutarSQL(t, "CREATE TABLE prueba_tx (n int UNIQUE)", "GRANT ALL ON prueba_tx TO PUBLIC")
	insertar := func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO prueba_tx VALUES (1)")
		return err
	}
	contar := func() int {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM prueba_tx").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	errPropio := errors.New("falla de la operación")
	if err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		_ = insertar(tx)
		return errPropio
	}); !errors.Is(err, errPropio) || contar() != 0 {
		t.Fatalf("error: %v, filas %d", err, contar())
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("el pánico debía propagarse")
			}
		}()
		_ = plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
			_ = insertar(tx)
			panic("fallo inesperado")
		})
	}()
	if contar() != 0 {
		t.Fatal("el pánico dejó la fila insertada")
	}

	if err := plataforma.EnTransaccion(ctx, pool, insertar); err != nil || contar() != 1 {
		t.Fatalf("confirmar: %v", err)
	}
	err = plataforma.EnTransaccion(ctx, pool, insertar)
	if !plataforma.EsViolacionUnica(err, "") || !plataforma.EsViolacionUnica(err, "prueba_tx_n_key") ||
		plataforma.EsViolacionUnica(err, "otra") || plataforma.EsViolacionUnica(errPropio, "") {
		t.Fatalf("violación única: %v", err)
	}
}
