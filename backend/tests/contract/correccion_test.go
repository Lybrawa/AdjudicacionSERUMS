package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"serums/backend/internal/auditoria"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

var pdfContrato = []byte("%PDF-1.4\n%%EOF\n")

func (a *Arnes) documento(metodo, ruta string, campos map[string]string, s *testutil.SesionPrueba) *httptest.ResponseRecorder {
	a.t.Helper()
	cuerpo, tipo := testutil.MultipartCampo(a.t, "documento", "doc.pdf", pdfContrato, campos)
	req := httptest.NewRequest(metodo, "/api/v1"+ruta, bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", tipo)
	s.Preparar(req)
	return a.Hacer(req)
}

// T140: rutas de la historia 7 validadas contra el contrato.
func TestContratoCorreccion(t *testing.T) {
	a := NuevoArnes(t)
	admin, aprobador, auditor := a.Sesion("admin1"), a.Sesion("aprobador1"), a.Sesion("auditor1")
	id := testutil.ProcesoCompleto(t, a.Base.API)
	if _, _, err := procesopg.NuevoServicio(a.Base.API, testutil.Cifrador(t)).MarcarListo(context.Background(), id, testutil.VersionProceso(t, a.Base.API, id),
		auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional"}); err != nil {
		t.Fatal(err)
	}
	datos, _ := json.Marshal(map[string]any{"numero": "RD 900-2026", "fecha": "2026-12-05", "tipo": "RECTIFICACION",
		"motivo": "Corrige una nota", "alcance": []map[string]string{{"elemento": "PADRON", "clave": "90000001|MEDICINA", "accion": "MODIFICAR"}}})
	r := a.documento(http.MethodPost, "/procesos/"+id+"/resoluciones", map[string]string{"datos": string(datos)}, &admin)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	var res struct {
		ID string `json:"id"`
	}
	decodificar(t, r.Body.Bytes(), &res)
	r = a.documento(http.MethodPost, "/procesos/"+id+"/resoluciones", map[string]string{"datos": string(datos)}, &admin)
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())

	for _, ruta := range []string{"/procesos/" + id + "/resoluciones", "/resoluciones/" + res.ID, "/resoluciones/" + res.ID + "/documento"} {
		r = a.Hacer(a.Peticion(http.MethodGet, ruta, nil, &auditor))
		esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	}
	r = a.documento(http.MethodPut, "/resoluciones/"+res.ID, map[string]string{"datos": string(datos)}, &admin)
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/reaperturas", []byte(`{}`), &admin))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/reaperturas", []byte(`{"resolucion_id":"`+res.ID+`"}`), &admin))
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	var x struct {
		ID string `json:"id"`
	}
	decodificar(t, r.Body.Bytes(), &x)

	r = a.Hacer(a.Peticion(http.MethodPost, "/reaperturas/"+x.ID+"/confirmar", nil, &aprobador))
	esperar(t, r.Code, http.StatusPreconditionFailed, r.Body.Bytes())
	req := a.Peticion(http.MethodPost, "/reaperturas/"+x.ID+"/confirmar", nil, &aprobador)
	req.Header.Set("If-Match", a.version(&aprobador, id))
	r = a.Hacer(req)
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/reaperturas/"+x.ID+"/informe-cambios", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/reaperturas", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/reaperturas/"+x.ID+"/rechazar", []byte(`{"motivo":"No procede"}`), &aprobador))
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())
	r = a.documento(http.MethodPost, "/reaperturas/"+x.ID+"/cancelar", map[string]string{"motivo": "Resolución anulada"}, &aprobador)
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}
