package adjudicacion

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBitacoraEncadenadaYVerificacion(t *testing.T) {
	t0 := time.Date(2026, 10, 1, 14, 0, 0, 0, time.UTC)
	p1 := json.RawMessage(`{"turno":1}`)
	h1 := CalcularHashEvento(HashGenesis, "s1", 1, "SALA_ABIERTA", "conductor1", "conductor_sala", t0, p1)
	p2 := json.RawMessage(`{"turno":1,"plaza":"00001"}`)
	h2 := CalcularHashEvento(h1, "s1", 2, "PLAZA_ADJUDICADA", "post1", "postulante", t0.Add(time.Second), p2)

	cadena := []EventoBitacora{
		{ID: 1, SalaID: "s1", Secuencia: 1, Tipo: "SALA_ABIERTA", Actor: "conductor1", Rol: "conductor_sala", Payload: p1, OcurridoEn: t0, HashAnterior: HashGenesis, Hash: h1},
		{ID: 2, SalaID: "s1", Secuencia: 2, Tipo: "PLAZA_ADJUDICADA", Actor: "post1", Rol: "postulante", Payload: p2, OcurridoEn: t0.Add(time.Second), HashAnterior: h1, Hash: h2},
	}
	if !VerificarCadena(cadena) {
		t.Fatal("cadena válida debe verificar en true")
	}
	// Alterar payload invalida la cadena
	alterada := append([]EventoBitacora(nil), cadena...)
	alterada[1].Payload = json.RawMessage(`{"turno":1,"plaza":"OTRA"}`)
	if VerificarCadena(alterada) {
		t.Fatal("cadena alterada debe dar false")
	}
	// Salto de secuencia invalida la cadena
	salto := append([]EventoBitacora(nil), cadena...)
	salto[1].Secuencia = 3
	if VerificarCadena(salto) {
		t.Fatal("salto de secuencia debe dar false")
	}
	if len(HuellaObjeto(map[string]int{"a": 1})) != 64 {
		t.Fatal("huella debe tener 64 caracteres hex")
	}
}
