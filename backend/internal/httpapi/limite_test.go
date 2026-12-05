package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

type relojFalso struct{ ahora time.Time }

func (r *relojFalso) Ahora() time.Time { return r.ahora }

func peticionLimite(ip, usuario, ruta string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, ruta, nil)
	r.RemoteAddr = ip + ":40000"
	r.Header.Set("X-Prueba-Usuario", usuario)
	return r
}

func nuevoLimitador(reloj *relojFalso) *Limitador {
	return NuevoLimitador(ConfigLimite{UsuarioRPS: 20, CargasPorMinuto: 5, IPRPS: 30}, reloj.Ahora)
}

func ejecutar(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func esperar429(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("esperaba 429, obtuve %d", rec.Code)
	}
	if codigo := leerCodigo(rec); codigo != "LIMITE_EXCEDIDO" {
		t.Fatalf("esperaba LIMITE_EXCEDIDO, obtuve %q", codigo)
	}
	s, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || s < 1 {
		t.Fatalf("Retry-After debe ser un entero ≥ 1: %q", rec.Header().Get("Retry-After"))
	}
}

// R-25, RNF-19
func TestLimitePorUsuario(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	l := nuevoLimitador(reloj)
	h := l.PorUsuario(usuarioPrueba, func(*http.Request) bool { return false })(ok200)

	for i := 0; i < 20; i++ {
		if rec := ejecutar(h, peticionLimite("10.0.0.1", "admin1", "/api/v1/procesos")); rec.Code != http.StatusOK {
			t.Fatalf("petición %d: esperaba 200, obtuve %d", i+1, rec.Code)
		}
	}
	esperar429(t, ejecutar(h, peticionLimite("10.0.0.1", "admin1", "/api/v1/procesos")))

	// Otro usuario no se ve afectado.
	if rec := ejecutar(h, peticionLimite("10.0.0.1", "admin2", "/api/v1/procesos")); rec.Code != http.StatusOK {
		t.Fatalf("otro usuario: esperaba 200, obtuve %d", rec.Code)
	}
	// Pasado un segundo, el usuario vuelve a tener cupo.
	reloj.ahora = reloj.ahora.Add(time.Second)
	if rec := ejecutar(h, peticionLimite("10.0.0.1", "admin1", "/api/v1/procesos")); rec.Code != http.StatusOK {
		t.Fatalf("tras esperar: esperaba 200, obtuve %d", rec.Code)
	}
}

func TestLimiteDeCargasPorMinuto(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	l := nuevoLimitador(reloj)
	esCarga := func(r *http.Request) bool { return r.URL.Path == "/api/v1/carga" }
	h := l.PorUsuario(usuarioPrueba, esCarga)(ok200)

	for i := 0; i < 5; i++ {
		reloj.ahora = reloj.ahora.Add(100 * time.Millisecond)
		if rec := ejecutar(h, peticionLimite("10.0.0.1", "admin1", "/api/v1/carga")); rec.Code != http.StatusOK {
			t.Fatalf("carga %d: esperaba 200, obtuve %d", i+1, rec.Code)
		}
	}
	rec := ejecutar(h, peticionLimite("10.0.0.1", "admin1", "/api/v1/carga"))
	esperar429(t, rec)
	if s, _ := strconv.Atoi(rec.Header().Get("Retry-After")); s > 12 {
		t.Fatalf("con 5 cargas por minuto, el reintento llega en 12 s como máximo; Retry-After=%d", s)
	}
	// El límite de cargas no consume el general.
	if rec := ejecutar(h, peticionLimite("10.0.0.1", "admin1", "/api/v1/procesos")); rec.Code != http.StatusOK {
		t.Fatalf("petición normal tras agotar cargas: esperaba 200, obtuve %d", rec.Code)
	}
	if rec := ejecutar(h, peticionLimite("10.0.0.1", "admin2", "/api/v1/carga")); rec.Code != http.StatusOK {
		t.Fatalf("otro usuario puede cargar: obtuve %d", rec.Code)
	}
}

func TestLimitePorIPAntesDeAutenticar(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	l := nuevoLimitador(reloj)
	h := l.PorIP(ok200)
	for i := 0; i < 30; i++ {
		if rec := ejecutar(h, peticionLimite("10.0.0.9", "", "/api/v1/auth/login")); rec.Code != http.StatusOK {
			t.Fatalf("petición %d: esperaba 200, obtuve %d", i+1, rec.Code)
		}
	}
	esperar429(t, ejecutar(h, peticionLimite("10.0.0.9", "", "/api/v1/auth/login")))
	if rec := ejecutar(h, peticionLimite("10.0.0.10", "", "/api/v1/auth/login")); rec.Code != http.StatusOK {
		t.Fatalf("otra IP: esperaba 200, obtuve %d", rec.Code)
	}
}

func TestLimitadoresInactivosSeLiberan(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	l := nuevoLimitador(reloj)
	h := l.PorIP(ok200)
	for i := 0; i < 100; i++ {
		ejecutar(h, peticionLimite("10.1.0."+strconv.Itoa(i), "", "/x"))
	}
	if n := l.Cantidad(); n != 100 {
		t.Fatalf("esperaba 100 limitadores, hay %d", n)
	}
	reloj.ahora = reloj.ahora.Add(time.Hour)
	l.Purgar()
	if n := l.Cantidad(); n != 0 {
		t.Fatalf("los limitadores inactivos deben liberarse, quedan %d", n)
	}
}
