package documental

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"serums/backend/internal/plataforma"
)

// TestAlmacenS3RealR2yB2 verifica escritura y lectura cifrada contra Cloudflare R2 y Backblaze B2 reales.
// Se ejecuta solo con INSCRIPCION_PROBAR_S3_REAL=1 para no depender de red ni credenciales en CI.
func TestAlmacenS3RealR2yB2(t *testing.T) {
	if os.Getenv("INSCRIPCION_PROBAR_S3_REAL") != "1" {
		t.Skip("defina INSCRIPCION_PROBAR_S3_REAL=1 para validar contra los buckets reales de R2 y B2")
	}
	env := cargarEnvPrueba(filepath.Join("..", "..", "..", ".env"))
	leer := func(k string) string {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
		return strings.TrimSpace(env[k])
	}
	regionR2 := leer("INSCRIPCION_R2_REGION")
	if regionR2 == "" {
		regionR2 = "auto"
	}
	r2, err := NuevoAlmacenS3(ConfigS3{
		Endpoint:        leer("INSCRIPCION_R2_ENDPOINT"),
		Region:          regionR2,
		Bucket:          leer("INSCRIPCION_R2_BUCKET"),
		AccessKeyID:     leer("INSCRIPCION_R2_ACCESS_KEY_ID"),
		SecretAccessKey: leer("INSCRIPCION_R2_SECRET_ACCESS_KEY"),
		Prefijo:         leer("INSCRIPCION_R2_PREFIJO"),
	})
	if err != nil {
		t.Fatalf("configuración R2 inválida: %v", err)
	}
	b2, err := NuevoAlmacenS3(ConfigS3{
		Endpoint:        leer("INSCRIPCION_B2_ENDPOINT"),
		Region:          leer("INSCRIPCION_B2_REGION"),
		Bucket:          leer("INSCRIPCION_B2_BUCKET"),
		AccessKeyID:     leer("INSCRIPCION_B2_ACCESS_KEY_ID"),
		SecretAccessKey: leer("INSCRIPCION_B2_SECRET_ACCESS_KEY"),
		Prefijo:         leer("INSCRIPCION_B2_PREFIJO"),
	})
	if err != nil {
		t.Fatalf("configuración B2 inválida: %v", err)
	}
	if strings.EqualFold(r2.Identidad(), b2.Identidad()) {
		t.Fatal("R2 y B2 deben apuntar a destinos distintos")
	}

	clave := make([]byte, 32)
	_, _ = rand.Read(clave)
	cif, err := plataforma.NuevoCifrador(base64.StdEncoding.EncodeToString(clave), 1)
	if err != nil {
		t.Fatal(err)
	}
	semilla := make([]byte, 32)
	_, _ = rand.Read(semilla)
	firmante, err := NuevoFirmante(base64.StdEncoding.EncodeToString(semilla))
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := firmante.Cargo("humo-t003", "proceso-sintetico", "exp-sintetico", "MEDICINA", "sha1", "sha2", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	cifrado := cif.Cifrar(pdf)
	id := uuid.NewString()
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()

	for nombre, almacen := range map[string]*AlmacenS3{"R2": r2, "B2": b2} {
		t0 := time.Now()
		if err := almacen.Poner(ctx, id, cifrado); err != nil {
			t.Fatalf("%s Poner falló: %v", nombre, err)
		}
		tPut := time.Since(t0)

		t1 := time.Now()
		leido, err := almacen.Leer(ctx, id)
		if err != nil {
			t.Fatalf("%s Leer falló: %v", nombre, err)
		}
		tGet := time.Since(t1)

		if !bytes.Equal(leido, cifrado) {
			t.Fatalf("%s: el objeto leído difiere del escrito", nombre)
		}
		if bytes.Contains(leido, []byte("%PDF-")) {
			t.Fatalf("%s: el objeto almacenado no está cifrado", nombre)
		}
		claro, err := cif.Descifrar(leido)
		if err != nil || !bytes.Equal(claro, pdf) {
			t.Fatalf("%s: descifrado inválido: %v", nombre, err)
		}
		t.Logf("%s OK: id=%s bytes=%d sha256=%s put=%s get=%s", nombre, id, len(cifrado), sha256Hex(cifrado), tPut.Round(time.Millisecond), tGet.Round(time.Millisecond))
	}
}

func cargarEnvPrueba(ruta string) map[string]string {
	m := map[string]string{}
	f, err := os.Open(ruta)
	if err != nil {
		return m
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linea := strings.TrimSpace(sc.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		k, v, ok := strings.Cut(linea, "=")
		if ok {
			m[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return m
}
