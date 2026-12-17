package adjudicacion

import "sync"

// MensajeSSE representa un evento listo para difundirse por text/event-stream.
type MensajeSSE struct {
	ID     int64
	SalaID string
	Tipo   string
	Datos  []byte
}

// HubSSE difunde eventos en memoria a miles de suscriptores por sala sin bloquear emisores (RNF-02, RNF-04).
type HubSSE struct {
	mu    sync.RWMutex
	salas map[string]map[chan MensajeSSE]struct{}
}

// NuevoHubSSE crea un hub vacío listo para recibir suscripciones.
func NuevoHubSSE() *HubSSE {
	return &HubSSE{salas: make(map[string]map[chan MensajeSSE]struct{})}
}

// Suscribir registra un canal bufferizado para la sala y devuelve la función de baja.
func (h *HubSSE) Suscribir(salaID string) (<-chan MensajeSSE, func()) {
	ch := make(chan MensajeSSE, 32)
	h.mu.Lock()
	if h.salas[salaID] == nil {
		h.salas[salaID] = make(map[chan MensajeSSE]struct{})
	}
	h.salas[salaID][ch] = struct{}{}
	h.mu.Unlock()

	baja := func() {
		h.mu.Lock()
		if subs, ok := h.salas[salaID]; ok {
			if _, existe := subs[ch]; existe {
				delete(subs, ch)
				close(ch)
			}
			if len(subs) == 0 {
				delete(h.salas, salaID)
			}
		}
		h.mu.Unlock()
	}
	return ch, baja
}

// Publicar envía el mensaje de forma no bloqueante a todos los suscriptores actuales de la sala.
func (h *HubSSE) Publicar(m MensajeSSE) {
	h.mu.RLock()
	subs := h.salas[m.SalaID]
	for ch := range subs {
		select {
		case ch <- m:
		default:
			// Suscriptor saturado: se descarta este envío; reconectará con Last-Event-ID.
		}
	}
	h.mu.RUnlock()
}

// Conectados devuelve la cantidad de suscriptores activos de una sala.
func (h *HubSSE) Conectados(salaID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.salas[salaID])
}
