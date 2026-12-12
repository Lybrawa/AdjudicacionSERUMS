package tests

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulo = "serums/backend/internal/"

// infraestructura son las carpetas de internal/ que no son módulos de negocio: la plataforma
// (base, cifrado, configuración), la API HTTP, la raíz de composición, el cliente del antivirus y
// el generador de datos sintéticos. Todas las demás son módulos y siguen Clean Architecture
// (ADR 0001): una carpeta nueva queda cubierta por esta prueba sin tocarla.
var infraestructura = map[string]bool{
	"plataforma": true, "httpapi": true, "composicion": true, "antivirus": true, "gendatos": true,
}

// modulos devuelve los módulos de negocio de internal/.
func modulos(t *testing.T) []string {
	t.Helper()
	entradas, err := os.ReadDir(filepath.Join(raiz(t), "backend", "internal"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entradas {
		if e.IsDir() && !infraestructura[e.Name()] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// prohibida dice si una importación directa no puede aparecer en las entidades ni en los casos de
// uso: la base de datos, HTTP, la plataforma y cualquier adaptador.
func prohibida(imp string) bool {
	return imp == "net/http" || prohibidaTransitiva(imp)
}

// prohibidaTransitiva dice si un paquete no puede alcanzarse ni siquiera indirectamente. net/http
// solo se prohíbe directo: algunas bibliotecas de terceros (excelize) lo usan por dentro.
func prohibidaTransitiva(imp string) bool {
	switch {
	case strings.HasPrefix(imp, "github.com/jackc/pgx"),
		imp == modulo+"plataforma",
		imp == modulo+"httpapi",
		imp == modulo+"composicion",
		strings.HasPrefix(imp, modulo) && strings.HasSuffix(imp, "/postgres"),
		strings.HasPrefix(imp, modulo) && strings.HasSuffix(imp, "/sitio"),
		strings.HasPrefix(imp, modulo) && strings.HasSuffix(imp, "/web"):
		return true
	}
	return false
}

// importaciones devuelve las importaciones de los archivos .go (sin pruebas) de dir, por archivo.
func importaciones(t *testing.T, dir string) map[string][]string {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		ruta := filepath.Join(dir, e.Name())
		f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			v, _ := strconv.Unquote(imp.Path.Value)
			out[e.Name()] = append(out[e.Name()], v)
		}
	}
	return out
}

// dependencias devuelve, por paquete, todas sus dependencias transitivas (sin pruebas).
func dependencias(t *testing.T, paquetes ...string) map[string][]string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list", "-f", "{{.ImportPath}} {{join .Deps \" \"}}"}, paquetes...)...)
	cmd.Dir = filepath.Join(raiz(t), "backend")
	salida, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	out := map[string][]string{}
	for _, linea := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		campos := strings.Fields(linea)
		out[campos[0]] = campos[1:]
	}
	return out
}

// ADR 0001: regla de dependencias de Clean Architecture en todos los módulos. Las entidades
// (internal/<modulo>) y los casos de uso (internal/<modulo>/casosdeuso) solo importan hacia
// adentro; las entidades tampoco importan sus casos de uso; cada módulo tiene su adaptador postgres.
func TestReglaDeDependencias(t *testing.T) {
	internal := filepath.Join(raiz(t), "backend", "internal")
	ms := modulos(t)
	if len(ms) < 10 {
		t.Fatalf("se esperaban al menos 10 módulos, hay %v", ms)
	}
	var anillos []string
	for _, m := range ms {
		dirs := map[string]string{
			"entidades":    filepath.Join(internal, m),
			"casos de uso": filepath.Join(internal, m, "casosdeuso"),
		}
		for anillo, dir := range dirs {
			// Un módulo sin casos de uso propios (acceso: solo reglas y adaptadores) no tiene la carpeta.
			if _, err := os.Stat(dir); err != nil && anillo == "casos de uso" {
				continue
			}
			paquete := modulo + m
			if anillo == "casos de uso" {
				paquete += "/casosdeuso"
			}
			anillos = append(anillos, paquete)
			for archivo, imps := range importaciones(t, dir) {
				for _, imp := range imps {
					if prohibida(imp) {
						t.Errorf("%s/%s (%s) importa %s", m, archivo, anillo, imp)
					}
					if anillo == "entidades" && strings.HasPrefix(imp, modulo+m+"/") {
						t.Errorf("%s/%s (entidades) importa un anillo exterior: %s", m, archivo, imp)
					}
				}
			}
		}
		if _, err := os.Stat(filepath.Join(internal, m, "postgres")); err != nil {
			t.Errorf("%s no tiene adaptador postgres: %v", m, err)
		}
	}
	// Tampoco por el camino largo: ninguna dependencia transitiva de un anillo interior es la base,
	// la plataforma, la API o un adaptador.
	for paquete, deps := range dependencias(t, anillos...) {
		for _, d := range deps {
			if prohibidaTransitiva(d) {
				t.Errorf("%s depende (transitivamente) de %s", paquete, d)
			}
		}
	}
}

// T196: los controladores de httpapi solo llaman casos de uso. httpapi no importa la base, la
// plataforma ni ningún adaptador de datos, ni directa ni transitivamente (acceso/web, el adaptador
// HTTP de la sesión, sí); la raíz de composición (internal/composicion) une cada caso de uso con su
// adaptador.
func TestHTTPAPISinBaseDeDatos(t *testing.T) {
	permitida := func(imp string) bool { return strings.HasSuffix(imp, "/web") }
	dir := filepath.Join(raiz(t), "backend", "internal", "httpapi")
	for archivo, imps := range importaciones(t, dir) {
		for _, imp := range imps {
			if prohibidaTransitiva(imp) && !permitida(imp) {
				t.Errorf("httpapi/%s importa %s", archivo, imp)
			}
		}
	}
	for paquete, deps := range dependencias(t, modulo+"httpapi") {
		for _, d := range deps {
			if prohibidaTransitiva(d) && !permitida(d) {
				t.Errorf("%s depende (transitivamente) de %s", paquete, d)
			}
		}
	}
}

func TestProhibida(t *testing.T) {
	for imp, quiero := range map[string]bool{
		"github.com/jackc/pgx/v5": true, "net/http": true, modulo + "plataforma": true,
		modulo + "httpapi": true, modulo + "oferta/postgres": true, modulo + "composicion": true,
		modulo + "publicacion/sitio": true, modulo + "acceso/web": true,
		"context": false, modulo + "carga": false, modulo + "carga/casosdeuso": false,
	} {
		if prohibida(imp) != quiero {
			t.Errorf("prohibida(%q) = %v", imp, !quiero)
		}
	}
	if prohibidaTransitiva("net/http") {
		t.Error("net/http solo se prohíbe directo")
	}
}
