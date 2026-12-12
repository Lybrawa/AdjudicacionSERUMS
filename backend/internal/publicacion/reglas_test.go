package publicacion

import (
	"encoding/json"
	"testing"

	"serums/backend/internal/proceso"
)

func TestArchivosDelSitio(t *testing.T) {
	if RutaProceso("2026-II") != "procesos/2026-II.json" {
		t.Error(RutaProceso("2026-II"))
	}
	b, err := ArchivoProceso([]string{`{"a":1}`, `{"b":2}`})
	var lista []map[string]int
	if err != nil || json.Unmarshal(b, &lista) != nil || len(lista) != 2 || lista[1]["b"] != 2 {
		t.Fatalf("%s %v", b, err)
	}
	if b, err := Indice(nil); err != nil || string(b) != `{"procesos":[]}` {
		t.Fatalf("índice vacío: %s %v", b, err)
	}
	if b, _ := Indice([]string{"2026-II"}); string(b) != `{"procesos":["2026-II"]}` {
		t.Fatalf("índice: %s", b)
	}
}

func TestHuellasPorClave(t *testing.T) {
	got := HuellasPorClave([]proceso.HuellaGuardada{
		{Elemento: proceso.ElementoConfiguracion, Valor: "c"}, {Elemento: proceso.ElementoOferta, Valor: "o"},
		{Elemento: proceso.ElementoPadron, Valor: "p"}, {Elemento: "OTRO", Valor: "x"},
	})
	if len(got) != 3 || got["configuracion"] != "c" || got["oferta"] != "o" || got["padron"] != "p" {
		t.Fatalf("%v", got)
	}
}
