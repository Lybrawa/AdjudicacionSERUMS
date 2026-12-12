package casosdeuso

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"

	"serums/backend/internal/catalogo"
)

type destino struct {
	archivos []string
	falla    string
}

func (d *destino) Insertar(_ context.Context, archivo string, _ [][]any) error {
	if archivo == d.falla {
		return errors.New("falla")
	}
	d.archivos = append(d.archivos, archivo)
	return nil
}

func semilla() fstest.MapFS {
	fsys := fstest.MapFS{}
	for _, a := range catalogo.Orden {
		fsys["seed/"+a] = &fstest.MapFile{Data: []byte("h1,h2,h3,h4,h5\na,b,c,d,true\n")}
	}
	return fsys
}

func TestSembrarGuardaEnOrden(t *testing.T) {
	d := &destino{}
	if err := Sembrar(context.Background(), d, semilla()); err != nil || len(d.archivos) != len(catalogo.Orden) {
		t.Fatalf("%v %v", d.archivos, err)
	}
	if err := Sembrar(context.Background(), &destino{falla: catalogo.Grados}, semilla()); err == nil {
		t.Fatal("la falla del destino debía propagarse")
	}
	d = &destino{}
	if err := Sembrar(context.Background(), d, fstest.MapFS{}); err == nil || len(d.archivos) != 0 {
		t.Fatalf("sin semilla no se guarda nada: %v %v", d.archivos, err)
	}
}
