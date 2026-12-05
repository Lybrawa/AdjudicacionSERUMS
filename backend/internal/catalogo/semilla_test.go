package catalogo

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLeerCSVRechazaArchivosInvalidos(t *testing.T) {
	fsys := fstest.MapFS{
		"seed/vacio.csv": {Data: []byte("codigo\n")},
		"seed/roto.csv":  {Data: []byte("a,b\n\"sin cerrar\n")},
		"seed/bien.csv":  {Data: []byte("codigo\nX\n")},
	}
	if filas, err := leerCSV(fsys, "bien.csv"); err != nil || len(filas) != 1 || filas[0][0] != "X" {
		t.Fatalf("válido: %v %v", filas, err)
	}
	for nombre, mensaje := range map[string]string{"vacio.csv": "vacío", "roto.csv": "roto.csv", "falta.csv": "falta.csv"} {
		if _, err := leerCSV(fsys, nombre); err == nil || !strings.Contains(err.Error(), mensaje) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	// Sin los CSV de semilla, Sembrar falla antes de tocar la base.
	if err := Sembrar(context.Background(), nil, fstest.MapFS{}); err == nil {
		t.Fatal("sin semilla debía fallar")
	}
}
