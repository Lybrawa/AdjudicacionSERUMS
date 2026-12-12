package proceso_test

import (
	"testing"

	"serums/backend/internal/proceso"
)

func TestVersionVistaYOrigen(t *testing.T) {
	if r, ok := proceso.ComoRechazo(proceso.ExigirVersionVista(3, 4)); !ok || r.Codigo != "VERSION_DESACTUALIZADA" {
		t.Errorf("versión vista distinta: %v", r)
	}
	if err := proceso.ExigirVersionVista(4, 4); err != nil {
		t.Errorf("versión vista igual: %v", err)
	}
	if proceso.OrigenDe(proceso.EnCorreccion) != "CORRECCION" || proceso.OrigenDe(proceso.EnPreparacion) != "NORMAL" {
		t.Error("origen")
	}
	if proceso.Invalido("X", "y").EsNoEncontrado() || !proceso.NoEncontrado("X", "y").EsNoEncontrado() ||
		proceso.MuyGrande("X", "y").Tipo != proceso.TipoMuyGrande {
		t.Error("constructores de rechazo")
	}
}
