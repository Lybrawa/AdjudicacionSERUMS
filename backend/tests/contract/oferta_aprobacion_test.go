package contract

import (
	"net/http"
	"testing"

	"serums/backend/tests/testutil"
)

// T098: aprobar y devolver la oferta, validados contra el contrato.
func TestContratoAprobacionOferta(t *testing.T) {
	a := NuevoArnes(t)
	admin, aprobador := a.Sesion("admin1"), a.Sesion("aprobador1")
	id := testutil.ProcesoConfigurado(t, a.Base.API, 2026, "II")
	tildes := testutil.Leer(t, testutil.Testdata("oferta_tildes.csv"))
	ruta := "/procesos/" + id + "/oferta/cargas"

	subir := func() string {
		r := a.subir(ruta, "oferta.csv", tildes, &admin, a.version(&admin, id))
		esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
		var res struct {
			VersionID string `json:"version_id"`
		}
		decodificar(t, r.Body.Bytes(), &res)
		return res.VersionID
	}

	v1 := subir()
	base := "/procesos/" + id + "/oferta/versiones/" + v1
	r := a.Hacer(a.Peticion(http.MethodPost, base+"/devolver", []byte(`{"observaciones":"x"}`), &aprobador))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, base+"/aprobar", []byte(`{"resolucion":"RD 1-2026"}`), &admin))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, base+"/devolver", []byte(`{"observaciones":"Revise las plazas"}`), &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, base+"/aprobar", []byte(`{"resolucion":"RD 1-2026"}`), &aprobador))
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())

	v2 := subir()
	base = "/procesos/" + id + "/oferta/versiones/" + v2
	r = a.Hacer(a.Peticion(http.MethodPost, base+"/aprobar", []byte(`{"resolucion":""}`), &aprobador))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, base+"/aprobar", []byte(`{"resolucion":"RD N.º 123-2026-DIGEP/MINSA"}`), &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}
