package contract

import (
	"context"
	"net/http"
	"testing"

	"serums/backend/internal/auditoria"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

// T115: rutas de la historia 8 validadas contra el contrato.
func TestContratoIntegridad(t *testing.T) {
	a := NuevoArnes(t)
	aprobador, auditor := a.Sesion("aprobador1"), a.Sesion("auditor1")
	ctx := context.Background()
	id := testutil.ProcesoCompleto(t, a.Base.API)
	if _, _, err := procesopg.NuevoServicio(a.Base.API, testutil.Cifrador(t)).MarcarListo(ctx, id, testutil.VersionProceso(t, a.Base.API, id),
		auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional"}); err != nil {
		t.Fatal(err)
	}

	r := a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/publicaciones", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	a.Base.EjecutarSQL(t, `UPDATE postulante_habilitado SET nota = 20 WHERE numero_documento = '90000001'`)
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	var v struct {
		IncidenteID string `json:"incidente_id"`
	}
	decodificar(t, r.Body.Bytes(), &v)
	if v.IncidenteID == "" {
		t.Fatalf("la verificación debe abrir un incidente: %s", r.Body.String())
	}

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/incidentes", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/incidentes/"+v.IncidenteID, nil, &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodGet, "/incidentes/00000000-0000-0000-0000-000000000000", nil, &aprobador))
	esperar(t, r.Code, http.StatusNotFound, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/avisos", nil, &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	var avisos []struct {
		ID string `json:"id"`
	}
	decodificar(t, r.Body.Bytes(), &avisos)
	r = a.Hacer(a.Peticion(http.MethodPost, "/avisos/"+avisos[0].ID+"/leer", nil, &aprobador))
	esperar(t, r.Code, http.StatusNoContent, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodPost, "/incidentes/"+v.IncidenteID+"/restaurar", nil, &auditor))
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/incidentes/"+v.IncidenteID+"/resolver", []byte(`{"resolucion_numero":"RD 1","descripcion":"x"}`), &aprobador))
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/incidentes/"+v.IncidenteID+"/restaurar", nil, &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/incidentes/"+v.IncidenteID+"/restaurar", nil, &aprobador))
	esperar(t, r.Code, http.StatusConflict, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/incidentes/"+v.IncidenteID+"/resolver",
		[]byte(`{"resolucion_numero":"RD N.º 050-2026-DIGEP","descripcion":"Se restauró el padrón publicado"}`), &aprobador))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}
