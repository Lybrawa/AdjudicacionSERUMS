package contract

import (
	"net/http"
	"testing"

	"serums/backend/tests/testutil"
)

// T153: avance por institución y consolidación de la oferta (historia 6) contra el contrato.
func TestContratoOfertaInstitucion(t *testing.T) {
	a := NuevoArnes(t)
	admin, essalud := a.Sesion("admin1"), a.Sesion("inst-essalud")
	id := testutil.ProcesoConfigurado(t, a.Base.API, 2026, "II")
	pr := "/procesos/" + id

	consolidar := func(s *testutil.SesionPrueba, ifMatch string) int {
		req := a.Peticion(http.MethodPost, pr+"/oferta/consolidar", nil, s)
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		r := a.Hacer(req)
		return r.Code
	}

	r := a.Hacer(a.Peticion(http.MethodGet, pr+"/oferta/instituciones", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, pr+"/oferta/instituciones", nil, &essalud))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())

	if c := consolidar(&admin, ""); c != http.StatusPreconditionFailed {
		t.Fatalf("sin If-Match: %d", c)
	}
	if c := consolidar(&admin, a.version(&admin, id)); c != http.StatusConflict {
		t.Fatalf("sin cargas parciales: %d", c)
	}
	if c := consolidar(&essalud, a.version(&admin, id)); c != http.StatusForbidden {
		t.Fatalf("una institución no consolida: %d", c)
	}

	r = a.subir(pr+"/oferta/cargas", "essalud.csv", testutil.Leer(t, testutil.Testdata("oferta_essalud.csv")), &essalud, a.version(&admin, id))
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	r = a.subir(pr+"/oferta/cargas", "mixta.csv", testutil.Leer(t, testutil.Testdata("oferta_aya_con_essalud.csv")), &essalud, a.version(&admin, id))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, pr+"/oferta", nil, &essalud))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, pr+"/oferta/versiones", nil, &essalud))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, pr+"/oferta/versiones?ambito=NACIONAL", nil, &essalud))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, pr+"/cargas", nil, &essalud))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	req := a.Peticion(http.MethodPost, pr+"/oferta/consolidar", nil, &admin)
	req.Header.Set("If-Match", a.version(&admin, id))
	r = a.Hacer(req)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, pr+"/oferta/instituciones", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}
