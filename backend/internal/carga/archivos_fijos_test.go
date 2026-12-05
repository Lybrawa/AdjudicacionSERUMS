package carga

import (
	"os"
	"path/filepath"
	"testing"
)

var columnasPadron = []string{"proceso", "tipo_documento", "numero_documento", "apellido_paterno",
	"apellido_materno", "nombres", "profesion", "nota", "nacio_en_extranjero"}

func leerFijo(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Archivos fijos de backend/testdata (T050).
func TestArchivosFijos(t *testing.T) {
	casos := map[string]string{
		"no_es_excel.xlsx":         "FORMATO_INVALIDO",
		"bomba.xlsx":               "FORMATO_INVALIDO",
		"vacio.csv":                "ARCHIVO_VACIO",
		"padron_columna_extra.csv": "COLUMNAS_INCORRECTAS",
	}
	for nombre, esperado := range casos {
		_, e := Leer(nombre, leerFijo(t, nombre), columnasPadron)
		if codigoDe(e) != esperado {
			t.Errorf("%s: esperaba %s, obtuve %q", nombre, esperado, codigoDe(e))
		}
	}
}
