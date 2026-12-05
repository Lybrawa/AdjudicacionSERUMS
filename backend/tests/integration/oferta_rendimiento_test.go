package integration

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"serums/backend/tests/testutil"
)

// SC-002: 15 000 filas de oferta validadas e incorporadas en menos de 1 minuto (objetivo interno
// < 10 s). El tiempo medido queda en la salida de la prueba como evidencia.
func TestHistoria2Rendimiento15000Filas(t *testing.T) {
	if testing.Short() {
		t.Skip("prueba de volumen: se omite con -short")
	}
	dir, esp := testutil.Generados(t, 15000, 0, 20, 4)
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	archivo := testutil.Leer(t, filepath.Join(dir, "oferta_valida.xlsx"))

	inicio := time.Now()
	code, r, cuerpo := a.subirOferta(id, "oferta_valida.xlsx", archivo, admin)
	duracion := time.Since(inicio)
	if code != http.StatusCreated {
		t.Fatalf("carga de 15 000 filas: %d %s", code, cuerpo)
	}
	if int(r["filas_totales"].(float64)) != esp.Oferta.Filas || esp.Oferta.Filas != 15000 {
		t.Fatalf("filas: %v, esperaba 15000", r["filas_totales"])
	}
	t.Logf("EVIDENCIA SC-002: 15000 filas de oferta validadas e incorporadas en %s", duracion.Round(time.Millisecond))
	if duracion > time.Minute {
		t.Fatalf("SC-002 incumplido: %s > 1 min", duracion)
	}
	if duracion > 10*time.Second {
		t.Logf("aviso: supera el objetivo interno de 10 s")
	}
}
