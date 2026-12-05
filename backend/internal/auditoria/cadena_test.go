package auditoria

import (
	"testing"
	"time"
)

func entradasDePrueba() []Registro {
	base := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	var regs []Registro
	anterior := HashInicial
	for i, accion := range []string{"PROCESO_CREAR", "CONFIGURACION_GUARDAR", "OFERTA_CARGAR", "OFERTA_APROBAR"} {
		e := Entrada{
			OcurridoEn: base.Add(time.Duration(i) * time.Minute),
			Usuario:    "admin1", Rol: "administrador_funcional", IP: "10.0.0.1",
			Accion: accion, ElementoTipo: "proceso", ElementoID: "p-1",
			Resultado: Permitido, Detalle: map[string]any{"n": i},
		}
		h := CalcularHash(anterior, e)
		regs = append(regs, Registro{ID: int64(i + 1), Entrada: e, HashAnterior: anterior, Hash: h})
		anterior = h
	}
	return regs
}

func TestHashEsSHA256DelAnteriorMasLaEntrada(t *testing.T) {
	e := entradasDePrueba()[0].Entrada
	h1 := CalcularHash(HashInicial, e)
	if len(h1) != 64 {
		t.Fatalf("el hash debe ser SHA-256 en hexadecimal (64 caracteres), obtuve %q", h1)
	}
	if h1 != CalcularHash(HashInicial, e) {
		t.Fatal("el hash debe ser determinista")
	}
	otroAnterior := CalcularHash(h1, e)
	if otroAnterior == h1 {
		t.Fatal("el hash debe depender del hash anterior")
	}
	e.Accion = "OTRA"
	if CalcularHash(HashInicial, e) == h1 {
		t.Fatal("el hash debe depender de los campos de la entrada")
	}
}

func TestCadenaIntegraSeVerifica(t *testing.T) {
	if pos, ok := VerificarRegistros(entradasDePrueba()); !ok {
		t.Fatalf("la cadena íntegra se marcó rota en %d", pos)
	}
}

func TestEntradaIntermediaAlteradaRompeLaCadena(t *testing.T) {
	regs := entradasDePrueba()
	regs[2].Entrada.Usuario = "intruso"
	pos, ok := VerificarRegistros(regs)
	if ok {
		t.Fatal("una entrada alterada debe romper la cadena")
	}
	if pos != regs[2].ID {
		t.Fatalf("la cadena debe romperse en la entrada %d, se reportó %d", regs[2].ID, pos)
	}
}

func TestHashAnteriorCambiadoRompeLaCadena(t *testing.T) {
	regs := entradasDePrueba()
	regs[3].HashAnterior = regs[1].Hash
	if pos, ok := VerificarRegistros(regs); ok || pos != regs[3].ID {
		t.Fatalf("esperaba ruptura en %d, obtuve ok=%v pos=%d", regs[3].ID, ok, pos)
	}
}
