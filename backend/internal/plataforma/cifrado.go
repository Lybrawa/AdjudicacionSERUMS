package plataforma

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

// VersionCifrado es el primer byte de todo contenido cifrado (R-24).
const VersionCifrado byte = 1

const largoNonce = 12

// ErrDescifrar se devuelve ante cualquier contenido alterado, truncado o con una clave desconocida.
// Nunca se devuelve texto parcial.
var ErrDescifrar = errors.New("no se pudo descifrar el contenido")

// Cifrador cifra con AES-256-GCM. Formato: versión (1 byte) + clave_id (1 byte) + nonce (12 bytes)
// + texto cifrado con su etiqueta. La versión y el clave_id van como datos asociados, así que no
// se pueden cambiar sin invalidar la etiqueta.
type Cifrador struct {
	actual byte
	claves map[byte]cipher.AEAD
}

func aeadDesde(claveB64 string) (cipher.AEAD, error) {
	if claveB64 == "" {
		return nil, errors.New("CIFRADO_CLAVE_DATOS no está definida")
	}
	clave, err := base64.StdEncoding.DecodeString(claveB64)
	if err != nil {
		return nil, fmt.Errorf("CIFRADO_CLAVE_DATOS no es base64 válido: %w", err)
	}
	if len(clave) != 32 {
		return nil, fmt.Errorf("CIFRADO_CLAVE_DATOS debe medir 32 bytes, mide %d", len(clave))
	}
	bloque, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(bloque)
}

// NuevoCifrador crea un cifrador con la clave actual (32 bytes en base64) y su identificador.
func NuevoCifrador(claveB64 string, claveID byte) (*Cifrador, error) {
	aead, err := aeadDesde(claveB64)
	if err != nil {
		return nil, err
	}
	return &Cifrador{actual: claveID, claves: map[byte]cipher.AEAD{claveID: aead}}, nil
}

// AgregarClaveAnterior permite descifrar contenido cifrado con una clave ya rotada.
func (c *Cifrador) AgregarClaveAnterior(claveB64 string, claveID byte) error {
	aead, err := aeadDesde(claveB64)
	if err != nil {
		return err
	}
	c.claves[claveID] = aead
	return nil
}

// Cifrar cifra el contenido con la clave actual.
func (c *Cifrador) Cifrar(claro []byte) []byte {
	aead := c.claves[c.actual]
	cabecera := []byte{VersionCifrado, c.actual}
	salida := make([]byte, 0, len(cabecera)+largoNonce+len(claro)+aead.Overhead())
	salida = append(salida, cabecera...)
	nonce := make([]byte, largoNonce)
	if _, err := rand.Read(nonce); err != nil {
		panic("sin fuente aleatoria del sistema: " + err.Error())
	}
	salida = append(salida, nonce...)
	return aead.Seal(salida, nonce, claro, cabecera)
}

// Descifrar devuelve el contenido en claro o ErrDescifrar.
func (c *Cifrador) Descifrar(cifrado []byte) ([]byte, error) {
	if len(cifrado) < 2+largoNonce+16 || cifrado[0] != VersionCifrado {
		return nil, ErrDescifrar
	}
	aead, ok := c.claves[cifrado[1]]
	if !ok {
		return nil, ErrDescifrar
	}
	claro, err := aead.Open(nil, cifrado[2:2+largoNonce], cifrado[2+largoNonce:], cifrado[:2])
	if err != nil {
		return nil, ErrDescifrar
	}
	return claro, nil
}
