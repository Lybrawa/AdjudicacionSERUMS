package catalogo

import (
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
	if filas, err := LeerCSV(fsys, "bien.csv"); err != nil || len(filas) != 1 || filas[0][0] != "X" {
		t.Fatalf("válido: %v %v", filas, err)
	}
	for nombre, mensaje := range map[string]string{"vacio.csv": "vacío", "roto.csv": "roto.csv", "falta.csv": "falta.csv"} {
		if _, err := LeerCSV(fsys, nombre); err == nil || !strings.Contains(err.Error(), mensaje) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if _, err := Leer(fstest.MapFS{}); err == nil {
		t.Fatal("sin semilla debía fallar")
	}
}

// Cada archivo arma sus filas con las columnas normalizadas (RN-020).
func TestLeerArmaLasFilas(t *testing.T) {
	fsys := fstest.MapFS{
		"seed/" + Instituciones:    {Data: []byte("id,nombre,tipo\n1,Hospital Ñandú Ávila,MINSA\n")},
		"seed/" + Ubigeo:           {Data: []byte("c,d,p,di\n050101,Ayacucho,Huamanga,Ayacucho\n")},
		"seed/" + Establecimientos: {Data: []byte("c,n,u,i\n0001,Posta,050101,1\n")},
		"seed/" + Profesiones:      {Data: []byte("c,n\nMED,Medicina\n")},
		"seed/" + Grados:           {Data: []byte("c\nGD-1\n")},
		"seed/" + ClavesRegla:      {Data: []byte("c,t,o,d\nX,ENTERO,true,desc\n")},
		"seed/" + Hitos:            {Data: []byte("c,n,e,o,ob\nH1,Inicio,E1,1,false\n")},
	}
	lotes, err := Leer(fsys)
	if err != nil || len(lotes) != len(Orden) {
		t.Fatalf("%v %v", lotes, err)
	}
	for i, l := range lotes {
		if l.Archivo != Orden[i] || len(l.Filas) != 1 || l.Filas[0] == nil {
			t.Errorf("lote %d: %+v", i, l)
		}
	}
	if got := lotes[0].Filas[0][2]; got != "HOSPITAL ÑANDU AVILA" {
		t.Errorf("institución normalizada: %v", got)
	}
	if lotes[5].Filas[0][2] != true || lotes[6].Filas[0][4] != false {
		t.Errorf("booleanos: %v %v", lotes[5].Filas[0], lotes[6].Filas[0])
	}
	if Fila("otro.csv", []string{"x"}) != nil {
		t.Error("un archivo desconocido no tiene filas")
	}
}
