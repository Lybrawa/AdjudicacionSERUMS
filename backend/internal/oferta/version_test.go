package oferta

import (
	"strings"
	"testing"

	"serums/backend/internal/proceso"
)

func codigo(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	r, ok := proceso.ComoRechazo(err)
	if !ok {
		t.Fatalf("se esperaba un rechazo, llegó %v", err)
	}
	return r.Codigo
}

func TestReglasDeLaOferta(t *testing.T) {
	if AmbitoDe("") != AmbitoNacional || AmbitoDe("ESSALUD") != "ESSALUD" {
		t.Error("ámbito")
	}
	if codigo(t, ExigirAdmitidas(nil)) != "CONFIGURACION_INCOMPLETA" || codigo(t, ExigirAdmitidas([]string{"MEDICINA"})) != "" {
		t.Error("profesiones admitidas")
	}
	casos := []struct {
		v      Version
		quiere string
	}{
		{Version{Ambito: "ESSALUD", Estado: EstadoBorrador}, "VERSION_NO_NACIONAL"},
		{Version{Ambito: AmbitoNacional, Estado: EstadoReemplazada}, "VERSION_REEMPLAZADA"},
		{Version{Ambito: AmbitoNacional, Estado: EstadoDevuelta}, "VERSION_NO_BORRADOR"},
		{Version{Ambito: AmbitoNacional, Estado: EstadoBorrador}, ""},
	}
	for _, c := range casos {
		if got := codigo(t, ExigirDecidible(&c.v)); got != c.quiere {
			t.Errorf("decidible %+v: %q", c.v, got)
		}
	}
	if codigo(t, ExigirAprobador(&Version{CreadoPor: "a"}, "a")) != "AUTOR_NO_PUEDE_APROBAR" || codigo(t, ExigirAprobador(&Version{CreadoPor: "a"}, "b")) != "" {
		t.Error("aprobador")
	}
	if codigo(t, ExigirVisible(&Version{Ambito: "ESSALUD"}, "DIRESA")) != "NO_ENCONTRADO" ||
		codigo(t, ExigirVisible(&Version{Ambito: "ESSALUD"}, "ESSALUD")) != "" || codigo(t, ExigirVisible(&Version{Ambito: "X"}, "")) != "" {
		t.Error("visible")
	}
}

func TestTextosDeLaDecision(t *testing.T) {
	if r, err := Resolucion("  RD 001-2026  "); err != nil || r != "RD 001-2026" {
		t.Errorf("resolución: %q %v", r, err)
	}
	for _, mal := range []string{"RD", strings.Repeat("x", 81)} {
		if _, err := Resolucion(mal); codigo(t, err) != "DATOS_INVALIDOS" {
			t.Errorf("resolución %q: %v", mal, err)
		}
	}
	if o, err := Observaciones("  Revise Ayacucho "); err != nil || o != "Revise Ayacucho" {
		t.Errorf("observaciones: %q %v", o, err)
	}
	for _, mal := range []string{"no", strings.Repeat("x", 4001)} {
		if _, err := Observaciones(mal); codigo(t, err) != "DATOS_INVALIDOS" {
			t.Errorf("observaciones de %d: %v", len(mal), err)
		}
	}
}

func TestConsolidacion(t *testing.T) {
	if _, err := Consolidacion(nil); codigo(t, err) != "SIN_CARGAS_INSTITUCION" {
		t.Errorf("sin plazas: %v", err)
	}
	plazas := []Plaza{{InstitucionID: "DIRESA"}, {InstitucionID: "DIRESA"}, {InstitucionID: "ESSALUD"}}
	incluidas, err := Consolidacion(plazas)
	if err != nil || len(incluidas) != 2 || incluidas[1] != "ESSALUD" || plazas[2].FilaOrigen != 3 {
		t.Errorf("consolidación: %v %v %+v", incluidas, err, plazas)
	}
}
