package correccion

import (
	"fmt"
	"testing"

	"serums/backend/internal/proceso"
)

func padronCanon(lineas ...proceso.PostulanteCanon) string {
	s, _ := proceso.CanonicoPadron(lineas)
	return s
}

func postulante(doc, nota string) proceso.PostulanteCanon {
	return proceso.PostulanteCanon{TipoDocumento: "DNI", NumeroDocumento: doc, ApellidoPaterno: "QUISPE",
		ApellidoMaterno: "HUAMAN", Nombres: "ANA", ProfesionCodigo: "MEDICINA", Nota: nota}
}

// T137, RN-037: los cambios entre lo congelado y lo corregido se cotejan con el alcance.
func TestCompararConAlcance(t *testing.T) {
	congelado := padronCanon(postulante("90000001", "14.25"), postulante("90000002", "12"))
	exacto := padronCanon(postulante("90000001", "15"), postulante("90000002", "12"))
	deMas := padronCanon(postulante("90000001", "15"), postulante("90000002", "13"))
	alcance := []proceso.Cambio{cambio(proceso.ElementoPadron, "90000001|MEDICINA", proceso.AccionModificar)}

	inf := Cotejar(alcance, Detallar(proceso.ElementoPadron, congelado, exacto))
	if !inf.CoincideConAlcance || len(inf.Cambios) != 1 || len(inf.Faltantes) != 0 {
		t.Fatalf("cambio exacto: %+v", inf)
	}
	c := inf.Cambios[0]
	if fmt.Sprint(c.Campos) != "[nota]" || c.ValorAnterior["nota"] != "14.25" || c.ValorNuevo["nota"] != "15" || !c.EnAlcance {
		t.Fatalf("detalle del cambio: %+v", c)
	}
	if err := inf.Error(); err != nil {
		t.Fatalf("coincide: %v", err)
	}

	inf = Cotejar(alcance, Detallar(proceso.ElementoPadron, congelado, deMas))
	if inf.CoincideConAlcance {
		t.Fatal("un cambio de más no coincide")
	}
	if r, ok := proceso.ComoRechazo(inf.Error()); !ok || r.Codigo != "CAMBIO_FUERA_DE_ALCANCE" || r.Extra["informe"] == nil {
		t.Fatalf("cambio de más: %v", inf.Error())
	}

	inf = Cotejar(alcance, Detallar(proceso.ElementoPadron, congelado, congelado))
	if r, ok := proceso.ComoRechazo(inf.Error()); !ok || r.Codigo != "CAMBIO_DECLARADO_FALTANTE" || len(inf.Faltantes) != 1 {
		t.Fatalf("cambio que falta: %v %+v", inf.Error(), inf)
	}

	// Retirar una plaza declarada: la acción debe coincidir, no solo la clave.
	ofCongelada := proceso.CanonicoOferta([]proceso.PlazaCanon{{InstitucionID: "MINSA", CodigoRenipress: "00003372", Ubigeo: "050101", ProfesionCodigo: "MEDICINA", Modalidad: "REMUNERADA", GradoDificultad: "GD-3", Cantidad: 2}})
	ofCorregida := proceso.CanonicoOferta([]proceso.PlazaCanon{{InstitucionID: "MINSA", CodigoRenipress: "00003372", Ubigeo: "050101", ProfesionCodigo: "MEDICINA", Modalidad: "REMUNERADA", GradoDificultad: "GD-3", Cantidad: 1}})
	retirar := []proceso.Cambio{cambio(proceso.ElementoOferta, "00003372|MEDICINA|REMUNERADA", proceso.AccionRetirar)}
	inf = Cotejar(retirar, Detallar(proceso.ElementoOferta, ofCongelada, ofCorregida))
	if inf.CoincideConAlcance {
		t.Fatal("MODIFICAR no satisface un RETIRAR declarado")
	}
}
