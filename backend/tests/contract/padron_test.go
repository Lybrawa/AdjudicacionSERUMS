package contract

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"serums/backend/tests/testutil"
)

func (a *Arnes) version(s *testutil.SesionPrueba, id string) string {
	var p struct {
		Version int `json:"version"`
	}
	decodificar(a.t, a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id, nil, s)).Body.Bytes(), &p)
	return strconv.Itoa(p.Version)
}

func (a *Arnes) subirPadron(id, nombre string, contenido []byte, s *testutil.SesionPrueba) *httptest.ResponseRecorder {
	a.t.Helper()
	cuerpo, tipo := testutil.MultipartCampos(a.t, nombre, contenido, nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/procesos/"+id+"/padron/cargas", bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", tipo)
	req.Header.Set("If-Match", a.version(s, id))
	s.Preparar(req)
	return a.Hacer(req)
}

// T078: rutas de la historia 3 validadas contra el contrato.
func TestContratoPadron(t *testing.T) {
	dir, _ := testutil.Generados(t, 50, 0, 100, 4)
	a := NuevoArnes(t)
	admin1, admin2 := a.Sesion("admin1"), a.Sesion("admin2")
	aprobador, auditor := a.Sesion("aprobador1"), a.Sesion("auditor1")
	id := testutil.ProcesoConfigurado(t, a.Base.API, 2026, "II")

	r := a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/padron", nil, &aprobador))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())

	r = a.subirPadron(id, "padron_errores.xlsx", testutil.Leer(t, filepath.Join(dir, "padron_errores.xlsx")), &admin1)
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	r = a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), &admin1)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	r = a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), &admin1)
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())
	r = a.subirPadron(id, "padron_3_diferencias.csv", testutil.Leer(t, filepath.Join(dir, "padron_3_diferencias.csv")), &admin2)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	var res struct {
		CargaID string `json:"carga_id"`
		Version struct {
			ID string `json:"id"`
		} `json:"padron_version"`
	}
	decodificar(t, r.Body.Bytes(), &res)
	ruta := "/procesos/" + id + "/padron/versiones/" + res.Version.ID

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/padron/versiones", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, ruta+"/comparacion?pagina=1&tamano=10", nil, &admin1))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, ruta+"/aprobar", nil, &aprobador))
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, ruta+"/rechazar", []byte(`{"motivo":"Las copias no coinciden"}`), &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), &admin1)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	r = a.subirPadron(id, "padron_otro_orden.csv", testutil.Leer(t, filepath.Join(dir, "padron_otro_orden.csv")), &admin2)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	decodificar(t, r.Body.Bytes(), &res)
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+res.Version.ID+"/aprobar", nil, &admin1))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+res.Version.ID+"/aprobar", nil, &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/padron", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/cargas?tipo=PADRON&pagina=1&tamano=50", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	// Una institución ofertante ve solo sus propias cargas: ninguna del padrón (FR-033, RN-039).
	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/cargas", nil, a.sesionInstitucion()))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	var deInstitucion struct {
		Total int `json:"total"`
	}
	decodificar(t, r.Body.Bytes(), &deInstitucion)
	if deInstitucion.Total != 0 {
		t.Fatalf("la institución no ve las cargas del padrón: %d", deInstitucion.Total)
	}
	r = a.Hacer(a.Peticion(http.MethodGet, "/cargas/"+res.CargaID+"/archivo", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/cargas/"+res.CargaID+"/archivo", nil, &admin1))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/cargas/00000000-0000-0000-0000-000000000000/archivo", nil, &auditor))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/auditoria?pagina=1&tamano=20&resultado=RECHAZADO", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}

func (a *Arnes) sesionInstitucion() *testutil.SesionPrueba {
	s := a.Sesion("inst-diresa-aya")
	return &s
}

// RN-012: el contrato no tiene ninguna operación que modifique la nota del padrón.
func TestContratoSinOperacionQueModifiqueLaNota(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile(rutaContrato())
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	for ruta, item := range doc.Paths.Map() {
		if !strings.Contains(ruta, "padron") && !strings.Contains(ruta, "postulante") {
			continue
		}
		for metodo, op := range item.Operations() {
			if metodo == http.MethodPut || metodo == http.MethodPatch || metodo == http.MethodDelete {
				t.Errorf("%s %s modificaría el padrón", metodo, ruta)
			}
			if op.RequestBody == nil || op.RequestBody.Value == nil {
				continue
			}
			for _, contenido := range op.RequestBody.Value.Content {
				if contenido.Schema != nil && contenido.Schema.Value != nil {
					if _, ok := contenido.Schema.Value.Properties["nota"]; ok {
						t.Errorf("%s %s recibe una nota", metodo, ruta)
					}
				}
			}
		}
	}
}
