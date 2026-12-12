package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serums/backend/internal/proceso"
)

func TestEntradaDeSinSesionEsAnonima(t *testing.T) {
	e := EntradaDe(httptest.NewRequest(http.MethodGet, "/", nil), "ver", "proceso", "p1")
	if e.Usuario != "anonimo" || e.Rol != "-" || e.ElementoID != "p1" {
		t.Fatalf("entrada: %+v", e)
	}
}

func TestLeerJSON(t *testing.T) {
	var v struct{ A int }
	if err := LeerJSON(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"A":1}`)), &v); err != nil || v.A != 1 {
		t.Fatalf("JSON válido: %v", err)
	}
	for _, cuerpo := range []string{`{`, `{"B":1}`, `[]`} {
		err := LeerJSON(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(cuerpo)), &v)
		if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "DATOS_INVALIDOS" {
			t.Errorf("%s: %v", cuerpo, err)
		}
	}
	// Un cuerpo que supera el límite no es un error de forma: se propaga para responder 413.
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"A":123456789}`))
	req.Body = http.MaxBytesReader(httptest.NewRecorder(), req.Body, 3)
	err := LeerJSON(req, &v)
	var mb *http.MaxBytesError
	if !errors.As(err, &mb) {
		t.Fatalf("cuerpo grande: %v", err)
	}
	rec := httptest.NewRecorder()
	ResponderError(rec, req, nil, err, EntradaDe(req, "x", "x", "x"))
	if rec.Code != http.StatusRequestEntityTooLarge || leerCodigo(rec) != "CUERPO_DEMASIADO_GRANDE" {
		t.Fatalf("413: %d %s", rec.Code, rec.Body)
	}
	// Un error técnico responde 500 sin detalles internos.
	rec = httptest.NewRecorder()
	ResponderError(rec, req, nil, errors.New("detalle interno"), EntradaDe(req, "x", "x", "x"))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "detalle interno") {
		t.Fatalf("500: %d %s", rec.Code, rec.Body)
	}
}

func TestLimitadorCasosLimite(t *testing.T) {
	// Sin reloj usa la hora del sistema.
	if NuevoLimitador(ConfigLimite{IPRPS: 1}, nil).ahora == nil {
		t.Fatal("reloj por defecto")
	}
	reloj := &relojFalso{ahora: time.Unix(1_700_000_000, 0)}
	l := nuevoLimitador(reloj)
	// Sin usuario (petición anónima) no se limita por usuario.
	h := l.PorUsuario(func(*http.Request) string { return "" }, func(*http.Request) bool { return false })(ok200)
	for i := 0; i < 50; i++ {
		if rec := ejecutar(h, peticionLimite("10.0.0.1", "", "/x")); rec.Code != http.StatusOK {
			t.Fatalf("anónimo limitado: %d", rec.Code)
		}
	}
	// Cada 10 000 usos se purgan los limitadores inactivos.
	l.permitir("viejo", 1, 1)
	reloj.ahora = reloj.ahora.Add(time.Hour)
	for i := 0; i < 10000; i++ {
		l.permitir("activo", 1e9, 1)
	}
	if l.Cantidad() != 1 {
		t.Fatalf("limitadores tras la purga automática: %d", l.Cantidad())
	}
}

func TestStatusDeCadaTipoDeRechazo(t *testing.T) {
	casos := map[proceso.Tipo]int{
		proceso.TipoConflicto: http.StatusConflict, proceso.TipoNoEncontrado: http.StatusNotFound,
		proceso.TipoProhibido: http.StatusForbidden, proceso.TipoInvalido: http.StatusUnprocessableEntity,
		proceso.TipoPeticion: http.StatusBadRequest, proceso.TipoPrecondicion: http.StatusPreconditionFailed,
		proceso.TipoMuyGrande: http.StatusRequestEntityTooLarge,
	}
	for tipo, status := range casos {
		if got := StatusDe(tipo); got != status {
			t.Errorf("tipo %d: %d, se esperaba %d", tipo, got, status)
		}
	}
}
