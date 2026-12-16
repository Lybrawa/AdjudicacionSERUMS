package casosdeuso

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/proceso"
)

type repoDocumentalFalso struct {
	errTitular   error
	errGuardar   error
	errConfirmar error
	guardados    int
	confirmados  int
}

func (r *repoDocumentalFalso) VerificarTitular(context.Context, AccionExpediente) error {
	return r.errTitular
}
func (r *repoDocumentalFalso) GuardarArchivo(_ context.Context, _ AccionExpediente, tipo string, _ []byte) (Archivo, int, error) {
	if r.errGuardar != nil {
		return Archivo{}, 0, r.errGuardar
	}
	r.guardados++
	return Archivo{ID: "6f1c1b7e-0000-4000-8000-000000000001", Tipo: tipo, Estado: "VALIDADO"}, r.guardados + 1, nil
}
func (r *repoDocumentalFalso) Subsanar(context.Context, AccionExpediente, []string) (Recepcion, int, error) {
	return Recepcion{}, 0, nil
}
func (r *repoDocumentalFalso) Confirmar(context.Context, AccionExpediente, Confirmacion) (Recepcion, int, error) {
	if r.errConfirmar != nil {
		return Recepcion{}, 0, r.errConfirmar
	}
	r.confirmados++
	return Recepcion{ID: "6f1c1b7e-0000-4000-8000-000000000099", Instante: time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC), Clase: "CARGO"}, 4, nil
}
func (r *repoDocumentalFalso) Cargo(context.Context, AccionExpediente, string) ([]byte, error) {
	return nil, nil
}
func (r *repoDocumentalFalso) Archivo(context.Context, AccionExpediente, string, bool, bool) ([]byte, error) {
	return nil, nil
}

type escanerFalso struct {
	infectado bool
	err       error
}

func (e *escanerFalso) Analizar(context.Context, []byte) (antivirus.Resultado, error) {
	if e.err != nil {
		return antivirus.Resultado{}, e.err
	}
	return antivirus.Resultado{Infectado: e.infectado}, nil
}

func TestRecepcionValidacionesArchivoAntivirusYConfirmacion(t *testing.T) {
	ctx := context.Background()
	repo := &repoDocumentalFalso{}
	escaner := &escanerFalso{}
	svc := Documentos{
		Repo:       repo,
		Escaner:    escaner,
		ValidarPDF: func(_ context.Context, b []byte) error {
			if !bytes.HasPrefix(b, []byte("%PDF-1.7")) {
				return errors.New("pdf inválido")
			}
			return nil
		},
	}
	a := AccionExpediente{Proceso: "p1", Expediente: "e1", Version: 1, Clave: "k1"}

	if _, _, err := svc.Adjuntar(ctx, a, "OTRO", bytes.NewBufferString("%PDF-1.7")); err == nil {
		t.Fatal("debió rechazar tipo de documento inválido")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "TIPO_INVALIDO" {
		t.Fatalf("esperaba TIPO_INVALIDO, obtuve %v", err)
	}

	grande := bytes.Repeat([]byte("A"), MaximoPDFDemo+1)
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewReader(grande)); err == nil {
		t.Fatal("debió rechazar archivo mayor a 1 MB decimal")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "ARCHIVO_DEMASIADO_GRANDE" {
		t.Fatalf("esperaba ARCHIVO_DEMASIADO_GRANDE, obtuve %v", err)
	}

	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("no-es-pdf")); err == nil {
		t.Fatal("debió rechazar PDF inválido")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "PDF_INVALIDO" {
		t.Fatalf("esperaba PDF_INVALIDO, obtuve %v", err)
	}

	escaner.infectado = true
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); err == nil {
		t.Fatal("debió rechazar archivo infectado por antivirus")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "ARCHIVO_RECHAZADO" {
		t.Fatalf("esperaba ARCHIVO_RECHAZADO, obtuve %v", err)
	}
	escaner.infectado = false

	escaner.err = errors.New("clamav caído")
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); !errors.Is(err, antivirus.ErrNoDisponible) {
		t.Fatalf("esperaba ErrNoDisponible cuando falla ClamAV, obtuve %v", err)
	}
	escaner.err = nil

	// Doble copia con fallo transitorio y reintento exitoso.
	repo.errGuardar = ErrCustodia
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); !errors.Is(err, ErrCustodia) {
		t.Fatalf("esperaba ErrCustodia cuando falla una copia, obtuve %v", err)
	}
	repo.errGuardar = nil
	if doc, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); err != nil || doc.Estado != "VALIDADO" {
		t.Fatalf("reintento válido falló: %+v %v", doc, err)
	}

	// Confirmación exige declaración y autorización separadas y dos UUID distintos.
	u1 := "6f1c1b7e-0000-4000-8000-000000000001"
	u2 := "6f1c1b7e-0000-4000-8000-000000000002"
	if _, _, err := svc.Confirmar(ctx, a, Confirmacion{Declaracion: true, Autoriza: false, Documentos: []string{u1, u2}}); err == nil {
		t.Fatal("debió exigir autorización de correo independiente")
	}
	if _, _, err := svc.Confirmar(ctx, a, Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{u1, u1}}); err == nil {
		t.Fatal("debió rechazar documentos repetidos")
	}
	if rec, _, err := svc.Confirmar(ctx, a, Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{u1, u2}}); err != nil || rec.Clase != "CARGO" {
		t.Fatalf("confirmación válida falló: %+v %v", rec, err)
	}
}
