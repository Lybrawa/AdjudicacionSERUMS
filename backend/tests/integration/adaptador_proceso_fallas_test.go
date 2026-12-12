package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

// El adaptador PostgreSQL del proceso propaga como error cada consulta que falla, en sus casos de
// uso, en la fuente de la configuración y en la verificación de huellas (ADR 0001, R-03).
func TestAdaptadorProcesoPropagaFallas(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	pool, f := b.PoolConFallas(t)
	cif := testutil.Cifrador(t)
	id := testutil.ProcesoCompleto(t, pool)
	s := procesopg.NuevoServicio(pool, cif)
	e := auditoria.Entrada{Usuario: "admin1", Rol: "ADMINISTRADOR_FUNCIONAL"}
	fuente := procesopg.Fuentes[proceso.ElementoConfiguracion]

	enTx := func(fn func(tx pgx.Tx) error) func() error {
		return func() error { return plataforma.EnTransaccion(ctx, pool, fn) }
	}
	ops := map[string]func() error{
		"configuracion": func() error { _, err := s.Configuracion(ctx, id); return err },
		"versiones":     func() error { _, err := s.Versiones(ctx, id); return err },
		"preparacion":   func() error { _, err := s.Preparacion(ctx, id); return err },
		"listar":        func() error { _, err := procesopg.Listar(ctx, pool); return err },
		"reapertura": enTx(func(tx pgx.Tx) error {
			_, err := procesopg.Procesos{Tx: tx}.ReaperturaActiva(ctx, id)
			return err
		}),
		"rango": enTx(func(tx pgx.Tx) error { _, _, err := procesopg.RangoNotas(ctx, tx, id); return err }),
	}
	for nombre, op := range ops {
		t.Run(nombre, func(t *testing.T) { testutil.RecorrerFallas(t, f, op, nil) })
	}

	// La restauración de la configuración desde su forma canónica.
	p, err := procesopg.Obtener(ctx, pool, id)
	if err != nil {
		t.Fatal(err)
	}
	version, err := fuente.Vigente(ctx, pool, id)
	if err != nil {
		t.Fatal(err)
	}
	canonico, err := fuente.Canonico(ctx, pool, version)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("restaurar", func(t *testing.T) {
		testutil.RecorrerFallas(t, f, enTx(func(tx pgx.Tx) error {
			_, err := fuente.Restaurar(ctx, tx, procesopg.Restauracion{Proceso: p, VersionCongelada: version, Canonico: canonico})
			return err
		}), nil)
	})
	malos := []string{"x|y\n", "HITO|no-es-fecha|2026-01-01T00:00:00Z\n", "HITO|2026-01-01T00:00:00Z|no-es-fecha\n"}
	for _, malo := range malos {
		err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
			_, err := fuente.Restaurar(ctx, tx, procesopg.Restauracion{Proceso: p, Canonico: malo})
			return err
		})
		if err == nil {
			t.Errorf("forma canónica %q aceptada", malo)
		}
	}
	if _, err := fuente.Canonico(ctx, pool, "00000000-0000-0000-0000-000000000000"); err == nil {
		t.Error("versión inexistente aceptada")
	}

	// Sin el paquete de corrección no se cierra una corrección.
	original := procesopg.AntesDeRecerrar
	procesopg.AntesDeRecerrar = nil
	if _, _, err := (procesopg.Cierre{}).Recerrar(ctx, p); err == nil {
		t.Error("recierre sin corrección aceptado")
	}
	procesopg.AntesDeRecerrar = original

	// Un id que no es UUID no existe; un snapshot que no se descifra es un error.
	if _, err := procesopg.Obtener(ctx, pool, "no-uuid"); err == nil {
		t.Error("id inválido aceptado")
	}
	if err := enTx(func(tx pgx.Tx) error { _, err := procesopg.BloquearProceso(ctx, tx, "no-uuid", 0); return err })(); err == nil {
		t.Error("bloqueo de id inválido aceptado")
	}
	if _, err := procesopg.LeerSnapshot(cif, []byte("basura")); err == nil {
		t.Error("snapshot inválido aceptado")
	}
	if _, err := procesopg.LeerSnapshot(cif, cif.Cifrar([]byte("sin gzip"))); err == nil {
		t.Error("snapshot sin gzip aceptado")
	}

	// El cierre y la verificación de huellas.
	t.Run("marcar listo", func(t *testing.T) {
		testutil.RecorrerFallas(t, f, func() error {
			_, _, err := s.MarcarListo(ctx, id, p.Version, e)
			return err
		}, nil)
	})
	t.Run("recalcular", func(t *testing.T) {
		testutil.RecorrerFallas(t, f, func() error { _, err := procesopg.Recalcular(ctx, pool, id); return err }, nil)
	})
}
