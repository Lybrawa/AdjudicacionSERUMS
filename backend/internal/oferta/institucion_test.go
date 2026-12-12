package oferta

import (
	"testing"

	"serums/backend/internal/carga"
)

func filaOferta(n int, institucion string) carga.Fila {
	v := make([]string, len(Columnas))
	v[cInstitucion] = institucion
	return carga.Fila{Numero: n, Valores: v}
}

// RN-008: una institución solo carga sus plazas; las filas de otra se marcan INSTITUCION_AJENA. Las
// instituciones desconocidas o vacías las marca Validar, no esta regla.
func TestValidarInstitucion(t *testing.T) {
	cat := NuevoCatalogo()
	cat.AgregarInstitucion("ESSALUD")
	cat.AgregarInstitucion("DIRESA-AYACUCHO")
	errs := ValidarInstitucion(cat, []carga.Fila{
		filaOferta(2, "diresa-ayacucho"), filaOferta(3, " essalud "), filaOferta(4, "NO-EXISTE"), filaOferta(5, ""),
	}, "DIRESA-AYACUCHO")
	if len(errs) != 1 || *errs[0].Fila != 3 || errs[0].Codigo != "INSTITUCION_AJENA" || errs[0].Columna != "institucion" {
		t.Fatalf("errores: %+v", errs)
	}
}

func TestUnirErroresOrdenaPorFila(t *testing.T) {
	f := func(n int) *int { return &n }
	a := []carga.ErrorFila{{Codigo: "A"}, {Fila: f(2), Codigo: "B"}, {Fila: f(5), Codigo: "C"}}
	if got := UnirErrores(a, nil); len(got) != 3 {
		t.Fatal("sin errores nuevos queda igual")
	}
	got := UnirErrores(a, []carga.ErrorFila{{Fila: f(3), Codigo: "X"}, {Fila: f(2), Codigo: "Y"}})
	orden := ""
	for _, e := range got {
		orden += e.Codigo
	}
	if orden != "ABYXC" {
		t.Fatalf("orden: %s", orden)
	}
}
