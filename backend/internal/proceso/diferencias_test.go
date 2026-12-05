package proceso

import (
	"fmt"
	"testing"
	"time"
)

func TestCamposCanonicosDeshaceEscapes(t *testing.T) {
	linea := linea(texto(`a|b`), texto(`c\d`), texto("e\nf"))
	got := CamposCanonicos(linea)
	if fmt.Sprint(got) != fmt.Sprint([]string{`a|b`, `c\d`, "e\nf"}) {
		t.Fatalf("campos: %q", got)
	}
}

func TestDiferenciasCanonicas(t *testing.T) {
	antes := CanonicoOferta([]PlazaCanon{
		{"DIRESA-AYACUCHO", "00003372", "050101", "MEDICINA", "REMUNERADA", "GD-3", 1},
		{"DIRESA-AYACUCHO", "00003372", "050101", "ENFERMERIA", "EQUIVALENTE", "GD-3", 2},
	})
	despues := CanonicoOferta([]PlazaCanon{
		{"DIRESA-AYACUCHO", "00003372", "050101", "MEDICINA", "REMUNERADA", "GD-3", 3},
		{"DIRESA-LIMA", "00001721", "150501", "OBSTETRICIA", "REMUNERADA", "GD-3", 1},
	})
	got := fmt.Sprint(DiferenciasCanonicas(ElementoOferta, antes, despues))
	want := fmt.Sprint([]Cambio{
		{ElementoOferta, "00001721|OBSTETRICIA|REMUNERADA", AccionAgregar},
		{ElementoOferta, "00003372|ENFERMERIA|EQUIVALENTE", AccionRetirar},
		{ElementoOferta, "00003372|MEDICINA|REMUNERADA", AccionModificar},
	})
	if got != want {
		t.Fatalf("diferencias:\n%s\nesperadas:\n%s", got, want)
	}

	cfg := func(turno string, fin time.Time) string {
		s, _ := CanonicoConfiguracion([]ReglaCanon{{Clave: "tiempo_turno_segundos", Valor: []byte(turno), Norma: "N"}},
			[]HitoCanon{{Hito: "INSCRIPCION", Inicio: time.Unix(0, 0), Fin: fin}})
		return s
	}
	got = fmt.Sprint(DiferenciasCanonicas(ElementoConfiguracion, cfg("60", time.Unix(10, 0)), cfg("90", time.Unix(20, 0))))
	if got != fmt.Sprint([]Cambio{{ElementoConfiguracion, "hito:INSCRIPCION", AccionModificar},
		{ElementoConfiguracion, "regla:tiempo_turno_segundos", AccionModificar}}) {
		t.Fatalf("configuración: %s", got)
	}
}
