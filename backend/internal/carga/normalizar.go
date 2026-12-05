package carga

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Normalizar lleva un texto a la forma de comparación (RN-020, R-13): mayúsculas, sin tildes salvo
// la Ñ, sin espacios al inicio o al final y con un solo espacio entre palabras.
func Normalizar(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	espacio := false
	for _, r := range norm.NFD.String(strings.ToUpper(s)) {
		switch {
		case r == '̃': // tilde de la Ñ: se recompone abajo
			b.WriteRune(r)
		case unicode.Is(unicode.Mn, r): // otras marcas diacríticas (tildes, diéresis)
		case unicode.IsSpace(r):
			espacio = true
		default:
			if espacio && b.Len() > 0 {
				b.WriteByte(' ')
			}
			espacio = false
			b.WriteRune(r)
		}
	}
	return norm.NFC.String(b.String())
}
