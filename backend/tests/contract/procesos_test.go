package contract

import (
	"encoding/json"
	"net/http"
	"testing"

	"serums/backend/internal/proceso"
)

func decodificar(t *testing.T, cuerpo []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(cuerpo, v); err != nil {
		t.Fatalf("respuesta no es JSON: %v\n%s", err, cuerpo)
	}
}

func esperar(t *testing.T, obtenido, esperado int, cuerpo []byte) {
	t.Helper()
	if obtenido != esperado {
		t.Fatalf("esperaba %d, obtuve %d: %s", esperado, obtenido, cuerpo)
	}
}

// T054: rutas de la historia 1 validadas contra el contrato.
func TestContratoProcesosYConfiguracion(t *testing.T) {
	a := NuevoArnes(t)
	admin := a.Sesion("admin1")
	aprobador := a.Sesion("aprobador1")

	r := a.Hacer(a.Peticion(http.MethodGet, "/procesos", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos", []byte(`{"anio":2026,"periodo":"II"}`), &admin))
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())
	var p struct {
		ID     string `json:"id"`
		Estado string `json:"estado"`
	}
	decodificar(t, r.Body.Bytes(), &p)
	if p.Estado != proceso.EnPreparacion {
		t.Fatalf("estado inicial: %s", p.Estado)
	}

	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos", []byte(`{"anio":2026,"periodo":"II"}`), &admin))
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos", []byte(`{"anio":2027,"periodo":"I"}`), &aprobador))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+p.ID, nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/00000000-0000-0000-0000-000000000000", nil, &admin))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/claves-regla", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/hitos-cronograma", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	var hitos []proceso.HitoCatalogo
	decodificar(t, r.Body.Bytes(), &hitos)
	if len(hitos) != 26 || hitos[0].Codigo != "CONVOCATORIA" || hitos[25].Codigo != "INICIO_ACTIVIDADES" {
		t.Fatalf("el catálogo debe traer las 26 actividades del cronograma en orden: %v", hitos)
	}

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+p.ID+"/configuracion", nil, &admin))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+p.ID+"/preparacion", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	cuerpo, _ := json.Marshal(proceso.ConfiguracionDeEjemplo())
	ruta := "/procesos/" + p.ID + "/configuracion"

	sinVersion := a.Peticion(http.MethodPut, ruta, cuerpo, &admin)
	r = a.Hacer(sinVersion)
	esperar(t, r.Code, http.StatusPreconditionFailed, r.Body.Bytes())

	put := a.Peticion(http.MethodPut, ruta, cuerpo, &admin)
	put.Header.Set("If-Match", `"0"`)
	r = a.Hacer(put)
	esperar(t, r.Code, http.StatusCreated, r.Body.Bytes())

	viejo := a.Peticion(http.MethodPut, ruta, cuerpo, &admin)
	viejo.Header.Set("If-Match", `"0"`)
	r = a.Hacer(viejo)
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())

	invalida := a.Peticion(http.MethodPut, ruta, []byte(`{"reglas":[{"clave":"fases","valor":["OTRA"],"norma":"Norma"}],"cronograma":[]}`), &admin)
	invalida.Header.Set("If-Match", `"1"`)
	r = a.Hacer(invalida)
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, ruta, nil, &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, ruta+"/versiones", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos", nil, &admin))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}
