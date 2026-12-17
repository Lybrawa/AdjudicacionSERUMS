package adjudicacion

import "testing"

func TestHubSSESuscripcionDifusionYBaja(t *testing.T) {
	hub := NuevoHubSSE()
	ch1, baja1 := hub.Suscribir("sala-1")
	ch2, baja2 := hub.Suscribir("sala-1")
	if hub.Conectados("sala-1") != 2 {
		t.Fatalf("esperaba 2 conectados, obtuve %d", hub.Conectados("sala-1"))
	}

	msg := MensajeSSE{ID: 7, SalaID: "sala-1", Tipo: "PLAZA_ADJUDICADA", Datos: []byte(`{"ok":true}`)}
	hub.Publicar(msg)
	if got := <-ch1; got.ID != 7 || got.Tipo != "PLAZA_ADJUDICADA" {
		t.Fatalf("ch1 recibió %+v", got)
	}
	if got := <-ch2; got.ID != 7 {
		t.Fatalf("ch2 recibió %+v", got)
	}

	// Saturar ch2 sin bloquear Publicar
	for i := 0; i < 40; i++ {
		hub.Publicar(MensajeSSE{ID: int64(i + 10), SalaID: "sala-1", Tipo: "PING"})
	}
	baja1()
	baja1() // idempotente
	baja2()
	if hub.Conectados("sala-1") != 0 {
		t.Fatalf("esperaba 0 conectados tras baja, obtuve %d", hub.Conectados("sala-1"))
	}
}
