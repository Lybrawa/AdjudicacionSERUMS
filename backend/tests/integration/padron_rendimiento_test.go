package integration

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"serums/backend/tests/testutil"
)

// SC-003: 40 000 registros validados e incorporados en menos de 2 minutos por carga (objetivo
// interno < 10 s); la segunda carga incluye la comparación de las dos copias (objetivo < 5 s).
func TestHistoria3Rendimiento40000Registros(t *testing.T) {
	if testing.Short() {
		t.Skip("prueba de volumen: se omite con -short")
	}
	dir, esp := testutil.Generados(t, 50, 0, 40000, 4)
	a := nuevaAPI(t)
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")

	inicio := time.Now()
	code, _, cuerpo := a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), admin1, "")
	primera := time.Since(inicio)
	if code != http.StatusCreated {
		t.Fatalf("primera carga: %d %s", code, cuerpo)
	}
	inicio = time.Now()
	code, r, cuerpo := a.subirPadron(id, "padron_otro_orden.csv", testutil.Leer(t, filepath.Join(dir, "padron_otro_orden.csv")), admin2, "")
	segunda := time.Since(inicio)
	if code != http.StatusCreated || r["padron_version"].(map[string]any)["coinciden"] != true {
		t.Fatalf("segunda carga: %d %s", code, cuerpo)
	}
	if esp.Padron.Filas != 40000 {
		t.Fatalf("filas generadas: %d", esp.Padron.Filas)
	}
	t.Logf("EVIDENCIA SC-003: primera carga de 40000 registros en %s; segunda carga con comparación en %s",
		primera.Round(time.Millisecond), segunda.Round(time.Millisecond))
	for _, d := range []time.Duration{primera, segunda} {
		if d > 2*time.Minute {
			t.Fatalf("SC-003 incumplido: %s > 2 min", d)
		}
	}
}
