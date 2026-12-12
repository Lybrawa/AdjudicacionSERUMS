package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"serums/backend/internal/acceso"
	"sync"
	"testing"

	"serums/backend/internal/auditoria"
)

type sesionesFalsas map[string]*acceso.Sesion

func (s sesionesFalsas) Obtener(_ context.Context, id string) (*acceso.Sesion, error) {
	if ses, ok := s[id]; ok {
		return ses, nil
	}
	return nil, acceso.ErrSinSesion
}

type auditorFalso struct {
	mu       sync.Mutex
	rechazos []auditoria.Entrada
}

func (a *auditorFalso) RegistrarRechazo(_ context.Context, e auditoria.Entrada) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rechazos = append(a.rechazos, e)
	return nil
}

func preparar() (*Guardia, *auditorFalso) {
	aud := &auditorFalso{}
	g := &Guardia{
		Sesiones: sesionesFalsas{
			"s-admin":   {Usuario: "admin1", Roles: []string{acceso.RolAdministrador}, CSRF: "t-admin"},
			"s-auditor": {Usuario: "auditor1", Roles: []string{acceso.RolAuditor}, CSRF: "t-aud"},
			"s-inst":    {Usuario: "inst-essalud", Roles: []string{acceso.RolInstitucion}, InstitucionID: "ESSALUD", CSRF: "t-inst"},
		},
		Auditor: aud,
	}
	return g, aud
}

func llamar(h http.Handler, metodo, sesion, csrf string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metodo, "/api/v1/x", nil)
	if sesion != "" {
		r.AddCookie(&http.Cookie{Name: NombreCookie, Value: sesion})
	}
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func codigo(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var p struct {
		Codigo string `json:"codigo"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	return p.Codigo
}

var ok = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func TestSinSesionResponde401(t *testing.T) {
	g, _ := preparar()
	if rec := llamar(g.Proteger(acceso.AccionProcesoConsultar, ok), http.MethodGet, "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperaba 401, obtuve %d", rec.Code)
	}
	if rec := llamar(g.Proteger(acceso.AccionProcesoConsultar, ok), http.MethodGet, "inexistente", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sesión desconocida: esperaba 401, obtuve %d", rec.Code)
	}
}

// RN-040, R-11: el auditor solo usa GET, salvo verificar huellas.
func TestAuditorSoloLectura(t *testing.T) {
	g, aud := preparar()
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rec := llamar(g.Proteger(acceso.AccionProcesoCrear, ok), m, "s-auditor", "t-aud")
		if rec.Code != http.StatusForbidden || codigo(t, rec) != "SOLO_LECTURA" {
			t.Fatalf("%s del auditor: esperaba 403 SOLO_LECTURA, obtuve %d %q", m, rec.Code, codigo(t, rec))
		}
	}
	if len(aud.rechazos) != 4 {
		t.Fatalf("cada rechazo debe auditarse: esperaba 4, obtuve %d", len(aud.rechazos))
	}
	if rec := llamar(g.Proteger(acceso.AccionAuditoriaConsultar, ok), http.MethodGet, "s-auditor", ""); rec.Code != http.StatusOK {
		t.Fatalf("GET del auditor: esperaba 200, obtuve %d", rec.Code)
	}
	if rec := llamar(g.Proteger(acceso.AccionHuellasVerificar, ok), http.MethodPost, "s-auditor", "t-aud"); rec.Code != http.StatusOK {
		t.Fatalf("verificar huellas del auditor: esperaba 200, obtuve %d", rec.Code)
	}
}

func TestRutaSinPermisoDeclaradoSeNiega(t *testing.T) {
	g, _ := preparar()
	if rec := llamar(g.Proteger("", ok), http.MethodGet, "s-admin", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("ruta sin permiso: esperaba 403, obtuve %d", rec.Code)
	}
	if rec := llamar(g.Proteger(acceso.Accion("NO_EXISTE"), ok), http.MethodGet, "s-admin", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("acción desconocida: esperaba 403, obtuve %d", rec.Code)
	}
}

func TestRolSinPermisoSeNiegaYSeAudita(t *testing.T) {
	g, aud := preparar()
	rec := llamar(g.Proteger(acceso.AccionProcesoCrear, ok), http.MethodPost, "s-inst", "t-inst")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("esperaba 403, obtuve %d", rec.Code)
	}
	if len(aud.rechazos) != 1 || aud.rechazos[0].Resultado != auditoria.Rechazado {
		t.Fatalf("el rechazo debe auditarse como RECHAZADO: %+v", aud.rechazos)
	}
}

func TestPermitidoPoneLaSesionEnElContexto(t *testing.T) {
	g, _ := preparar()
	var vista *acceso.Sesion
	h := g.Proteger(acceso.AccionOfertaCargar, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vista = acceso.SesionDe(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	if rec := llamar(h, http.MethodPost, "s-inst", "t-inst"); rec.Code != http.StatusOK {
		t.Fatalf("esperaba 200, obtuve %d", rec.Code)
	}
	if vista == nil || vista.InstitucionID != "ESSALUD" {
		t.Fatalf("la sesión con institucion_id debe estar en el contexto: %+v", vista)
	}
}

func TestCambioDeEstadoExigeCSRF(t *testing.T) {
	g, _ := preparar()
	if rec := llamar(g.Proteger(acceso.AccionProcesoCrear, ok), http.MethodPost, "s-admin", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("sin X-CSRF-Token: esperaba 403, obtuve %d", rec.Code)
	}
	if rec := llamar(g.Proteger(acceso.AccionProcesoCrear, ok), http.MethodPost, "s-admin", "otro"); rec.Code != http.StatusForbidden {
		t.Fatalf("X-CSRF-Token incorrecto: esperaba 403, obtuve %d", rec.Code)
	}
	if rec := llamar(g.Proteger(acceso.AccionProcesoCrear, ok), http.MethodPost, "s-admin", "t-admin"); rec.Code != http.StatusOK {
		t.Fatalf("con X-CSRF-Token: esperaba 200, obtuve %d", rec.Code)
	}
}
