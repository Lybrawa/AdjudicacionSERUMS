package carga

import "testing"

// RN-020, R-13
func TestNormalizar(t *testing.T) {
	casos := []struct{ entrada, esperado string }{
		{"  ayacúcho ", "AYACUCHO"},
		{"AYACUCHO", "AYACUCHO"},
		{"Cañete", "CAÑETE"},
		{"cañete", "CAÑETE"},
		{"San   Juan  de\tLurigancho", "SAN JUAN DE LURIGANCHO"},
		{"Huánuco", "HUANUCO"},
		{"OBSTETRICIA ", "OBSTETRICIA"},
		{"ü", "U"},
		{"", ""},
	}
	for _, c := range casos {
		if got := Normalizar(c.entrada); got != c.esperado {
			t.Errorf("Normalizar(%q) = %q; esperaba %q", c.entrada, got, c.esperado)
		}
	}
	if Normalizar("  ayacúcho ") != Normalizar("AYACUCHO") {
		t.Fatal("con y sin tilde deben dar lo mismo")
	}
	// Ñ escrita como N + tilde combinada (forma NFD) también se conserva.
	if got := Normalizar("cañete"); got != "CAÑETE" {
		t.Fatalf("Ñ descompuesta: obtuve %q", got)
	}
}
