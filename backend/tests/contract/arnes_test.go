// Package contract valida cada respuesta de la API contra
// specs/001-proceso-oferta-padron/contracts/api.openapi.yaml (T014).
package contract

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"runtime"
	"serums/backend/internal/composicion"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/httpapi"
	"serums/backend/tests/testutil"
)

const servidorContrato = "http://contrato.prueba/api/v1"

var (
	cargaContrato sync.Once
	enrutador     routers.Router
	errContrato   error
)

func rutaContrato() string {
	_, archivo, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(archivo), "..", "..", "..",
		"specs", "001-proceso-oferta-padron", "contracts", "api.openapi.yaml")
}

func cargarContrato() {
	cargador := openapi3.NewLoader()
	doc, err := cargador.LoadFromFile(rutaContrato())
	if err != nil {
		errContrato = err
		return
	}
	if err = doc.Validate(context.Background()); err != nil {
		errContrato = err
		return
	}
	doc.Servers = openapi3.Servers{{URL: servidorContrato}}
	enrutador, errContrato = gorillamux.NewRouter(doc)
}

// Arnes levanta la API completa sobre una base de prueba y valida contra el contrato cada
// respuesta que pasa por Hacer.
type Arnes struct {
	t       *testing.T
	Base    *testutil.BaseDePrueba
	Manejar http.Handler
}

// NuevoArnes crea la API con una base nueva.
func NuevoArnes(t *testing.T) *Arnes {
	t.Helper()
	cargaContrato.Do(cargarContrato)
	if errContrato != nil {
		t.Fatalf("contrato inválido: %v", errContrato)
	}
	base := testutil.Postgres(t)
	h, err := composicion.NuevoServidor(composicion.Dependencias{
		Pool:      base.API,
		Cifrador:  testutil.Cifrador(t),
		Config:    httpapi.ConfigPrueba(),
		Firmante:  testutil.Firmante(t),
		Publico:   &testutil.DestinoMemoria{},
		Antivirus: &antivirus.Simulado{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &Arnes{t: t, Base: base, Manejar: h}
}

// Sesion crea una sesión para uno de los usuarios de prueba.
func (a *Arnes) Sesion(usuario string) testutil.SesionPrueba {
	return testutil.Sesion(a.t, a.Base.API, usuario)
}

// Peticion construye una petición a una ruta del contrato (sin el prefijo /api/v1).
func (a *Arnes) Peticion(metodo, ruta string, cuerpo []byte, s *testutil.SesionPrueba) *http.Request {
	var r io.Reader
	if cuerpo != nil {
		r = bytes.NewReader(cuerpo)
	}
	req := httptest.NewRequest(metodo, "/api/v1"+ruta, r)
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s != nil {
		s.Preparar(req)
	}
	return req
}

// Hacer ejecuta la petición y falla la prueba si la respuesta no cumple el contrato
// (código de estado declarado, cabeceras y cuerpo según el esquema).
func (a *Arnes) Hacer(req *http.Request) *httptest.ResponseRecorder {
	a.t.Helper()
	var cuerpoPeticion []byte
	if req.Body != nil {
		cuerpoPeticion, _ = io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewReader(cuerpoPeticion))
	}
	rec := httptest.NewRecorder()
	a.Manejar.ServeHTTP(rec, req)
	a.validar(req, cuerpoPeticion, rec)
	return rec
}

func (a *Arnes) validar(req *http.Request, cuerpo []byte, rec *httptest.ResponseRecorder) {
	a.t.Helper()
	copia := req.Clone(context.Background())
	u, _ := url.Parse(servidorContrato)
	copia.URL.Scheme, copia.URL.Host, copia.Host = u.Scheme, u.Host, u.Host
	copia.Body = io.NopCloser(bytes.NewReader(cuerpo))
	ruta, params, err := enrutador.FindRoute(copia)
	if err != nil {
		a.t.Fatalf("%s %s no está en el contrato: %v", req.Method, req.URL.Path, err)
	}
	entrada := &openapi3filter.RequestValidationInput{
		Request: copia, PathParams: params, Route: ruta,
		Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
	}
	err = openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: entrada,
		Status:                 rec.Code,
		Header:                 rec.Header(),
		Body:                   io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
		Options:                &openapi3filter.Options{IncludeResponseStatus: true},
	})
	if err != nil {
		a.t.Fatalf("%s %s → %d no cumple el contrato: %v\ncuerpo: %s",
			req.Method, req.URL.Path, rec.Code, err, rec.Body.String())
	}
}

// TestArnesContrato comprueba que el propio arnés funciona con /me.
func TestArnesContrato(t *testing.T) {
	a := NuevoArnes(t)

	sin := a.Hacer(a.Peticion(http.MethodGet, "/me", nil, nil))
	if sin.Code != http.StatusUnauthorized {
		t.Fatalf("sin sesión: esperaba 401, obtuve %d", sin.Code)
	}

	s := a.Sesion("admin1")
	con := a.Hacer(a.Peticion(http.MethodGet, "/me", nil, &s))
	if con.Code != http.StatusOK {
		t.Fatalf("con sesión: esperaba 200, obtuve %d: %s", con.Code, con.Body.String())
	}
}
