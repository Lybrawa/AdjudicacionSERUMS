package publicacion

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
	"time"
)

// La clave privada debe ser Ed25519 en PEM PKCS#8.
func TestFirmanteDePEM(t *testing.T) {
	privada, _, err := firmantePrueba().PEM()
	if err != nil {
		t.Fatal(err)
	}
	if f, err := FirmanteDePEM(privada); err != nil || !f.Publica().Equal(firmantePrueba().Publica()) {
		t.Fatalf("PEM válido: %v", err)
	}
	if _, err := FirmanteDePEM([]byte("no es PEM")); err == nil {
		t.Error("texto sin PEM")
	}
	if _, err := FirmanteDePEM([]byte("-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----\n")); err == nil {
		t.Error("PEM con contenido inválido")
	}
	if _, err := FirmanteDePEM(otraClavePEM(t)); err == nil || !strings.Contains(err.Error(), "Ed25519") {
		t.Errorf("clave que no es Ed25519: %v", err)
	}
}

// otraClavePEM es una clave ECDSA en PEM PKCS#8: válida, pero no Ed25519.
func otraClavePEM(t *testing.T) []byte {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

// R-21: sin espera fija, los reintentos esperan 2^n segundos con un tope de 10 minutos.
func TestEsperaExponencialConTope(t *testing.T) {
	if EsperaPorDefecto(1) != 2*time.Second || EsperaPorDefecto(5) != 32*time.Second || EsperaPorDefecto(30) != 10*time.Minute {
		t.Fatalf("esperas: %v %v %v", EsperaPorDefecto(1), EsperaPorDefecto(5), EsperaPorDefecto(30))
	}
}
