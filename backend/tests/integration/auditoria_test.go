package integration

import (
	"context"
	"testing"

	"serums/backend/internal/auditoria"
	auditoriacu "serums/backend/internal/auditoria/casosdeuso"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/tests/testutil"

	"github.com/jackc/pgx/v5"
)

func registrarVarias(t *testing.T, b *testutil.BaseDePrueba, n int) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		err := plataforma.EnTransaccion(ctx, b.API, func(tx pgx.Tx) error {
			return auditoriapg.Registrar(ctx, tx, auditoria.Entrada{
				Usuario: "admin1", Rol: "administrador_funcional", Accion: "PRUEBA",
				ElementoTipo: "proceso", ElementoID: "p", Resultado: auditoria.Permitido,
				Detalle: map[string]any{"i": i},
			})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// R-10, RNF-12: el usuario de la API no puede modificar ni borrar la auditoría.
func TestAuditoriaSoloInsercionParaLaAPI(t *testing.T) {
	b := testutil.Postgres(t)
	registrarVarias(t, b, 2)
	ctx := context.Background()

	if _, err := b.API.Exec(ctx, "UPDATE auditoria SET usuario = 'otro' WHERE id = 1"); err == nil {
		t.Fatal("UPDATE sobre auditoria debe fallar para el usuario de la API")
	}
	if _, err := b.API.Exec(ctx, "DELETE FROM auditoria WHERE id = 1"); err == nil {
		t.Fatal("DELETE sobre auditoria debe fallar para el usuario de la API")
	}
	// El disparador también lo impide al dueño del esquema.
	if _, err := b.Duenio.Exec(ctx, "DELETE FROM auditoria WHERE id = 1"); err == nil {
		t.Fatal("el disparador debe rechazar DELETE incluso al dueño")
	}
}

func TestCadenaRotaPorAlteracionDirecta(t *testing.T) {
	b := testutil.Postgres(t)
	registrarVarias(t, b, 4)
	ctx := context.Background()

	if pos, ok, err := (&auditoriacu.Servicio{Repo: auditoriapg.Repositorio{DB: b.API}}).VerificarCadena(ctx); err != nil || !ok {
		t.Fatalf("la cadena recién creada debe estar íntegra (pos=%d, err=%v)", pos, err)
	}

	// Un superusuario desactiva el disparador y altera la entrada 2.
	b.EjecutarSQL(t,
		"ALTER TABLE auditoria DISABLE TRIGGER auditoria_sin_cambios",
		"UPDATE auditoria SET usuario = 'intruso' WHERE id = 2",
		"ALTER TABLE auditoria ENABLE TRIGGER auditoria_sin_cambios",
	)
	pos, ok, err := (&auditoriacu.Servicio{Repo: auditoriapg.Repositorio{DB: b.API}}).VerificarCadena(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ok || pos != 2 {
		t.Fatalf("esperaba la cadena rota en la entrada 2, obtuve ok=%v pos=%d", ok, pos)
	}
}
