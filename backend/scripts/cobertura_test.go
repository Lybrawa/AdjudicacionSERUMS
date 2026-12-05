package main

import (
	"strings"
	"testing"
)

const perfil = `mode: set
serums/backend/internal/a/x.go:1.1,2.1 3 1
serums/backend/internal/a/x.go:3.1,4.1 1 0
serums/backend/internal/a/x.go:3.1,4.1 1 1
serums/backend/internal/b/y.go:1.1,2.1 4 1
serums/backend/internal/b/y.go:3.1,4.1 6 0
`

func TestCalcularMezclaBloquesRepetidos(t *testing.T) {
	r, err := calcular(strings.NewReader(perfil), "serums/backend/internal/")
	if err != nil {
		t.Fatal(err)
	}
	// El bloque repetido de a cuenta una sola vez y queda cubierto: 4 de 4.
	if r["a"].cubiertas != 4 || r["a"].total != 4 {
		t.Errorf("a = %+v", r["a"])
	}
	if r["b"].cubiertas != 4 || r["b"].total != 10 {
		t.Errorf("b = %+v", r["b"])
	}
}

func TestIncumplidosPorPaqueteYTotal(t *testing.T) {
	r, _ := calcular(strings.NewReader(perfil), "serums/backend/internal/")
	malos, total := incumplidos(r, 90)
	if len(malos) != 1 || malos[0] != "b" {
		t.Errorf("incumplidos = %v", malos)
	}
	if total < 57.1 || total > 57.2 { // 8 de 14
		t.Errorf("total = %.2f", total)
	}
}

func TestCalcularRechazaPerfilInvalido(t *testing.T) {
	if _, err := calcular(strings.NewReader("mode: set\nbasura\n"), "x/"); err == nil {
		t.Error("se esperaba error")
	}
}
