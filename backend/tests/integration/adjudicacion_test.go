package integration

import (
	"sync"
	"sync/atomic"
	"testing"

	"serums/backend/internal/adjudicacion"
)

// TestAdjudicacionConcurrenciaHub4k valida SC-003 (RNF-02): el Hub SSE sostiene 4 000
// suscriptores concurrentes sin bloqueo y entrega el evento a >= 99,9 % de ellos.
func TestAdjudicacionConcurrenciaHub4k(t *testing.T) {
	const espectadores = 4000
	hub := adjudicacion.NuevoHubSSE()
	bajas := make([]func(), espectadores)
	canales := make([]<-chan adjudicacion.MensajeSSE, espectadores)
	for i := 0; i < espectadores; i++ {
		canales[i], bajas[i] = hub.Suscribir("sala-4k")
	}
	defer func() {
		for _, b := range bajas {
			b()
		}
	}()

	if hub.Conectados("sala-4k") != espectadores {
		t.Fatalf("esperaba %d conectados, obtuve %d", espectadores, hub.Conectados("sala-4k"))
	}

	var recibidos int64
	var wg sync.WaitGroup
	for i := 0; i < espectadores; i++ {
		wg.Add(1)
		go func(ch <-chan adjudicacion.MensajeSSE) {
			defer wg.Done()
			if msg := <-ch; msg.ID == 42 {
				atomic.AddInt64(&recibidos, 1)
			}
		}(canales[i])
	}

	hub.Publicar(adjudicacion.MensajeSSE{ID: 42, SalaID: "sala-4k", Tipo: "PLAZA_ADJUDICADA", Datos: []byte(`{"turno":1}`)})
	wg.Wait()
	if recibidos != espectadores {
		t.Fatalf("esperaba %d entregas SSE, obtuve %d", espectadores, recibidos)
	}
}
