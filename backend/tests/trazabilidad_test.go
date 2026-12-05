// Package tests contiene la prueba de trazabilidad entre las reglas de negocio y las pruebas (T159).
package tests

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// enOtraFuncionalidad son las reglas de la 001 cuya prueba vive en otra funcionalidad, con su motivo.
var enOtraFuncionalidad = map[string]string{
	"RN-011": "003: solo se inscribe quien figura en el padrón aprobado; la inscripción no existe en la 001",
}

var (
	reRegla = regexp.MustCompile(`RN-\d{3}`)
	// reRango reconoce «RN-030 a RN-038»: cada regla del rango cuenta como citada.
	reRango = regexp.MustCompile(`RN-(\d{3}) a RN-(\d{3})`)
)

func raiz(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// reglasDeLaEspecificacion devuelve las reglas RN-xxx definidas en la tabla de spec.md.
func reglasDeLaEspecificacion(t *testing.T, base string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(base, "specs", "001-proceso-oferta-padron", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	vistas := map[string]bool{}
	fila := regexp.MustCompile(`^\|\s*(RN-\d{3})\s*\|`)
	for _, l := range strings.Split(string(b), "\n") {
		if m := fila.FindStringSubmatch(l); m != nil {
			vistas[m[1]] = true
		}
	}
	var out []string
	for r := range vistas {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

func esPrueba(nombre string) bool {
	return strings.HasSuffix(nombre, "_test.go") || strings.HasSuffix(nombre, ".test.ts") || strings.HasSuffix(nombre, ".test.tsx")
}

// reglasCitadas recorre las pruebas del backend y del frontend y devuelve cada regla citada con
// los archivos que la citan.
func reglasCitadas(t *testing.T, base string) map[string][]string {
	t.Helper()
	citadas := map[string][]string{}
	for _, dir := range []string{filepath.Join(base, "backend"), filepath.Join(base, "frontend", "tests")} {
		err := filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			if d.IsDir() || !esPrueba(d.Name()) || d.Name() == "trazabilidad_test.go" {
				return nil
			}
			b, err := os.ReadFile(ruta)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(base, ruta)
			texto := string(b)
			for _, r := range reRegla.FindAllString(texto, -1) {
				citadas[r] = append(citadas[r], rel)
			}
			for _, m := range reRango.FindAllStringSubmatch(texto, -1) {
				desde, _ := strconv.Atoi(m[1])
				hasta, _ := strconv.Atoi(m[2])
				for n := desde; n <= hasta; n++ {
					r := fmt.Sprintf("RN-%03d", n)
					citadas[r] = append(citadas[r], rel)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return citadas
}

// T159, principio VI: cada regla de negocio de la 001 tiene al menos una prueba que la cita.
func TestTrazabilidadReglasConPrueba(t *testing.T) {
	base := raiz(t)
	reglas := reglasDeLaEspecificacion(t, base)
	if len(reglas) < 58 {
		t.Fatalf("la especificación debe definir RN-001 a RN-058; se leyeron %d", len(reglas))
	}
	citadas := reglasCitadas(t, base)
	var sinPrueba, listaVieja []string
	for _, r := range reglas {
		_, fuera := enOtraFuncionalidad[r]
		switch {
		case len(citadas[r]) == 0 && !fuera:
			sinPrueba = append(sinPrueba, r)
		case len(citadas[r]) > 0 && fuera:
			listaVieja = append(listaVieja, r)
		}
	}
	if len(sinPrueba) > 0 {
		t.Errorf("reglas sin ninguna prueba que las cite (%d): %s", len(sinPrueba), strings.Join(sinPrueba, ", "))
	}
	if len(listaVieja) > 0 {
		t.Errorf("reglas marcadas como de otra funcionalidad que ya tienen prueba en la 001; quítelas de la lista: %s",
			strings.Join(listaVieja, ", "))
	}
	t.Logf("%d reglas; %d con prueba en la 001; %d en otra funcionalidad", len(reglas), len(reglas)-len(sinPrueba)-len(enOtraFuncionalidad), len(enOtraFuncionalidad))
}
