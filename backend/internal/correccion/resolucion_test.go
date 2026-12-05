package correccion

import (
	"context"
	"strings"
	"testing"

	"serums/backend/internal/antivirus"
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
	if err := bien.validar(); err != nil || bien.Numero != "RD-001" {
		t.Fatalf("válida: %v", err)
	}
	mal := EntradaResolucion{Numero: "R", Fecha: "30/11/2026", Tipo: "OTRO", Motivo: "x"}
	if f := faltantes(t, mal.validar()); len(f) != 5 {
		t.Fatalf("cinco errores (con el alcance vacío): %v", f)
	}
	grande := bien
	grande.Alcance = make([]proceso.Cambio, 5001)
	if f := faltantes(t, grande.validar()); len(f) != 1 || !strings.Contains(f[0], "5000") {
		t.Fatalf("alcance grande: %v", f)
	}
}

// FR-083: el documento debe ser un PDF de hasta 10 MB y pasar el antivirus.
func TestValidarDocumento(t *testing.T) {
	ctx := context.Background()
	s := &Servicio{Antivirus: &antivirus.Simulado{}}
	codigo := func(d *Documento) string {
		_, err := s.validarDocumento(ctx, d)
		r, _ := proceso.ComoRechazo(err)
		if r == nil {
			return ""
		}
		return r.Codigo
	}
	if c := codigo(nil); c != "DOCUMENTO_INVALIDO" {
		t.Errorf("sin documento: %s", c)
	}
	if c := codigo(&Documento{Tamano: TamanoMaximoDocumento + 1}); c != "ARCHIVO_DEMASIADO_GRANDE" {
		t.Errorf("grande: %s", c)
	}
	if c := codigo(&Documento{Tamano: 3, Contenido: []byte("abc")}); c != "DOCUMENTO_INVALIDO" {
		t.Errorf("no PDF: %s", c)
	}
	infectado := append([]byte{}, antivirus.EICAR()...)
	s.Antivirus = escanerInfectado{}
	if c := codigo(&Documento{Tamano: int64(len(infectado)), Contenido: append([]byte("%PDF-"), infectado...)}); c != "ARCHIVO_INFECTADO" {
		t.Errorf("infectado: %s", c)
	}
	s.Antivirus = &antivirus.Simulado{}
	if estado, err := s.validarDocumento(ctx, &Documento{Tamano: 8, Contenido: []byte("%PDF-1.7")}); err != nil || estado != antivirus.Limpio {
		t.Errorf("PDF limpio: %s %v", estado, err)
	}
}

type escanerInfectado struct{}

func (escanerInfectado) Analizar(context.Context, []byte) (antivirus.Resultado, error) {
	return antivirus.Resultado{Infectado: true, Firma: "Prueba"}, nil
}

func TestNombreDocumento(t *testing.T) {
	if n := nombreDocumento(&Documento{Nombre: "  "}); n != "documento.pdf" {
		t.Errorf("vacío: %q", n)
	}
	if n := nombreDocumento(&Documento{Nombre: strings.Repeat("ñ", 300)}); len([]rune(n)) != 255 {
		t.Errorf("largo: %d", len([]rune(n)))
	}
}
