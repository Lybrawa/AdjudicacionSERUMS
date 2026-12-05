package contract

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"serums/backend/internal/antivirus"
	"serums/backend/tests/testutil"
)

func (a *Arnes) subir(ruta, nombre string, contenido []byte, s *testutil.SesionPrueba, ifMatch string) *httptest.ResponseRecorder {
	a.t.Helper()
	cuerpo, tipo := testutil.Multipart(a.t, nombre, contenido)
	req := httptest.NewRequest(http.MethodPost, "/api/v1"+ruta, bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", tipo)
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	s.Preparar(req)
	return a.Hacer(req)
}

// T065: rutas de la historia 2 validadas contra el contrato.
func TestContratoOferta(t *testing.T) {
	a := NuevoArnes(t)
	admin := a.Sesion("admin1")
	auditor := a.Sesion("auditor1")
	id := testutil.ProcesoConfigurado(t, a.Base.API, 2026, "II")

	for _, ruta := range []string{"/plantillas/oferta", "/plantillas/oferta?formato=csv", "/plantillas/padron"} {
		r := a.Hacer(a.Peticion(http.MethodGet, ruta, nil, &admin))
		esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	}

	r := a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/oferta", nil, &admin))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())

	var p struct {
		Version int `json:"version"`
	}
	decodificar(t, a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id, nil, &admin)).Body.Bytes(), &p)
	version := strconv.Itoa(p.Version)
	ruta := "/procesos/" + id + "/oferta/cargas"
	tildes := testutil.Leer(t, testutil.Testdata("oferta_tildes.csv"))

	r = a.subir(ruta, "oferta_tildes.csv", tildes, &admin, "")
	esperar(t, r.Code, http.StatusPreconditionFailed, r.Body.Bytes())

	r = a.subir(ruta, "oferta_tildes.csv", tildes, &auditor, version)
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())

	r = a.subir(ruta, "oferta_tildes.csv", tildes, &admin, version)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	var creada struct {
		VersionID string `json:"version_id"`
	}
	decodificar(t, r.Body.Bytes(), &creada)

	r = a.subir(ruta, "oferta_tildes.csv", tildes, &admin, version)
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())

	decodificar(t, a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id, nil, &admin)).Body.Bytes(), &p)
	r = a.subir(ruta, "oferta_otro_proceso.csv", testutil.Leer(t, testutil.Testdata("oferta_otro_proceso.csv")), &admin, strconv.Itoa(p.Version))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	var conErrores struct {
		CargaID string `json:"carga_id"`
	}
	decodificar(t, r.Body.Bytes(), &conErrores)

	r = a.subir(ruta, "no_es_excel.xlsx", testutil.Leer(t, testutil.Testdata("no_es_excel.xlsx")), &admin, strconv.Itoa(p.Version))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/oferta", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/oferta/versiones", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/oferta/versiones/"+creada.VersionID+"/plazas?pagina=1&tamano=2&profesion=MEDICINA", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/cargas/"+conErrores.CargaID+"/reporte", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/cargas/00000000-0000-0000-0000-000000000000/reporte", nil, &admin))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())
}

// FR-083: la descarga de un archivo infectado responde 409 según el contrato.
func TestContratoDescargaInfectada(t *testing.T) {
	a := NuevoArnes(t)
	admin, auditor := a.Sesion("admin1"), a.Sesion("auditor1")
	id := testutil.ProcesoConfigurado(t, a.Base.API, 2026, "II")
	r := a.subir("/procesos/"+id+"/oferta/cargas", "oferta.csv", antivirus.EICAR(), &admin, a.version(&admin, id))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	var res struct {
		CargaID string `json:"carga_id"`
	}
	decodificar(t, r.Body.Bytes(), &res)
	r = a.Hacer(a.Peticion(http.MethodGet, "/cargas/"+res.CargaID+"/archivo", nil, &auditor))
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())
}
