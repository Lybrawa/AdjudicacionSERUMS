package publicacion

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"
)

func firmantePrueba() *Firmante {
	semilla := sha256.Sum256([]byte("semilla de prueba de la publicación"))
	return NuevoFirmante(ed25519.NewKeyFromSeed(semilla[:]))
}

func huellasPrueba() map[string]string {
	return map[string]string{
		"configuracion": strings.Repeat("1", 64),
		"oferta":        strings.Repeat("a", 64),
		"padron":        strings.Repeat("e", 64),
	}
}

// RN-042, RN-043: fila con JSON canónico, encadenada y firmada.
func TestFilaCanonicaEncadenadaYFirmada(t *testing.T) {
	f := firmantePrueba()
	fecha := time.Date(2026, 12, 2, 15, 4, 5, 0, time.UTC)
	primera, err := f.NuevaFila("2026-II", 1, TipoCierre, fecha, huellasPrueba(), nil, "Cierre de la preparación", nil)
	if err != nil {
		t.Fatal(err)
	}
	if primera.HashAnterior != nil {
		t.Fatal("hash_anterior de la secuencia 1 debe ser null")
	}

	// El hash es el SHA-256 del JSON canónico sin hash ni firma.
	sinFirma := map[string]any{}
	if err := json.Unmarshal(primera.JSON, &sinFirma); err != nil {
		t.Fatal(err)
	}
	delete(sinFirma, "hash")
	delete(sinFirma, "firma")
	canon, err := JSONCanonico(sinFirma)
	if err != nil {
		t.Fatal(err)
	}
	suma := sha256.Sum256(canon)
	if hex.EncodeToString(suma[:]) != primera.Hash {
		t.Fatal("hash no es el SHA-256 del JSON canónico")
	}

	// Campos exactos del contrato de la página pública.
	var campos []string
	var todo map[string]json.RawMessage
	_ = json.Unmarshal(primera.JSON, &todo)
	for k := range todo {
		campos = append(campos, k)
	}
	sort.Strings(campos)
	if strings.Join(campos, ",") != "descripcion,fecha,firma,hash,hash_anterior,huellas,proceso,resolucion,secuencia,tipo" {
		t.Fatalf("campos de la fila: %v", campos)
	}

	// La firma se verifica con la clave pública y falla si se altera una huella.
	firma, _ := base64.StdEncoding.DecodeString(primera.Firma)
	if !ed25519.Verify(f.Publica(), canon, firma) {
		t.Fatal("la firma no verifica")
	}
	alterado := strings.Replace(string(canon), strings.Repeat("a", 64), strings.Repeat("b", 64), 1)
	if ed25519.Verify(f.Publica(), []byte(alterado), firma) {
		t.Fatal("la firma no debe verificar con una huella alterada")
	}
	if err := VerificarFila(f.Publica(), primera.JSON, nil); err != nil {
		t.Fatalf("VerificarFila: %v", err)
	}

	// La segunda fila encadena el hash de la primera.
	res := "RD N.º 045-2026-DIGEP/MINSA"
	segunda, err := f.NuevaFila("2026-II", 2, TipoCorreccion, fecha.Add(time.Hour), huellasPrueba(), &res, "Corrección del padrón", &primera.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerificarFila(f.Publica(), segunda.JSON, &primera.Hash); err != nil {
		t.Fatalf("encadenado: %v", err)
	}
	otro := strings.Repeat("0", 64)
	if err := VerificarFila(f.Publica(), segunda.JSON, &otro); err == nil {
		t.Fatal("un hash_anterior distinto debe fallar")
	}
}

// RFC 8785: claves ordenadas, sin espacios, UTF-8 sin escapar.
func TestJSONCanonico(t *testing.T) {
	b, err := JSONCanonico(map[string]any{"z": 1, "a": map[string]any{"ñ": "Corrección <b>", "b": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"a":{"b":null,"ñ":"Corrección <b>"},"z":1}` {
		t.Fatalf("JSON canónico: %s", b)
	}
}

// La clave se exporta y se vuelve a leer en PEM (PKCS#8 y SPKI).
func TestClavesPEM(t *testing.T) {
	f := firmantePrueba()
	privada, publica, err := f.PEM()
	if err != nil {
		t.Fatal(err)
	}
	g, err := FirmanteDePEM(privada)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Publica().Equal(f.Publica()) || !strings.Contains(string(publica), "BEGIN PUBLIC KEY") {
		t.Fatal("la clave leída no es la misma")
	}
}

// Como lo haría un tercero: una fila alterada, mal encadenada o con otra firma no verifica.
func TestVerificarFilaRechazaAlteraciones(t *testing.T) {
	f := firmantePrueba()
	fecha := time.Date(2026, 12, 2, 15, 4, 5, 0, time.UTC)
	fila, err := f.NuevaFila("2026-II", 2, TipoCierre, fecha, huellasPrueba(), nil, "Cierre", nil)
	if err != nil {
		t.Fatal(err)
	}
	cambiar := func(campo string, valor any) []byte {
		var m map[string]any
		_ = json.Unmarshal(fila.JSON, &m)
		m[campo] = valor
		b, _ := json.Marshal(m)
		return b
	}
	anterior := strings.Repeat("9", 64)
	casos := map[string]struct {
		json     []byte
		anterior *string
	}{
		"JSON inválido":             {[]byte("{"), nil},
		"contenido alterado":        {cambiar("descripcion", "Otra"), nil},
		"primera con hash anterior": {mustFila(t, f, &anterior).JSON, nil},
		"firma que no es base64":    {cambiar("firma", "%%%"), nil},
		"firma de otra fila":        {cambiar("firma", base64.StdEncoding.EncodeToString(make([]byte, 64))), nil},
		"verificada con otra clave": {fila.JSON, nil},
	}
	for nombre, c := range casos {
		clave := f.Publica()
		if nombre == "verificada con otra clave" {
			otra := sha256.Sum256([]byte("otra"))
			clave = ed25519.NewKeyFromSeed(otra[:]).Public().(ed25519.PublicKey)
		}
		if err := VerificarFila(clave, c.json, c.anterior); err == nil {
			t.Errorf("%s: debía fallar", nombre)
		}
	}
}

func mustFila(t *testing.T, f *Firmante, anterior *string) *Fila {
	t.Helper()
	fila, err := f.NuevaFila("2026-II", 2, TipoCierre, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), huellasPrueba(), nil, "x", anterior)
	if err != nil {
		t.Fatal(err)
	}
	return fila
}

// Un valor que no se puede escribir en JSON es un error, no una fila vacía.
func TestJSONCanonicoRechazaValoresNoSerializables(t *testing.T) {
	if _, err := JSONCanonico(map[string]any{"x": make(chan int)}); err == nil {
		t.Error("un canal no se puede escribir en JSON")
	}
}
