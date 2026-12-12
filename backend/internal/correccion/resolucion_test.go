package correccion

import (
	"strings"
	"testing"

	"serums/backend/internal/proceso"
)

func faltantes(t *testing.T, err error) []string {
	t.Helper()
	r, ok := proceso.ComoRechazo(err)
	if !ok || r.Codigo != "DATOS_INVALIDOS" {
		t.Fatalf("se esperaba DATOS_INVALIDOS: %v", err)
	}
	return r.Faltantes
}

// RN-036: la resolución exige número, fecha, tipo y motivo válidos y un alcance acotado.
func TestValidarResolucion(t *testing.T) {
	bien := EntradaResolucion{Numero: " RD-001 ", Fecha: "2026-11-30", Tipo: "RECTIFICACION", Motivo: "Error de digitación",
		Alcance: []proceso.Cambio{{Elemento: proceso.ElementoConfiguracion, Clave: "regla:nota_minima", Accion: "MODIFICAR"}}}
	if err := bien.Validar(); err != nil || bien.Numero != "RD-001" {
		t.Fatalf("válida: %v", err)
	}
	mal := EntradaResolucion{Numero: "R", Fecha: "30/11/2026", Tipo: "OTRO", Motivo: "x"}
	if f := faltantes(t, mal.Validar()); len(f) != 5 {
		t.Fatalf("cinco errores (con el alcance vacío): %v", f)
	}
	grande := bien
	grande.Alcance = make([]proceso.Cambio, 5001)
	if f := faltantes(t, grande.Validar()); len(f) != 1 || !strings.Contains(f[0], "5000") {
		t.Fatalf("alcance grande: %v", f)
	}
}

func TestNombreDocumento(t *testing.T) {
	if n := NombreDocumento(&Documento{Nombre: "  "}); n != "documento.pdf" {
		t.Errorf("vacío: %q", n)
	}
	if n := NombreDocumento(&Documento{Nombre: strings.Repeat("ñ", 300)}); len([]rune(n)) != 255 {
		t.Errorf("largo: %d", len([]rune(n)))
	}
}
