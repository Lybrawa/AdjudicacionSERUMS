package casosdeuso

import (
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	"testing"
)

func TestExigirHuellasPublicadas(t *testing.T) {
	huella := "publicada"
	completas := []integridad.Resultado{
		{Elemento: proceso.ElementoConfiguracion, Publicada: &huella, Coincide: true},
		{Elemento: proceso.ElementoOferta, Publicada: &huella, Coincide: true},
		{Elemento: proceso.ElementoPadron, Publicada: &huella, Coincide: true},
	}
	if err := exigirHuellasPublicadas(completas, nil); err != nil {
		t.Fatal(err)
	}
	if err := exigirHuellasPublicadas(completas[:2], nil); err == nil {
		t.Fatal("aceptó un cierre incompleto")
	}
	completas[2].Publicada = nil
	if err := exigirHuellasPublicadas(completas, nil); err == nil {
		t.Fatal("aceptó una huella sin publicar")
	}
	completas[2].Coincide = false
	if err := exigirHuellasPublicadas(completas, nil); err == nil {
		t.Fatal("aceptó una huella alterada")
	}
	if err := exigirHuellasPublicadas(completas, &huella); err == nil {
		t.Fatal("aceptó un incidente")
	}
}
