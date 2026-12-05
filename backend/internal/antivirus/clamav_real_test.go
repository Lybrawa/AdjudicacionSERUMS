package antivirus

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestClamAVReal habla con un clamd de verdad. Solo corre con CLAMAV_DIRECCION definida, por ejemplo
// con el contenedor de deploy/docker-compose.dev.yml en marcha:
//
//	CLAMAV_DIRECCION=localhost:3310 go test ./internal/antivirus/ -run ClamAVReal -v
func TestClamAVReal(t *testing.T) {
	direccion := os.Getenv("CLAMAV_DIRECCION")
	if direccion == "" {
		t.Skip("sin CLAMAV_DIRECCION: se omite la prueba contra ClamAV real")
	}
	c := ClamAV{Direccion: direccion, Timeout: 30 * time.Second}
	ctx := context.Background()

	r, err := c.Analizar(ctx, EICAR())
	if err != nil || !r.Infectado {
		t.Fatalf("EICAR exacto debe detectarse: %+v %v", r, err)
	}
	t.Logf("EICAR exacto: %s", r.Firma)

	r, err = c.Analizar(ctx, []byte("proceso,institucion\n2026-II,MINSA\n"))
	if err != nil || r.Infectado {
		t.Fatalf("un CSV normal debe estar limpio: %+v %v", r, err)
	}

	// Un archivo con EICAR dentro de otro contenido: se registra qué hace ClamAV real.
	r, err = c.Analizar(ctx, append([]byte("proceso,institucion\n"), EICAR()...))
	t.Logf("CSV que contiene EICAR: infectado=%v firma=%q error=%v", r.Infectado, r.Firma, err)
}
