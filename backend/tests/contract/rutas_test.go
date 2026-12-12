package contract

import (
	"regexp"
	"serums/backend/internal/composicion"
	"sort"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/httpapi"
	"serums/backend/tests/testutil"
)

var parametro = regexp.MustCompile(`\{[^}]+\}`)

// normalizar quita el nombre de los parámetros de ruta: el contrato y el servidor pueden llamarlos distinto.
func normalizar(ruta string) string { return parametro.ReplaceAllString(ruta, "{}") }

// T160: cada ruta y método del contrato tiene un manejador registrado, y ninguna ruta registrada
// falta en el contrato.
func TestRutasCoincidenConElContrato(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile(rutaContrato())
	if err != nil {
		t.Fatal(err)
	}
	contrato := map[string]bool{}
	for camino, item := range doc.Paths.Map() {
		for metodo := range item.Operations() {
			contrato[metodo+" "+normalizar(camino)] = true
		}
	}

	var srv *httpapi.Servidor
	base := testutil.Postgres(t)
	if _, err := composicion.NuevoServidor(composicion.Dependencias{
		Pool: base.API, Cifrador: testutil.Cifrador(t), Config: httpapi.ConfigPrueba(),
		Firmante: testutil.Firmante(t), Publico: &testutil.DestinoMemoria{}, Antivirus: &antivirus.Simulado{},
		Extensiones: []func(*httpapi.Servidor){func(s *httpapi.Servidor) { srv = s }},
	}); err != nil {
		t.Fatal(err)
	}
	// Sin proveedor OIDC no se registran las rutas del inicio de sesión; se cuentan igual.
	registradas := map[string]bool{}
	for _, r := range append(srv.Rutas(), accesoweb.RutasBFF...) {
		registradas[normalizar(r)] = true
	}

	var faltan, sobran []string
	for r := range contrato {
		if !registradas[r] {
			faltan = append(faltan, r)
		}
	}
	for r := range registradas {
		if !contrato[r] {
			sobran = append(sobran, r)
		}
	}
	sort.Strings(faltan)
	sort.Strings(sobran)
	if len(faltan) > 0 {
		t.Errorf("rutas del contrato sin manejador:\n  %s", strings.Join(faltan, "\n  "))
	}
	if len(sobran) > 0 {
		t.Errorf("rutas registradas que no están en el contrato:\n  %s", strings.Join(sobran, "\n  "))
	}
	t.Logf("%d rutas en el contrato, %d registradas", len(contrato), len(registradas))
	if len(contrato) == 0 {
		t.Fatal("el contrato no tiene rutas")
	}
}
