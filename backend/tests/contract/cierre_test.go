package contract

import (
	"net/http"
	"testing"

	"serums/backend/tests/testutil"
)

// T103: cierre y huellas validados contra el contrato.
func TestContratoCierre(t *testing.T) {
	a := NuevoArnes(t)
	admin, auditor := a.Sesion("admin1"), a.Sesion("auditor1")

	incompleto := testutil.ProcesoConfigurado(t, a.Base.API, 2027, "I")
	req := a.Peticion(http.MethodPost, "/procesos/"+incompleto+"/listo-para-convocar", nil, &admin)
	req.Header.Set("If-Match", a.version(&admin, incompleto))
	r := a.Hacer(req)
	esperar(t, r.Code, http.StatusUnprocessableEntity, r.Body.Bytes())

	id := testutil.ProcesoCompleto(t, a.Base.API)
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/listo-para-convocar", nil, &admin))
	esperar(t, r.Code, http.StatusPreconditionFailed, r.Body.Bytes())
	req = a.Peticion(http.MethodPost, "/procesos/"+id+"/listo-para-convocar", nil, &auditor)
	req.Header.Set("If-Match", a.version(&auditor, id))
	r = a.Hacer(req)
	esperar(t, r.Code, http.StatusForbidden, r.Body.Bytes())
	req = a.Peticion(http.MethodPost, "/procesos/"+id+"/listo-para-convocar", nil, &admin)
	req.Header.Set("If-Match", a.version(&admin, id))
	r = a.Hacer(req)
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())

	r = a.Hacer(a.Peticion(http.MethodGet, "/procesos/"+id+"/huellas", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
	r = a.Hacer(a.Peticion(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, &auditor))
	esperar(t, r.Code, http.StatusOK, r.Body.Bytes())
}
