package integration

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"serums/backend/internal/httpapi"
	ofertacu "serums/backend/internal/oferta/casosdeuso"
	"serums/backend/tests/testutil"
)

// R-09, RN-057: dos cargas simultáneas sobre la misma versión del proceso: una prospera y la otra recibe 409.
func TestHistoria2CargasSimultaneas(t *testing.T) {
	dir, _ := testutil.Generados(t, 1500, 0, 20, 4)
	a := nuevaAPI(t)
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	archivo := testutil.Leer(t, filepath.Join(dir, "oferta_valida.xlsx"))
	version := a.versionProceso(admin1, id)

	var wg sync.WaitGroup
	codigos := make([]int, 2)
	for i, s := range []testutil.SesionPrueba{admin1, admin2} {
		wg.Add(1)
		go func(i int, s testutil.SesionPrueba) {
			defer wg.Done()
			codigos[i], _, _ = a.subir("/procesos/"+id+"/oferta/cargas", "oferta_valida.xlsx", archivo, s, version)
		}(i, s)
	}
	wg.Wait()
	creadas, conflictos := 0, 0
	for _, c := range codigos {
		switch c {
		case http.StatusCreated:
			creadas++
		case http.StatusConflict:
			conflictos++
		}
	}
	if creadas != 1 || conflictos != 1 {
		t.Fatalf("esperaba una carga creada y un 409; obtuve %v", codigos)
	}
	if n := a.contar("SELECT count(*) FROM oferta_version"); n != 1 {
		t.Fatalf("solo debe existir una versión: %d", n)
	}
}

// Una carga cortada a mitad (contexto cancelado justo antes de insertar) no deja filas y el borrador
// anterior queda intacto.
func TestHistoria2CargaCortadaNoDejaRastro(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	archivo := testutil.Leer(t, testutil.Testdata("oferta_tildes.csv"))
	if code, _, cuerpo := a.subirOferta(id, "oferta_tildes.csv", archivo, admin); code != http.StatusCreated {
		t.Fatalf("primera carga: %d %s", code, cuerpo)
	}
	plazas := a.contar("SELECT count(*) FROM plaza")

	ctx, cancelar := context.WithCancel(context.Background())
	ofertacu.GanchoAntesDeInsertar = func() { cancelar() }
	t.Cleanup(func() { ofertacu.GanchoAntesDeInsertar = nil })

	cuerpo, tipo := testutil.Multipart(t, "oferta_tildes.csv", archivo)
	req := httptest.NewRequest(http.MethodPost, httpapi.Prefijo+"/procesos/"+id+"/oferta/cargas", bytes.NewReader(cuerpo)).WithContext(ctx)
	req.Header.Set("Content-Type", tipo)
	req.Header.Set("If-Match", strconv.Itoa(a.versionProceso(admin, id)))
	admin.Preparar(req)
	a.h.ServeHTTP(httptest.NewRecorder(), req)

	if n := a.contar("SELECT count(*) FROM plaza"); n != plazas {
		t.Fatalf("la carga cortada dejó filas: %d → %d", plazas, n)
	}
	if n := a.contar("SELECT count(*) FROM oferta_version WHERE estado = 'BORRADOR' AND numero = 1"); n != 1 {
		t.Fatal("el borrador anterior debe quedar intacto")
	}
	if n := a.contar("SELECT count(*) FROM oferta_version"); n != 1 {
		t.Fatalf("no debe quedar una versión nueva: %d", n)
	}
}
