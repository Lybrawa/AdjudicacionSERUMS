package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"serums/backend/internal/acceso"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/adjudicacion"
	adjcu "serums/backend/internal/adjudicacion/casosdeuso"
	"serums/backend/internal/proceso"
)

type almacenAdjStub struct{ err error }

func (a almacenAdjStub) ObtenerEstado(context.Context, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "ABIERTA"}, a.err
}
func (a almacenAdjStub) EventosDesde(context.Context, string, int64) ([]adjudicacion.EventoBitacora, error) {
	if a.err != nil {
		return nil, a.err
	}
	return []adjudicacion.EventoBitacora{{ID: 1, Tipo: "SALA_ABIERTA", Payload: json.RawMessage(`{"ok":true}`)}}, nil
}
func (a almacenAdjStub) Abrir(context.Context, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "ABIERTA"}, a.err
}
func (a almacenAdjStub) Pausar(context.Context, string, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "PAUSADA"}, a.err
}
func (a almacenAdjStub) Reanudar(context.Context, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "ABIERTA"}, a.err
}
func (a almacenAdjStub) Llamar(context.Context, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{TurnoActual: 1}, a.err
}
func (a almacenAdjStub) AmpliarTiempo(context.Context, string, int, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "ABIERTA"}, a.err
}
func (a almacenAdjStub) DeclararAusente(context.Context, string, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "ABIERTA"}, a.err
}
func (a almacenAdjStub) Adjudicar(context.Context, string, string, string, string, bool, string) (adjcu.ConstanciaAdjudicacion, error) {
	return adjcu.ConstanciaAdjudicacion{Estado: "VIGENTE"}, a.err
}
func (a almacenAdjStub) Desistir(context.Context, string, string, bool, string) (adjcu.SnapshotSala, error) {
	return adjcu.SnapshotSala{Estado: "ABIERTA"}, a.err
}
func (a almacenAdjStub) Cerrar(context.Context, string, string) (adjcu.ActaSalaVista, error) {
	return adjcu.ActaSalaVista{CadenaValida: true}, a.err
}
func (a almacenAdjStub) ObtenerActa(context.Context, string) (adjcu.ActaSalaVista, error) {
	return adjcu.ActaSalaVista{CadenaValida: true}, a.err
}
func (a almacenAdjStub) AnularAdjudicacion(context.Context, string, string, string, string) (adjcu.ControlPosteriorResultado, error) {
	return adjcu.ControlPosteriorResultado{EstadoAdjudicacion: "NULA"}, a.err
}
func (a almacenAdjStub) RegistrarIncidencia(context.Context, string, string, string, string, string) (adjcu.ControlPosteriorResultado, error) {
	return adjcu.ControlPosteriorResultado{ProcesosInhabilitacion: 3}, a.err
}

func servidorAdjPrueba(t *testing.T, alm adjcu.Almacen, hub *adjudicacion.HubSSE, ses sesionesMock) http.Handler {
	t.Helper()
	h, err := NuevoServidor(Dependencias{
		Config:    ConfigPrueba(),
		Servicios: Servicios{Sesiones: ses, Idempotencia: idemMock{}},
		Extensiones: []func(*Servidor){
			func(s *Servidor) {
				RegistrarAdjudicacion(s, adjcu.Servicio{Almacen: alm, Hub: hub})
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSalaAdjudicacionRutasYSSE(t *testing.T) {
	ses := sesionesMock{
		"cond":   {Usuario: "conductor1", Roles: []string{acceso.RolConductorSala}, CSRF: "c1"},
		"post":   {Usuario: "post1", Roles: []string{acceso.RolPostulante}, CSRF: "c2"},
		"reg":    {Usuario: "reg1", Roles: []string{acceso.RolRegistrador}, CSRF: "c3"},
		"comite": {Usuario: "comite1", Roles: []string{acceso.RolComiteCentral}, CSRF: "c4"},
		"coord":  {Usuario: "coord1", Roles: []string{acceso.RolCoordinadorRegional}, CSRF: "c5"},
	}
	h := servidorAdjPrueba(t, almacenAdjStub{}, nil, ses)
	sid := "11111111-1111-1111-1111-111111111111"

	for _, tc := range []struct {
		m, r, c, csrf string
		b             any
	}{
		{"GET", Prefijo + "/salas/" + sid + "/estado", "post", "", nil},
		{"GET", Prefijo + "/salas/" + sid + "/eventos", "post", "", nil},
		{"POST", Prefijo + "/salas/" + sid + "/abrir", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/pausar", "cond", "c1", map[string]any{"motivo": "Falla de audio"}},
		{"POST", Prefijo + "/salas/" + sid + "/reanudar", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/llamar", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/ampliar-tiempo", "cond", "c1", map[string]any{"segundos": 30, "motivo": "Accesibilidad"}},
		{"POST", Prefijo + "/salas/" + sid + "/ausente", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/desistir", "reg", "c3", map[string]any{"motivoContingencia": "Postulante sin internet"}},
		{"POST", Prefijo + "/salas/" + sid + "/cerrar", "cond", "c1", nil},
		{"GET", Prefijo + "/salas/" + sid + "/acta", "cond", "", nil},
		{"POST", Prefijo + "/adjudicaciones/" + sid + "/anular", "comite", "c4", map[string]any{"resolucion": "RD-99", "motivo": "Falsedad documental"}},
		{"POST", Prefijo + "/adjudicaciones/" + sid + "/incidencia", "coord", "c5", map[string]any{"tipo": "ABANDONO", "resolucion": "OF-99", "motivo": "No se presentó"}},
	} {
		rec := peticionMerito(h, tc.m, tc.r, tc.c, tc.csrf, tc.b)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s = %d %s", tc.m, tc.r, rec.Code, rec.Body.String())
		}
	}

	// Adjudicar con Idempotency-Key
	reqAdj := httptest.NewRequest("POST", Prefijo+"/salas/"+sid+"/adjudicar", strings.NewReader(`{"cupoId":"`+sid+`"}`))
	reqAdj.AddCookie(&http.Cookie{Name: accesoweb.NombreCookie, Value: "post"})
	reqAdj.Header.Set("X-CSRF-Token", "c2")
	reqAdj.Header.Set("Idempotency-Key", "idem-1")
	recAdj := httptest.NewRecorder()
	h.ServeHTTP(recAdj, reqAdj)
	if recAdj.Code != http.StatusOK {
		t.Fatalf("adjudicar=%d %s", recAdj.Code, recAdj.Body.String())
	}

	// Público con X-Robots-Tag: noindex, nofollow
	recPub := peticionMerito(h, "GET", Prefijo+"/publico/salas/"+sid+"/estado", "", "", nil)
	if recPub.Code != http.StatusOK || recPub.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Fatalf("publico=%d robots=%q", recPub.Code, recPub.Header().Get("X-Robots-Tag"))
	}

	// Errores JSON y errores de servicio
	hErr := servidorAdjPrueba(t, almacenAdjStub{err: proceso.Conflicto("ERR", "fallo")}, nil, ses)
	for _, tc := range []struct {
		m, r, c, csrf string
		b             any
	}{
		{"GET", Prefijo + "/salas/" + sid + "/estado", "post", "", nil},
		{"GET", Prefijo + "/salas/" + sid + "/eventos", "post", "", nil},
		{"POST", Prefijo + "/salas/" + sid + "/abrir", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/pausar", "cond", "c1", map[string]any{"motivo": "Falla de audio"}},
		{"POST", Prefijo + "/salas/" + sid + "/reanudar", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/llamar", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/ampliar-tiempo", "cond", "c1", map[string]any{"segundos": 30, "motivo": "Accesibilidad"}},
		{"POST", Prefijo + "/salas/" + sid + "/ausente", "cond", "c1", nil},
		{"POST", Prefijo + "/salas/" + sid + "/desistir", "post", "c2", nil},
		{"POST", Prefijo + "/salas/" + sid + "/cerrar", "cond", "c1", nil},
		{"GET", Prefijo + "/salas/" + sid + "/acta", "cond", "", nil},
		{"POST", Prefijo + "/adjudicaciones/" + sid + "/anular", "comite", "c4", map[string]any{"resolucion": "RD-99", "motivo": "Falsedad documental"}},
		{"POST", Prefijo + "/adjudicaciones/" + sid + "/incidencia", "coord", "c5", map[string]any{"tipo": "ABANDONO", "resolucion": "OF-99", "motivo": "No se presentó"}},
		{"GET", Prefijo + "/publico/salas/" + sid + "/estado", "", "", nil},
	} {
		if rec := peticionMerito(hErr, tc.m, tc.r, tc.c, tc.csrf, tc.b); rec.Code != http.StatusConflict {
			t.Fatalf("err %s %s esperaba 409, obtuve %d", tc.m, tc.r, rec.Code)
		}
	}
	for _, tc := range []struct{ m, r, c, csrf string }{
		{"POST", Prefijo + "/salas/" + sid + "/pausar", "cond", "c1"},
		{"POST", Prefijo + "/salas/" + sid + "/ampliar-tiempo", "cond", "c1"},
		{"POST", Prefijo + "/salas/" + sid + "/adjudicar", "post", "c2"},
		{"POST", Prefijo + "/adjudicaciones/" + sid + "/anular", "comite", "c4"},
		{"POST", Prefijo + "/adjudicaciones/" + sid + "/incidencia", "coord", "c5"},
	} {
		if rec := peticionMerito(h, tc.m, tc.r, tc.c, tc.csrf, "{bad"); rec.Code != http.StatusBadRequest {
			t.Fatalf("badjson %s %s = %d", tc.m, tc.r, rec.Code)
		}
	}
}
