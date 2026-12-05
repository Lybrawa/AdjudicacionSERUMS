package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type almacenMemoria struct {
	mu    sync.Mutex
	datos map[string]RespuestaGuardada
}

func (a *almacenMemoria) Buscar(_ context.Context, clave, usuario string) (*RespuestaGuardada, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if r, ok := a.datos[clave+"|"+usuario]; ok {
		return &r, nil
	}
	return nil, nil
}

func (a *almacenMemoria) Guardar(_ context.Context, clave, usuario string, r RespuestaGuardada) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.datos[clave+"|"+usuario] = r
	return nil
}

func peticionIdem(metodo, ruta, clave, usuario string) *http.Request {
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(`{}`))
	r.Header.Set("Idempotency-Key", clave)
	r.Header.Set("X-Prueba-Usuario", usuario)
	return r
}

func usuarioPrueba(r *http.Request) string { return r.Header.Get("X-Prueba-Usuario") }

// R-09
func TestIdempotencia(t *testing.T) {
	var ejecuciones atomic.Int32
	accion := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := ejecuciones.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"n":` + string(rune('0'+n)) + `}`))
	})
	h := Idempotencia(&almacenMemoria{datos: map[string]RespuestaGuardada{}}, usuarioPrueba)(accion)

	clave := "6f1c1b7e-0000-4000-8000-000000000001"
	r1 := httptest.NewRecorder()
	h.ServeHTTP(r1, peticionIdem(http.MethodPost, "/api/v1/procesos", clave, "admin1"))
	r2 := httptest.NewRecorder()
	h.ServeHTTP(r2, peticionIdem(http.MethodPost, "/api/v1/procesos", clave, "admin1"))

	if ejecuciones.Load() != 1 {
		t.Fatalf("la acción debe ejecutarse una sola vez, se ejecutó %d", ejecuciones.Load())
	}
	if r2.Code != http.StatusCreated || r2.Body.String() != r1.Body.String() {
		t.Fatalf("la repetición debe devolver la misma respuesta: %d %q vs %d %q", r2.Code, r2.Body, r1.Code, r1.Body)
	}
	if r2.Header().Get("Content-Type") != "application/json" {
		t.Fatal("la repetición debe conservar las cabeceras")
	}

	// Otro usuario con la misma clave es otra operación independiente.
	r3 := httptest.NewRecorder()
	h.ServeHTTP(r3, peticionIdem(http.MethodPost, "/api/v1/procesos", clave, "admin2"))
	if ejecuciones.Load() != 2 {
		t.Fatal("la misma clave de otro usuario no debe reutilizar la respuesta")
	}

	// La misma clave en otra operación del mismo usuario → 422.
	r4 := httptest.NewRecorder()
	h.ServeHTTP(r4, peticionIdem(http.MethodPost, "/api/v1/procesos/x/oferta/cargas", clave, "admin1"))
	if r4.Code != http.StatusUnprocessableEntity {
		t.Fatalf("otra operación con la misma clave: esperaba 422, obtuve %d", r4.Code)
	}
	if ejecuciones.Load() != 2 {
		t.Fatal("no debe ejecutarse la otra operación")
	}

	// Sin cabecera se ejecuta normalmente.
	r5 := httptest.NewRecorder()
	sin := httptest.NewRequest(http.MethodPost, "/api/v1/procesos", nil)
	sin.Header.Set("X-Prueba-Usuario", "admin1")
	h.ServeHTTP(r5, sin)
	if ejecuciones.Load() != 3 {
		t.Fatal("sin Idempotency-Key la acción se ejecuta")
	}
}

func TestIdempotenciaNoGuardaErroresDelServidor(t *testing.T) {
	var ejecuciones atomic.Int32
	accion := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ejecuciones.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	h := Idempotencia(&almacenMemoria{datos: map[string]RespuestaGuardada{}}, usuarioPrueba)(accion)
	for i := 0; i < 2; i++ {
		h.ServeHTTP(httptest.NewRecorder(), peticionIdem(http.MethodPost, "/api/v1/procesos", "k", "admin1"))
	}
	if ejecuciones.Load() != 2 {
		t.Fatal("un error 5xx no debe guardarse: el reintento vuelve a ejecutar")
	}
}

// almacenRoto falla al buscar o al guardar.
type almacenRoto struct{ buscar, guardar error }

func (a almacenRoto) Buscar(context.Context, string, string) (*RespuestaGuardada, error) {
	return nil, a.buscar
}
func (a almacenRoto) Guardar(context.Context, string, string, RespuestaGuardada) error {
	return a.guardar
}

func TestIdempotenciaCasosLimite(t *testing.T) {
	var ejecuciones atomic.Int32
	// La acción escribe sin WriteHeader: el estado registrado es 200.
	accion := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ejecuciones.Add(1)
		_, _ = w.Write([]byte("ok"))
	})

	r := httptest.NewRecorder()
	Idempotencia(&almacenMemoria{datos: map[string]RespuestaGuardada{}}, usuarioPrueba)(accion).
		ServeHTTP(r, peticionIdem(http.MethodPost, "/x", strings.Repeat("k", 101), "admin1"))
	if r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "IDEMPOTENCIA_INVALIDA") {
		t.Fatalf("clave larga: %d %s", r.Code, r.Body)
	}

	r = httptest.NewRecorder()
	Idempotencia(almacenRoto{buscar: errors.New("base caída")}, usuarioPrueba)(accion).
		ServeHTTP(r, peticionIdem(http.MethodPost, "/x", "k", "admin1"))
	if r.Code != http.StatusInternalServerError || ejecuciones.Load() != 0 {
		t.Fatalf("búsqueda fallida: %d, ejecuciones %d", r.Code, ejecuciones.Load())
	}

	// Si no se puede guardar, la operación ya se hizo: se responde igual y solo se registra.
	r = httptest.NewRecorder()
	Idempotencia(almacenRoto{guardar: errors.New("base caída")}, usuarioPrueba)(accion).
		ServeHTTP(r, peticionIdem(http.MethodPut, "/x", "k", "admin1"))
	if r.Code != http.StatusOK || r.Body.String() != "ok" || ejecuciones.Load() != 1 {
		t.Fatalf("guardado fallido: %d %s", r.Code, r.Body)
	}
}
