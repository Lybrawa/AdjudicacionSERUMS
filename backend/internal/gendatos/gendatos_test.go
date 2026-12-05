package gendatos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	esquema "serums/backend/db"
)

// T013: con pocas filas el generador escribe los archivos y lo esperado; el proceso por defecto es
// 2026-II y la misma semilla da el mismo resultado.
func TestGenerarPequeno(t *testing.T) {
	dir := t.TempDir()
	esp, err := Generar(Opciones{Semilla: 7, Oferta: 20, ErroresOferta: 3, Padron: 30, ErroresPadron: 3, Salida: dir}, esquema.Semillas)
	if err != nil {
		t.Fatal(err)
	}
	if esp.Proceso != "2026-II" || esp.Oferta.Filas != 20 {
		t.Fatalf("esperado: %+v", esp.Oferta)
	}
	for _, a := range esp.Archivos {
		if _, err := os.Stat(filepath.Join(dir, a)); err != nil {
			t.Errorf("falta %s: %v", a, err)
		}
	}
	otra, err := Generar(Opciones{Semilla: 7, Oferta: 20, ErroresOferta: 3, Padron: 30, ErroresPadron: 3, Salida: t.TempDir()}, esquema.Semillas)
	if err != nil || otra.Oferta.Total != esp.Oferta.Total {
		t.Fatalf("misma semilla, mismo total: %v", err)
	}
}

func TestGenerarErrores(t *testing.T) {
	archivo := filepath.Join(t.TempDir(), "archivo")
	if err := os.WriteFile(archivo, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Generar(Opciones{Salida: archivo + "/sub"}, esquema.Semillas); err == nil {
		t.Error("salida imposible debía fallar")
	}
	ubigeo := []byte("codigo,departamento,provincia,distrito\n050101,AYACUCHO,HUAMANGA,AYACUCHO\n")
	casos := map[string]fstest.MapFS{
		"sin ubigeo":           {},
		"ubigeo roto":          {"seed/ubigeo.csv": {Data: []byte("a,b\n\"x\n")}},
		"sin establecimientos": {"seed/ubigeo.csv": {Data: ubigeo}},
	}
	for nombre, fsys := range casos {
		if _, err := Generar(Opciones{Salida: t.TempDir()}, fsys); err == nil {
			t.Errorf("%s debía fallar", nombre)
		}
	}
	// Más plazas que combinaciones posibles en el catálogo.
	unEst := fstest.MapFS{
		"seed/ubigeo.csv":           {Data: ubigeo},
		"seed/establecimientos.csv": {Data: []byte("codigo,nombre,ubigeo,institucion\n000001,Posta,050101,MINSA\n")},
	}
	if _, err := Generar(Opciones{Oferta: 1000, Salida: t.TempDir()}, unEst); err == nil || !strings.Contains(err.Error(), "como máximo") {
		t.Errorf("demasiadas plazas: %v", err)
	}
	// No se puede crear el archivo de salida.
	if err := escribirCSV(filepath.Join(archivo, "x.csv"), []string{"a"}, nil); err == nil {
		t.Error("CSV en ruta imposible")
	}
	if err := escribirXLSX(filepath.Join(archivo, "x.xlsx"), []string{"a"}, [][]string{{"1"}}); err == nil {
		t.Error("XLSX en ruta imposible")
	}
}
