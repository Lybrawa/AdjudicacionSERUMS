package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type entradaCachePublico struct {
	cuerpo   []byte
	etag     string
	expiraEn time.Time
}

// CachePublico provee caché en memoria acotado por TTL con soporte ETag / 304 Not Modified
// para lecturas públicas masivas sin PII (salas en vivo y cuadro de mérito publicado).
type CachePublico struct {
	mu      sync.RWMutex
	ttl     time.Duration
	max     int
	ahora   func() time.Time
	entries map[string]entradaCachePublico
}

// NuevoCachePublico crea un caché HTTP/memoria con TTL fijo y límite máximo de entradas.
func NuevoCachePublico(ttl time.Duration, maxEntradas int) *CachePublico {
	if maxEntradas <= 0 {
		maxEntradas = 512
	}
	return &CachePublico{
		ttl:     ttl,
		max:     maxEntradas,
		ahora:   time.Now,
		entries: make(map[string]entradaCachePublico),
	}
}

// ServirJSON responde desde caché (X-Cache: HIT) o invoca obtener() en caso de MISS/expiración.
// Si el cliente envía If-None-Match coincidente con el ETag, devuelve 304 Not Modified.
func (c *CachePublico) ServirJSON(w http.ResponseWriter, r *http.Request, clave string, obtener func() (any, error)) error {
	now := c.ahora()
	c.mu.RLock()
	ent, ok := c.entries[clave]
	c.mu.RUnlock()

	if ok && now.Before(ent.expiraEn) {
		c.escribirRespuesta(w, r, ent, "HIT")
		return nil
	}

	val, err := obtener()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	ent = entradaCachePublico{
		cuerpo:   raw,
		etag:     `"` + hex.EncodeToString(sum[:8]) + `"`,
		expiraEn: now.Add(c.ttl),
	}

	c.mu.Lock()
	if len(c.entries) >= c.max {
		for k, v := range c.entries {
			if !now.Before(v.expiraEn) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= c.max {
			clear(c.entries)
		}
	}
	c.entries[clave] = ent
	c.mu.Unlock()

	c.escribirRespuesta(w, r, ent, "MISS")
	return nil
}

func (c *CachePublico) escribirRespuesta(w http.ResponseWriter, r *http.Request, ent entradaCachePublico, estado string) {
	seg := int(c.ttl.Seconds())
	if seg < 1 {
		seg = 1
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d, stale-while-revalidate=5", seg))
	w.Header().Set("ETag", ent.etag)
	w.Header().Set("X-Cache", estado)
	if r.Header.Get("If-None-Match") == ent.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(ent.cuerpo)
}
