package documental

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAlmacenS3PonerLeerYFirmaSigV4(t *testing.T) {
	var mu sync.Mutex
	objetos := map[string][]byte{}
	var ultimaAuth, ultimaFecha, ultimoHash string
	var fallar bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if fallar {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		ultimaAuth = r.Header.Get("Authorization")
		ultimaFecha = r.Header.Get("X-Amz-Date")
		ultimoHash = r.Header.Get("X-Amz-Content-Sha256")
		switch r.Method {
		case http.MethodPut:
			b, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			objetos[r.URL.Path] = b
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			b, ok := objetos[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(b)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	fijo := func() time.Time { return time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC) }
	almacen, err := NuevoAlmacenS3(ConfigS3{
		Endpoint:        srv.URL,
		Region:          "us-west-004",
		Bucket:          "serums-003-replica",
		AccessKeyID:     "AKIA-TEST",
		SecretAccessKey: "SECRET-TEST",
		Prefijo:         "inscripcion",
		Cliente:         srv.Client(),
		Reloj:           fijo,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	id := "6f1c1b7e-0000-4000-8000-000000000001"
	payload := []byte("contenido-cifrado-simulado")

	if err := almacen.Poner(ctx, id, payload); err != nil {
		t.Fatalf("Poner falló: %v", err)
	}
	if !strings.HasPrefix(ultimaAuth, "AWS4-HMAC-SHA256 Credential=AKIA-TEST/20261216/us-west-004/s3/aws4_request, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=") {
		t.Fatalf("cabecera Authorization inesperada: %s", ultimaAuth)
	}
	if ultimaFecha != "20261216T180000Z" || ultimoHash != sha256Hex(payload) {
		t.Fatalf("cabeceras SigV4 inválidas: fecha=%s hash=%s", ultimaFecha, ultimoHash)
	}
	if _, ok := objetos["/serums-003-replica/inscripcion/"+id+".bin"]; !ok {
		t.Fatalf("ruta S3 inesperada: %+v", objetos)
	}

	leido, err := almacen.Leer(ctx, id)
	if err != nil {
		t.Fatalf("Leer falló: %v", err)
	}
	if !bytes.Equal(leido, payload) {
		t.Fatalf("contenido leído difiere: %q vs %q", leido, payload)
	}

	if err := almacen.Poner(ctx, "no-es-uuid", payload); err == nil {
		t.Fatal("debió rechazar id inválido")
	}

	mu.Lock()
	fallar = true
	mu.Unlock()
	if err := almacen.Poner(ctx, id, payload); err == nil {
		t.Fatal("debió devolver error ante 503")
	}
	if _, err := almacen.Leer(ctx, id); err == nil {
		t.Fatal("debió devolver error al leer ante 503")
	}
}

func TestNuevoAlmacenS3Validaciones(t *testing.T) {
	if _, err := NuevoAlmacenS3(ConfigS3{Endpoint: "ftp://invalido", Region: "auto", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s"}); err == nil {
		t.Fatal("debió rechazar esquema no HTTP/HTTPS")
	}
	if _, err := NuevoAlmacenS3(ConfigS3{Endpoint: "https://s3.us-west-004.backblazeb2.com", Region: "", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s"}); err == nil {
		t.Fatal("debió exigir región")
	}
}
