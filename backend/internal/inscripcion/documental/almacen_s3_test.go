package documental

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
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
	a, err := NuevoAlmacenS3(ConfigS3{
		Endpoint: "https://s3.us-west-004.backblazeb2.com", Region: "us-west-004",
		Bucket: "mi-bucket", AccessKeyID: "k", SecretAccessKey: "s", Prefijo: "inscripcion",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := a.Identidad(); got != "https://s3.us-west-004.backblazeb2.com/mi-bucket/inscripcion/" {
		t.Fatalf("identidad inesperada: %s", got)
	}
	cancelado, cancelar := context.WithCancel(context.Background())
	cancelar()
	id := "6f1c1b7e-0000-4000-8000-000000000001"
	if err := a.Poner(cancelado, id, []byte("x")); err == nil {
		t.Fatal("esperaba error por contexto cancelado en Poner")
	}
	if _, err := a.Leer(cancelado, id); err == nil {
		t.Fatal("esperaba error por contexto cancelado en Leer")
	}
	if _, err := a.Leer(context.Background(), "invalido"); err == nil {
		t.Fatal("esperaba error por id inválido en Leer")
	}
}

func TestAlmacenLocalYFirmanteYPDF(t *testing.T) {
	if _, err := NuevoAlmacenLocal(""); err == nil {
		t.Fatal("debió rechazar ruta vacía")
	}
	loc, err := NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if loc.Directorio() == "" {
		t.Fatal("directorio vacío")
	}
	cancelado, cancelar := context.WithCancel(context.Background())
	cancelar()
	id := "6f1c1b7e-0000-4000-8000-000000000001"
	if err := loc.Poner(cancelado, id, []byte("x")); err == nil {
		t.Fatal("esperaba error con contexto cancelado")
	}
	if err := loc.Poner(context.Background(), "malo", []byte("x")); err == nil {
		t.Fatal("esperaba error con id inválido")
	}
	if _, err := loc.Leer(cancelado, id); err == nil {
		t.Fatal("esperaba error con contexto cancelado al leer")
	}
	if _, err := loc.Leer(context.Background(), "malo"); err == nil {
		t.Fatal("esperaba error con id inválido al leer")
	}
	if err := loc.Poner(context.Background(), id, []byte("hola")); err != nil {
		t.Fatal(err)
	}
	if b, err := loc.Leer(context.Background(), id); err != nil || string(b) != "hola" {
		t.Fatalf("lectura local falló: %q %v", b, err)
	}

	if _, err := NuevoFirmante("no-es-base64-de-32-bytes"); err == nil {
		t.Fatal("debió rechazar semilla inválida")
	}
	if _, err := (Firmante{}).Cargo("1", "p", "e", "M", "a", "b", time.Now()); err == nil {
		t.Fatal("debió rechazar firmante sin clave")
	}
	f, err := NuevoFirmante(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := f.Constancia("1", "p", "e", "M", "a", "b", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidarPDF(context.Background(), pdf); err != nil {
		t.Fatalf("constancia debería ser PDF válido: %v", err)
	}
	if err := ValidarPDF(context.Background(), []byte("texto plano")); err == nil {
		t.Fatal("debió rechazar sin cabecera %PDF-")
	}
	if !activo(types.Dict{"JS": types.StringLiteral("alert(1)")}, 0) {
		t.Fatal("debió detectar clave JS")
	}
	if !activo(types.Array{types.Name("JavaScript")}, 0) {
		t.Fatal("debió detectar Name JavaScript en array")
	}
	if !activo(types.StreamDict{Dict: types.Dict{"OpenAction": types.Name("Launch")}}, 0) {
		t.Fatal("debió detectar StreamDict con OpenAction")
	}
	if !activo(types.Dict{}, 65) {
		t.Fatal("debió detectar profundidad excesiva")
	}
	if activo(types.Dict{"Type": types.Name("Page")}, 0) {
		t.Fatal("diccionario inocuo no debe marcarse activo")
	}
}
