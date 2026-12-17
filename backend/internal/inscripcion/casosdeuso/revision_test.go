package casosdeuso

import (
	"context"
	"testing"
)

type registroRevision struct {
	ConsultasRevision
	recibida Revision
}

func (r *registroRevision) RegistrarRevision(_ context.Context, _ AccionExpediente, v Revision) error {
	r.recibida = v
	return nil
}

func TestRegistrarRevisionExigeCausalYExplicacion(t *testing.T) {
	const doc = "5c3a9e16-186d-4857-8ec0-eafe3e0f8a12"
	pruebas := []struct {
		revision Revision
		valida   bool
	}{
		{Revision{Documento: doc, Decision: Conforme}, true},
		{Revision{Documento: doc, Decision: Observado, Causal: "ILEGIBLE", Explicacion: "No se distingue la fecha"}, true},
		{Revision{Documento: doc, Decision: Observado, Causal: "ILEGIBLE", Explicacion: " "}, false},
		{Revision{Documento: doc, Decision: Observado, Causal: "INVENTADA", Explicacion: "prueba"}, false},
		{Revision{Documento: "invalido", Decision: Conforme}, false},
		{Revision{Documento: doc, Decision: Conforme, Causal: "ILEGIBLE"}, false},
	}
	for _, p := range pruebas {
		r := &registroRevision{}
		err := (Revisores{Repo: r}).Registrar(context.Background(), AccionExpediente{}, p.revision)
		if (err == nil) != p.valida {
			t.Fatalf("resultado inesperado para %+v: %v", p.revision, err)
		}
		if p.valida && r.recibida != p.revision {
			t.Fatal("el repositorio no recibió la revisión")
		}
	}
}
