package plataforma

import (
	"bytes"
	"encoding/base64"
	"testing"
)

var clave1 = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
var clave2 = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))

// R-24
func TestCifradoIdaYVuelta(t *testing.T) {
	c, err := NuevoCifrador(clave1, 7)
	if err != nil {
		t.Fatal(err)
	}
	claro := []byte("proceso,tipo_documento,numero_documento\n2026-II,DNI,90000001\n")
	cifrado := c.Cifrar(claro)
	if cifrado[0] != VersionCifrado || cifrado[1] != 7 {
		t.Fatalf("debe empezar con el byte de versión y el clave_id: %x", cifrado[:2])
	}
	if len(cifrado) != 2+12+len(claro)+16 {
		t.Fatalf("longitud inesperada %d", len(cifrado))
	}
	if bytes.Contains(cifrado, []byte("90000001")) {
		t.Fatal("el texto en claro no debe aparecer en el cifrado")
	}
	descifrado, err := c.Descifrar(cifrado)
	if err != nil || !bytes.Equal(descifrado, claro) {
		t.Fatalf("descifrar debe devolver el mismo contenido: %v", err)
	}
	if bytes.Equal(c.Cifrar(claro), cifrado) {
		t.Fatal("dos cifrados del mismo texto deben diferir (nonce aleatorio)")
	}
}

func TestCifradoAlteradoOClaveIncorrecta(t *testing.T) {
	c, _ := NuevoCifrador(clave1, 1)
	cifrado := c.Cifrar([]byte("contenido sensible"))

	for i := range []int{0, 1, 5, len(cifrado) - 1} {
		pos := []int{0, 1, 5, len(cifrado) - 1}[i]
		alterado := bytes.Clone(cifrado)
		alterado[pos] ^= 0x01
		if claro, err := c.Descifrar(alterado); err == nil || claro != nil {
			t.Fatalf("un byte alterado en %d debe dar error y nunca texto parcial", pos)
		}
	}

	otra, _ := NuevoCifrador(clave2, 1)
	if claro, err := otra.Descifrar(cifrado); err == nil || claro != nil {
		t.Fatal("otra clave debe dar error")
	}

	desconocido, _ := NuevoCifrador(clave1, 2)
	if claro, err := desconocido.Descifrar(cifrado); err == nil || claro != nil {
		t.Fatal("un clave_id desconocido debe dar error")
	}

	if _, err := c.Descifrar(cifrado[:10]); err == nil {
		t.Fatal("un cifrado truncado debe dar error")
	}
}

func TestClaveInvalida(t *testing.T) {
	if _, err := NuevoCifrador("", 1); err == nil {
		t.Fatal("una clave vacía debe dar error")
	}
	corta := base64.StdEncoding.EncodeToString(make([]byte, 16))
	if _, err := NuevoCifrador(corta, 1); err == nil {
		t.Fatal("una clave que no mide 32 bytes debe dar error")
	}
	if _, err := NuevoCifrador("no-es-base64!!", 1); err == nil {
		t.Fatal("una clave que no es base64 debe dar error")
	}
}

func TestClaveAnteriorSigueDescifrando(t *testing.T) {
	vieja, _ := NuevoCifrador(clave1, 1)
	cifrado := vieja.Cifrar([]byte("archivo antiguo"))
	nueva, _ := NuevoCifrador(clave2, 2)
	if err := nueva.AgregarClaveAnterior(clave1, 1); err != nil {
		t.Fatal(err)
	}
	if claro, err := nueva.Descifrar(cifrado); err != nil || string(claro) != "archivo antiguo" {
		t.Fatalf("la rotación debe permitir descifrar con la clave anterior: %v", err)
	}
	if nueva.Cifrar([]byte("x"))[1] != 2 {
		t.Fatal("lo nuevo se cifra con la clave actual")
	}
}
