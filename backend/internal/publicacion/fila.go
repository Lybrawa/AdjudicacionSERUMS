// Package publicacion arma, firma, encola y envía las filas de la página pública de huellas
// (R-21, contracts/pagina-publica-huellas.md).
package publicacion

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"time"
)

// Tipos de fila.
const (
	TipoCierre            = "CIERRE"
	TipoCorreccion        = "CORRECCION"
	TipoIncidente         = "INCIDENTE"
	TipoIncidenteResuelto = "INCIDENTE_RESUELTO"
)

// Firmante firma las filas con Ed25519.
type Firmante struct {
	privada ed25519.PrivateKey
}

// NuevoFirmante crea un firmante con la clave privada dada.
func NuevoFirmante(k ed25519.PrivateKey) *Firmante { return &Firmante{privada: k} }

// FirmanteDePEM lee una clave privada Ed25519 en PEM PKCS#8.
func FirmanteDePEM(b []byte) (*Firmante, error) {
	bloque, _ := pem.Decode(b)
	if bloque == nil {
		return nil, errors.New("la clave privada de publicación no está en formato PEM")
	}
	k, err := x509.ParsePKCS8PrivateKey(bloque.Bytes)
	if err != nil {
		return nil, err
	}
	privada, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("la clave privada de publicación no es Ed25519")
	}
	return NuevoFirmante(privada), nil
}

// Publica devuelve la clave pública.
func (f *Firmante) Publica() ed25519.PublicKey { return f.privada.Public().(ed25519.PublicKey) }

// PEM devuelve la clave privada (PKCS#8) y la pública (SPKI) en PEM.
func (f *Firmante) PEM() (privada, publica []byte, err error) {
	der, err := x509.MarshalPKCS8PrivateKey(f.privada)
	if err != nil {
		return nil, nil, err
	}
	pub, err := x509.MarshalPKIXPublicKey(f.Publica())
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pub}), nil
}

// JSONCanonico escribe v con las claves ordenadas, sin espacios y sin escapar caracteres no ASCII
// ni HTML (RFC 8785 para los tipos que usan las filas: textos, enteros, null y objetos).
func JSONCanonico(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// Fila es una fila firmada lista para guardar y publicar.
type Fila struct {
	Proceso      string
	Secuencia    int
	Tipo         string
	HashAnterior *string
	Hash         string
	Firma        string
	JSON         []byte // la fila completa en JSON canónico
}

func cuerpo(proceso string, secuencia int, tipo string, fecha time.Time, huellas map[string]string,
	resolucion *string, descripcion string, hashAnterior *string) map[string]any {
	h := map[string]any{}
	for k, v := range huellas {
		h[k] = v
	}
	var res, ant any
	if resolucion != nil {
		res = *resolucion
	}
	if hashAnterior != nil {
		ant = *hashAnterior
	}
	return map[string]any{
		"proceso": proceso, "secuencia": secuencia, "tipo": tipo, "fecha": fecha.UTC().Format(time.RFC3339),
		"huellas": h, "resolucion": res, "descripcion": descripcion, "hash_anterior": ant,
	}
}

// NuevaFila arma la fila, calcula su hash sobre el JSON canónico sin hash ni firma y la firma.
func (f *Firmante) NuevaFila(proceso string, secuencia int, tipo string, fecha time.Time, huellas map[string]string,
	resolucion *string, descripcion string, hashAnterior *string) (*Fila, error) {
	c := cuerpo(proceso, secuencia, tipo, fecha, huellas, resolucion, descripcion, hashAnterior)
	canon, err := JSONCanonico(c)
	if err != nil {
		return nil, err
	}
	suma := sha256.Sum256(canon)
	fila := &Fila{Proceso: proceso, Secuencia: secuencia, Tipo: tipo, HashAnterior: hashAnterior,
		Hash: hex.EncodeToString(suma[:]), Firma: base64.StdEncoding.EncodeToString(ed25519.Sign(f.privada, canon))}
	c["hash"], c["firma"] = fila.Hash, fila.Firma
	if fila.JSON, err = JSONCanonico(c); err != nil {
		return nil, err
	}
	return fila, nil
}

// VerificarFila comprueba el hash, el encadenado con la fila anterior y la firma de una fila
// publicada, como lo haría un tercero (contracts/pagina-publica-huellas.md).
func VerificarFila(publica ed25519.PublicKey, fila []byte, hashAnterior *string) error {
	var m map[string]any
	if err := json.Unmarshal(fila, &m); err != nil {
		return err
	}
	hash, _ := m["hash"].(string)
	firmaB64, _ := m["firma"].(string)
	delete(m, "hash")
	delete(m, "firma")
	// Los números de json.Unmarshal son float64; la secuencia se vuelve a escribir como entero.
	if s, ok := m["secuencia"].(float64); ok {
		m["secuencia"] = int(s)
	}
	canon, err := JSONCanonico(m)
	if err != nil {
		return err
	}
	suma := sha256.Sum256(canon)
	if hex.EncodeToString(suma[:]) != hash {
		return errors.New("el hash de la fila no coincide con su contenido")
	}
	ant, _ := m["hash_anterior"].(string)
	switch {
	case hashAnterior == nil && m["hash_anterior"] != nil:
		return errors.New("la primera fila no debe tener hash_anterior")
	case hashAnterior != nil && ant != *hashAnterior:
		return fmt.Errorf("hash_anterior %q no coincide con la fila previa", ant)
	}
	firma, err := base64.StdEncoding.DecodeString(firmaB64)
	if err != nil {
		return err
	}
	if !ed25519.Verify(publica, canon, firma) {
		return errors.New("la firma no verifica")
	}
	return nil
}
