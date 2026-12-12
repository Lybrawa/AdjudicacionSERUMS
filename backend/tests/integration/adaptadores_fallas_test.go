package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	ofertapg "serums/backend/internal/oferta/postgres"
	padronpg "serums/backend/internal/padron/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

// Los adaptadores PostgreSQL de la oferta y del padrón propagan como error cada consulta que falla,
// también en las fuentes de integridad y en la restauración (ADR 0001, R-03).
func TestAdaptadoresOfertaPadronPropaganFallas(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	pool, f := b.PoolConFallas(t)
	id := testutil.ProcesoCompleto(t, pool)
	p, err := procesopg.Obtener(ctx, pool, id)
	if err != nil {
		t.Fatal(err)
	}
	cif := testutil.Cifrador(t)
	padron := padronpg.NuevoServicio(pool, cif, nil)
	oferta := ofertapg.NuevoServicio(pool, cif, nil)

	for _, e := range []proceso.Elemento{proceso.ElementoOferta, proceso.ElementoPadron} {
		fuente := procesopg.Fuentes[e]
		version, err := fuente.Vigente(ctx, pool, id)
		if err != nil || version == "" {
			t.Fatalf("%s vigente: %q %v", e, version, err)
		}
		canonico, err := fuente.Canonico(ctx, pool, version)
		if err != nil {
			t.Fatal(err)
		}
		ops := map[string]func() error{
			"incoherencias": func() error { _, err := fuente.Incoherencias(ctx, pool, id); return err },
			"archivo":       func() error { _, err := fuente.CanonicoArchivo(ctx, pool, cif, version); return err },
			"restaurar": func() error {
				return plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
					_, err := fuente.Restaurar(ctx, tx, procesopg.Restauracion{Proceso: p, VersionCongelada: version,
						Canonico: canonico, OrdenadaPor: "aprobador1", Cifrador: cif})
					return err
				})
			},
		}
		for nombre, op := range ops {
			t.Run(string(e)+"/"+nombre, func(t *testing.T) { testutil.RecorrerFallas(t, f, op, nil) })
		}

		// Una forma canónica mal formada no se restaura.
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fuente.Restaurar(ctx, tx, procesopg.Restauracion{Proceso: p, VersionCongelada: version,
			Canonico: "linea|incompleta\n", Cifrador: cif}); err == nil {
			t.Errorf("%s: se restauró una forma canónica mal formada", e)
		}
		_ = tx.Rollback(ctx)

		// Sin archivo original, o con uno que ya no valida, la versión no sirve como fuente.
		if _, err := fuente.CanonicoArchivo(ctx, pool, cif, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, proceso.ErrFuenteNoValida) {
			t.Errorf("%s sin archivo: %v", e, err)
		}
	}

	// Un archivo original que no se puede descifrar, o que ya no se lee, no sirve como fuente.
	for _, e := range []proceso.Elemento{proceso.ElementoOferta, proceso.ElementoPadron} {
		version, _ := procesopg.Fuentes[e].Vigente(ctx, pool, id)
		columna := map[proceso.Elemento]string{proceso.ElementoOferta: "(SELECT carga_id FROM oferta_version WHERE id = $1)",
			proceso.ElementoPadron: "(SELECT carga_a_id FROM padron_version WHERE id = $1)"}[e]
		basura := cif.Cifrar([]byte("no,es,el,archivo\n"))
		for _, contenido := range [][]byte{[]byte("sin cifrar"), basura} {
			// Simula una alteración directa: el trigger de transiciones no deja tocar una carga aprobada.
			b.EjecutarSQL(t, `ALTER TABLE carga DISABLE TRIGGER USER`)
			_, err := b.Duenio.Exec(ctx, `UPDATE carga SET contenido = $2 WHERE id = `+columna, version, contenido)
			b.EjecutarSQL(t, `ALTER TABLE carga ENABLE TRIGGER USER`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := procesopg.Fuentes[e].CanonicoArchivo(ctx, pool, cif, version); !errors.Is(err, proceso.ErrFuenteNoValida) {
				t.Errorf("%s con archivo %q: %v", e, contenido[:5], err)
			}
		}
	}

	// Consultas de los casos de uso sobre el adaptador.
	quien := carga.Quien{Usuario: "auditor1", Roles: []string{"auditor"}}
	consultas := map[string]func() error{
		"padron/versiones": func() error { _, err := padron.Versiones(ctx, id, quien); return err },
		"padron/vigente":   func() error { _, err := padron.Vigente(ctx, id, quien); return err },
		"oferta/avance":    func() error { _, err := oferta.Avance(ctx, id); return err },
		"oferta/catalogo":  func() error { _, err := ofertapg.CargarCatalogo(ctx, pool, id); return err },
		"oferta/versiones": func() error { _, err := oferta.Versiones(ctx, id, "NACIONAL"); return err },
	}
	for nombre, op := range consultas {
		t.Run(nombre, func(t *testing.T) { testutil.RecorrerFallas(t, f, op, nil) })
	}
}
