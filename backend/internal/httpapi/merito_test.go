package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"serums/backend/internal/acceso"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/merito"
	meritocu "serums/backend/internal/merito/casosdeuso"
	"serums/backend/internal/proceso"
)

type almacenMeritoStub struct {
	err error
}

func (a almacenMeritoStub) Calcular(_ context.Context, id string, fase merito.Fase, actor string) (meritocu.CalculoResumen, error) {
	return meritocu.CalculoResumen{ID: "calc-1", ProcesoID: id, Fase: fase, Estado: "BORRADOR", CalculadoPor: actor}, a.err
}
func (a almacenMeritoStub) ObtenerCalculo(_ context.Context, id string, fase merito.Fase, _ string, _ bool) (meritocu.DetalleCalculo, error) {
	return meritocu.DetalleCalculo{Calculo: meritocu.CalculoResumen{ID: "calc-1", ProcesoID: id, Fase: fase}}, a.err
}
func (a almacenMeritoStub) Sortear(_ context.Context, _ string, _ merito.Fase, prof, grp, semilla, actor string) (merito.ActaSorteo, error) {
	return merito.ActaSorteo{ID: "acta-1", Profesion: prof, GrupoClave: grp, SemillaPublica: semilla, EjecutadoPor: actor}, a.err
}
func (a almacenMeritoStub) VerificarActa(_ context.Context, id string, _ bool) (merito.VerificacionSorteo, error) {
	return merito.VerificacionSorteo{ActaID: id, Valido: true}, a.err
}
func (a almacenMeritoStub) AprobarMerito(_ context.Context, id string, fase merito.Fase, res, actor string) (meritocu.CalculoResumen, error) {
	return meritocu.CalculoResumen{ID: "calc-1", ProcesoID: id, Fase: fase, Estado: "APROBADO", ResolucionAprobacion: res, AprobadoPor: actor}, a.err
}
func (a almacenMeritoStub) PublicarMerito(_ context.Context, id string, fase merito.Fase, actor string) (meritocu.CalculoResumen, error) {
	return meritocu.CalculoResumen{ID: "calc-1", ProcesoID: id, Fase: fase, Estado: "PUBLICADO", PublicadoPor: actor}, a.err
}
func (a almacenMeritoStub) ObtenerPrograma(_ context.Context, id string, fase merito.Fase, _ bool) (meritocu.ProgramaVista, error) {
	return meritocu.ProgramaVista{ID: "prog-1", ProcesoID: id, Fase: fase, Estado: "BORRADOR"}, a.err
}
func (a almacenMeritoStub) GuardarSalas(_ context.Context, id string, fase merito.Fase, salas []merito.SalaEntrada, actor string) (meritocu.ProgramaVista, error) {
	return meritocu.ProgramaVista{ID: "prog-1", ProcesoID: id, Fase: fase, Estado: "BORRADOR", ProgramadoPor: actor, Salas: salas}, a.err
}
func (a almacenMeritoStub) AprobarSalas(_ context.Context, id string, fase merito.Fase, res, actor string) (meritocu.ProgramaVista, error) {
	return meritocu.ProgramaVista{ID: "prog-1", ProcesoID: id, Fase: fase, Estado: "APROBADO", ResolucionAprobacion: res, AprobadoPor: actor}, a.err
}
func (a almacenMeritoStub) PublicarSalas(_ context.Context, id string, fase merito.Fase, actor string) (meritocu.ProgramaVista, error) {
	return meritocu.ProgramaVista{ID: "prog-1", ProcesoID: id, Fase: fase, Estado: "PUBLICADO", PublicadoPor: actor}, a.err
}
func (a almacenMeritoStub) ListarConductores(_ context.Context) ([]meritocu.ConductorHabilitado, error) {
	return []meritocu.ConductorHabilitado{{Usuario: "conductor1", Nombre: "Conductor 1"}}, a.err
}
func (a almacenMeritoStub) ObtenerMiMerito(_ context.Context, _ string, _ merito.Fase, _ string) (meritocu.MiMerito, error) {
	return meritocu.MiMerito{Condicion: "APTO", Puesto: 1}, a.err
}
func (a almacenMeritoStub) ObtenerPublicacionPublica(_ context.Context, _ string, fase merito.Fase, _ string) (meritocu.PublicacionPublica, error) {
	return meritocu.PublicacionPublica{ProcesoCodigo: "2026-II", Fase: fase}, a.err
}

func servidorMeritoPrueba(t *testing.T, alm meritocu.Almacen, sesiones sesionesMock) http.Handler {
	t.Helper()
	h, err := NuevoServidor(Dependencias{
		Config: ConfigPrueba(),
		Servicios: Servicios{
			Sesiones:     sesiones,
			Idempotencia: idemMock{},
		},
		Extensiones: []func(*Servidor){
			func(s *Servidor) {
				RegistrarMerito(s, meritocu.Servicio{Almacen: alm})
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func peticionMerito(h http.Handler, metodo, ruta, cookie, csrf string, cuerpo any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if cuerpo != nil {
		if raw, ok := cuerpo.(string); ok {
			buf.WriteString(raw)
		} else {
			_ = json.NewEncoder(&buf).Encode(cuerpo)
		}
	}
	req := httptest.NewRequest(metodo, ruta, &buf)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: accesoweb.NombreCookie, Value: cookie})
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRutasMeritoFlujoYPermisos(t *testing.T) {
	ses := sesionesMock{
		"admin":  {Usuario: "admin1", Roles: []string{acceso.RolAdministrador}, CSRF: "c1"},
		"aprob":  {Usuario: "aprob1", Roles: []string{acceso.RolAprobador}, CSRF: "c2"},
		"comite": {Usuario: "comite1", Roles: []string{acceso.RolComiteCentral}, CSRF: "c3"},
		"veedor": {Usuario: "veedor1", Roles: []string{acceso.RolVeedor}, CSRF: "c4"},
		"post":   {Usuario: "postulante1", Roles: []string{acceso.RolPostulante}, CSRF: "c5"},
	}
	h := servidorMeritoPrueba(t, almacenMeritoStub{}, ses)
	pid := "11111111-1111-1111-1111-111111111111"

	// Calcular, consultar, sortear, aprobar, publicar mérito
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/merito/calcular", "admin", "c1", map[string]any{"fase": "REMUNERADA"}); rec.Code != http.StatusOK {
		t.Fatalf("calcular=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "GET", Prefijo+"/procesos/"+pid+"/merito?fase=REMUNERADA", "veedor", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("consultar=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/merito/sorteos", "admin", "c1", map[string]any{"fase": "REMUNERADA", "profesion": "MEDICINA", "grupoClave": "G1", "semillaPublica": "SEMILLA-1"}); rec.Code != http.StatusOK {
		t.Fatalf("sortear=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/merito/aprobar", "aprob", "c2", map[string]any{"fase": "REMUNERADA", "resolucion": "RD-001"}); rec.Code != http.StatusOK {
		t.Fatalf("aprobar=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/merito/publicar", "comite", "c3", map[string]any{"fase": "REMUNERADA"}); rec.Code != http.StatusOK {
		t.Fatalf("publicar=%d %s", rec.Code, rec.Body.String())
	}

	// Salas y conductores
	if rec := peticionMerito(h, "PUT", Prefijo+"/procesos/"+pid+"/salas", "admin", "c1", map[string]any{"fase": "REMUNERADA", "salas": []any{}}); rec.Code != http.StatusOK {
		t.Fatalf("guardar salas=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "GET", Prefijo+"/procesos/"+pid+"/salas?fase=REMUNERADA", "veedor", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("obtener salas=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/salas/aprobar", "aprob", "c2", map[string]any{"fase": "REMUNERADA", "resolucion": "RD-002"}); rec.Code != http.StatusOK {
		t.Fatalf("aprobar salas=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/salas/publicar", "comite", "c3", map[string]any{"fase": "REMUNERADA"}); rec.Code != http.StatusOK {
		t.Fatalf("publicar salas=%d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMerito(h, "GET", Prefijo+"/merito/conductores", "admin", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("conductores=%d %s", rec.Code, rec.Body.String())
	}

	// Postulante y público (X-Robots-Tag: noindex, nofollow)
	if rec := peticionMerito(h, "GET", Prefijo+"/procesos/"+pid+"/mi-merito", "post", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("mi-merito=%d %s", rec.Code, rec.Body.String())
	}
	recPub := peticionMerito(h, "GET", Prefijo+"/publico/procesos/"+pid+"/merito", "", "", nil)
	if recPub.Code != http.StatusOK || recPub.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Fatalf("publico=%d robots=%q", recPub.Code, recPub.Header().Get("X-Robots-Tag"))
	}
	recVer := peticionMerito(h, "GET", Prefijo+"/merito/sorteos/"+pid+"/verificar", "", "", nil)
	if recVer.Code != http.StatusOK || recVer.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Fatalf("verificar=%d robots=%q", recVer.Code, recVer.Header().Get("X-Robots-Tag"))
	}

	// JSON inválido y errores de servicio
	if rec := peticionMerito(h, "POST", Prefijo+"/procesos/"+pid+"/merito/calcular", "admin", "c1", "{mal"); rec.Code != http.StatusBadRequest {
		t.Fatalf("esperaba 400 con JSON inválido, obtuve %d", rec.Code)
	}
	hErr := servidorMeritoPrueba(t, almacenMeritoStub{err: proceso.Conflicto("ERR", "fallo")}, ses)
	rutasErr := []struct {
		m, r, c, csrf string
		b             any
	}{
		{"POST", Prefijo + "/procesos/" + pid + "/merito/calcular", "admin", "c1", map[string]any{"fase": "REMUNERADA"}},
		{"GET", Prefijo + "/procesos/" + pid + "/merito", "admin", "", nil},
		{"POST", Prefijo + "/procesos/" + pid + "/merito/sorteos", "admin", "c1", map[string]any{"fase": "REMUNERADA", "profesion": "MEDICINA", "grupoClave": "G1", "semillaPublica": "SEMILLA-1"}},
		{"POST", Prefijo + "/procesos/" + pid + "/merito/aprobar", "aprob", "c2", map[string]any{"fase": "REMUNERADA", "resolucion": "RD-1"}},
		{"POST", Prefijo + "/procesos/" + pid + "/merito/publicar", "comite", "c3", map[string]any{"fase": "REMUNERADA"}},
		{"GET", Prefijo + "/procesos/" + pid + "/salas", "admin", "", nil},
		{"PUT", Prefijo + "/procesos/" + pid + "/salas", "admin", "c1", map[string]any{"fase": "REMUNERADA", "salas": []any{}}},
		{"POST", Prefijo + "/procesos/" + pid + "/salas/aprobar", "aprob", "c2", map[string]any{"fase": "REMUNERADA", "resolucion": "RD-2"}},
		{"POST", Prefijo + "/procesos/" + pid + "/salas/publicar", "comite", "c3", map[string]any{"fase": "REMUNERADA"}},
		{"GET", Prefijo + "/merito/conductores", "admin", "", nil},
		{"GET", Prefijo + "/procesos/" + pid + "/mi-merito", "post", "", nil},
		{"GET", Prefijo + "/merito/sorteos/" + pid + "/verificar", "", "", nil},
		{"GET", Prefijo + "/publico/procesos/" + pid + "/merito", "", "", nil},
	}
	for _, tc := range rutasErr {
		if rec := peticionMerito(hErr, tc.m, tc.r, tc.c, tc.csrf, tc.b); rec.Code != http.StatusConflict {
			t.Fatalf("%s %s esperaba 409, obtuve %d", tc.m, tc.r, rec.Code)
		}
	}
	// JSON inválido en el resto de POST/PUT
	for _, tc := range []struct{ m, r, c, csrf string }{
		{"POST", Prefijo + "/procesos/" + pid + "/merito/sorteos", "admin", "c1"},
		{"POST", Prefijo + "/procesos/" + pid + "/merito/aprobar", "aprob", "c2"},
		{"POST", Prefijo + "/procesos/" + pid + "/merito/publicar", "comite", "c3"},
		{"PUT", Prefijo + "/procesos/" + pid + "/salas", "admin", "c1"},
		{"POST", Prefijo + "/procesos/" + pid + "/salas/aprobar", "aprob", "c2"},
		{"POST", Prefijo + "/procesos/" + pid + "/salas/publicar", "comite", "c3"},
	} {
		if rec := peticionMerito(h, tc.m, tc.r, tc.c, tc.csrf, "{bad"); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s JSON inválido esperaba 400, obtuve %d", tc.m, tc.r, rec.Code)
		}
	}
}
