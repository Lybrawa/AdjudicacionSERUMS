// Package merito implementa el dominio puro de la Spec 004: cálculo exacto del orden de mérito,
// sorteo público verificable, programación de salas/turnos y enmascaramiento de privacidad.
package merito

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// Fase identifica la modalidad/fase de adjudicación (DS 005-97-SA art. 9).
type Fase string

const (
	FaseRemunerada  Fase = "REMUNERADA"
	FaseEquivalente Fase = "EQUIVALENTE"
)

// FaseValida comprueba que la fase sea una de las modalidades admitidas.
func FaseValida(f Fase) bool {
	return f == FaseRemunerada || f == FaseEquivalente
}

// EnmascararDocumento oculta los caracteres centrales de un documento de identidad (Principio IV, RNF-11).
// Conserva 2 iniciales y 2 finales cuando la longitud es >= 5; en longitudes cortas conserva a lo sumo el último.
func EnmascararDocumento(doc string) string {
	s := strings.TrimSpace(doc)
	r := []rune(s)
	n := len(r)
	if n == 0 {
		return ""
	}
	if n == 1 {
		return "*"
	}
	if n <= 4 {
		return strings.Repeat("*", n-1) + string(r[n-1:])
	}
	return string(r[:2]) + strings.Repeat("*", n-4) + string(r[n-2:])
}

// HuellaCanonica calcula el SHA-256 hexadecimal de la serialización JSON determinista de v.
func HuellaCanonica(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]), nil
}
