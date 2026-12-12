package casosdeuso

import (
	"context"
	"testing"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/correccion"
	"serums/backend/internal/proceso"
)

// FR-083: el documento debe ser un PDF de hasta 10 MB y pasar el antivirus.
func TestValidarDocumento(t *testing.T) {
	ctx := context.Background()
	s := &Servicio{Antivirus: &antivirus.Simulado{}}
	codigo := func(d *correccion.Documento) string {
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
	if c := codigo(&correccion.Documento{Tamano: correccion.TamanoMaximoDocumento + 1}); c != "ARCHIVO_DEMASIADO_GRANDE" {
		t.Errorf("grande: %s", c)
	}
	if c := codigo(&correccion.Documento{Tamano: 3, Contenido: []byte("abc")}); c != "DOCUMENTO_INVALIDO" {
		t.Errorf("no PDF: %s", c)
	}
	infectado := append([]byte{}, antivirus.EICAR()...)
	s.Antivirus = escanerInfectado{}
	if c := codigo(&correccion.Documento{Tamano: int64(len(infectado)), Contenido: append([]byte("%PDF-"), infectado...)}); c != "ARCHIVO_INFECTADO" {
		t.Errorf("infectado: %s", c)
	}
	s.Antivirus = &antivirus.Simulado{}
	if estado, err := s.validarDocumento(ctx, &correccion.Documento{Tamano: 8, Contenido: []byte("%PDF-1.7")}); err != nil || estado != antivirus.Limpio {
		t.Errorf("PDF limpio: %s %v", estado, err)
	}
}

type escanerInfectado struct{}

func (escanerInfectado) Analizar(context.Context, []byte) (antivirus.Resultado, error) {
	return antivirus.Resultado{Infectado: true, Firma: "Prueba"}, nil
}
