package merito

import "testing"

func TestEnmascararDocumento(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado string
	}{
		{"12345678", "12****78"},
		{"X30351235", "X3*****35"},
		{"  12345678  ", "12****78"},
		{"1234", "***4"},
		{"9", "*"},
		{"", ""},
	}
	for _, c := range casos {
		if got := EnmascararDocumento(c.entrada); got != c.esperado {
			t.Fatalf("EnmascararDocumento(%q) = %q, esperaba %q", c.entrada, got, c.esperado)
		}
	}
}

func TestHuellaCanonicaDeterminista(t *testing.T) {
	a, err := HuellaCanonica(map[string]any{"b": 2, "a": "hola"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := HuellaCanonica(map[string]any{"a": "hola", "b": 2})
	if err != nil {
		t.Fatal(err)
	}
	if a != b || len(a) != 64 {
		t.Fatalf("huellas distintas o longitud inválida: %q vs %q", a, b)
	}
}
