package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"

	catalogopg "serums/backend/internal/catalogo/postgres"
	"serums/backend/internal/plataforma"
	procesopg "serums/backend/internal/proceso/postgres"
	publicacionpg "serums/backend/internal/publicacion/postgres"
	"serums/backend/tests/testutil"
)

// Los adaptadores de la publicación y del catálogo propagan cada consulta que falla (ADR 0001).
func TestAdaptadorPublicacionPropagaFallas(t *testing.T) {
	ctx := context.Background()
	a := nuevaAPI(t)
	id := a.cerrado()
	pool, f := a.base.PoolConFallas(t)
	envios := publicacionpg.Envios{Pool: pool}
	ops := map[string]func() error{
		"pendientes": func() error { _, err := envios.Pendientes(ctx); return err },
		"contenidos": func() error { _, err := envios.Contenidos(ctx, id, 1); return err },
		"nombres":    func() error { _, err := envios.Nombres(ctx); return err },
		"listar":     func() error { _, err := publicacionpg.Listar(ctx, pool, id); return err },
		"ultima":     func() error { _, err := publicacionpg.UltimaSecuenciaHuellas(ctx, pool, id); return err },
	}
	for nombre, op := range ops {
		t.Run(nombre, func(t *testing.T) { testutil.RecorrerFallas(t, f, op, nil) })
	}

	// Un archivo de semilla desconocido se rechaza sin tocar la base.
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		return catalogopg.Destino{Tx: tx}.Insertar(ctx, "otro.csv", nil)
	})
	if err == nil {
		t.Fatal("archivo desconocido debía fallar")
	}

	// Activar(nil) desconecta la publicación del cierre.
	publicacionpg.Activar(nil)
	if procesopg.DespuesDeCerrar != nil {
		t.Fatal("Activar(nil) debía desconectar el cierre")
	}
	publicacionpg.Activar(testutil.Firmante(t))
}

// R-21: el enviador armado sobre PostgreSQL copia la plantilla del sitio en el primer envío.
func TestNuevoEnviadorCopiaLaPlantilla(t *testing.T) {
	a := nuevaAPI(t)
	a.cerrado()
	a.base.EjecutarSQL(t, `DELETE FROM publicacion_envio`)
	dir := t.TempDir()
	for _, n := range []string{"index.html", "app.js", "estilos.css", "_headers", "verificar.sh"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	destino := &testutil.DestinoMemoria{}
	_, publica, _ := testutil.Firmante(t).PEM()
	env := publicacionpg.NuevoEnviador(a.base.API, destino, publica, dir)
	if err := env.EnviarPendientes(context.Background()); err != nil {
		t.Fatal(err)
	}
	if b, err := destino.Leer(context.Background(), "index.html"); err != nil || string(b) != "index.html" {
		t.Fatalf("plantilla: %q %v (envíos %d)", b, err, destino.Envios)
	}
	if publicacionpg.NuevoEnviador(a.base.API, destino, publica, "").Plantilla != nil {
		t.Fatal("sin carpeta no se copia la plantilla")
	}
}
