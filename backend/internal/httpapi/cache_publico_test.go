package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCachePublicoHitMissETagExpiracionYLimite(t *testing.T) {
	reloj := time.Date(2026, 10, 1, 13, 0, 0, 0, time.UTC)
	c := NuevoCachePublico(2*time.Second, 2)
	c.ahora = func() time.Time { return reloj }

	llamadas := 0
	obtener := func() (any, error) {
		llamadas++
		return map[string]any{"turno": llamadas}, nil
	}

	// 1. Primera lectura: MISS
	r1 := httptest.NewRequest(http.MethodGet, "/api/v1/publico/salas/s1/estado", nil)
	w1 := httptest.NewRecorder()
	if err := c.ServirJSON(w1, r1, "s1", obtener); err != nil {
		t.Fatalf("MISS inesperado: %v", err)
	}
	if w1.Code != http.StatusOK || w1.Header().Get("X-Cache") != "MISS" || llamadas != 1 {
		t.Fatalf("esperaba 200 MISS llamadas=1, obtuve code=%d cache=%s llamadas=%d", w1.Code, w1.Header().Get("X-Cache"), llamadas)
	}
	etag := w1.Header().Get("ETag")
	if etag == "" || w1.Header().Get("Cache-Control") != "public, max-age=2, stale-while-revalidate=5" {
		t.Fatalf("cabeceras inesperadas: etag=%q cc=%q", etag, w1.Header().Get("Cache-Control"))
	}

	// 2. Segunda lectura dentro del TTL: HIT (sin invocar obtener)
	w2 := httptest.NewRecorder()
	if err := c.ServirJSON(w2, r1, "s1", obtener); err != nil {
		t.Fatalf("HIT inesperado: %v", err)
	}
	if w2.Code != http.StatusOK || w2.Header().Get("X-Cache") != "HIT" || llamadas != 1 {
		t.Fatalf("esperaba 200 HIT llamadas=1, obtuve code=%d cache=%s llamadas=%d", w2.Code, w2.Header().Get("X-Cache"), llamadas)
	}

	// 3. Lectura condicional con If-None-Match: 304 Not Modified
	r3 := httptest.NewRequest(http.MethodGet, "/api/v1/publico/salas/s1/estado", nil)
	r3.Header.Set("If-None-Match", etag)
	w3 := httptest.NewRecorder()
	if err := c.ServirJSON(w3, r3, "s1", obtener); err != nil {
		t.Fatalf("304 inesperado: %v", err)
	}
	if w3.Code != http.StatusNotModified || w3.Body.Len() != 0 {
		t.Fatalf("esperaba 304 sin cuerpo, obtuve code=%d len=%d", w3.Code, w3.Body.Len())
	}

	// 4. Error del origen NO se cachea
	wErr := httptest.NewRecorder()
	if err := c.ServirJSON(wErr, r1, "s-err", func() (any, error) { return nil, errors.New("fallo bd") }); err == nil {
		t.Fatal("esperaba propagar error del origen")
	}

	// 5. Expiración tras TTL + limpieza por límite máximo
	reloj = reloj.Add(3 * time.Second)
	w4 := httptest.NewRecorder()
	if err := c.ServirJSON(w4, r1, "s1", obtener); err != nil {
		t.Fatalf("post-TTL inesperado: %v", err)
	}
	if w4.Header().Get("X-Cache") != "MISS" || llamadas != 2 {
		t.Fatalf("esperaba MISS tras TTL, cache=%s llamadas=%d", w4.Header().Get("X-Cache"), llamadas)
	}
	// Llenar hasta max=2 y forzar purga
	_ = c.ServirJSON(httptest.NewRecorder(), r1, "s2", obtener)
	_ = c.ServirJSON(httptest.NewRecorder(), r1, "s3", obtener)
	if len(c.entries) > 2 {
		t.Fatalf("caché excedió el máximo: %d", len(c.entries))
	}

	// 6. Valores por defecto cuando max<=0 o ttl<1s
	cDef := NuevoCachePublico(200*time.Millisecond, 0)
	wDef := httptest.NewRecorder()
	_ = cDef.ServirJSON(wDef, r1, "k", obtener)
	if wDef.Header().Get("Cache-Control") != "public, max-age=1, stale-while-revalidate=5" {
		t.Fatalf("cc mínimo inesperado: %q", wDef.Header().Get("Cache-Control"))
	}
}
