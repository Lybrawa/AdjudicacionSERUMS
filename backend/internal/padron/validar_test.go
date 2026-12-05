package padron

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"serums/backend/internal/carga"
	"serums/backend/internal/proceso"
)

func catalogoPrueba() *Catalogo {
	c := NuevoCatalogo("0", "20")
	c.AgregarProfesion("MEDICINA", "Medicina Humana")
	c.AgregarProfesion("ENFERMERIA", "Enfermería")
	c.AgregarProfesion("MEDICINA_VETERINARIA", "Medicina Veterinaria")
	c.Admitir("MEDICINA", "ENFERMERIA")
	return c
}

func fila(n int, cambios map[string]string) carga.Fila {
	base := map[string]string{
		"proceso": "2026-II", "tipo_documento": "DNI", "numero_documento": "90000001",
		"apellido_paterno": "QUISPE", "apellido_materno": "HUAMÁN", "nombres": "ANA LUCÍA",
		"profesion": "MEDICINA", "nota": "14.2500", "nacio_en_extranjero": "NO",
	}
	for k, v := range cambios {
		base[k] = v
	}
	valores := make([]string, len(Columnas))
	for i, c := range Columnas {
		valores[i] = base[c]
	}
	return carga.Fila{Numero: n, Valores: valores}
}

func resumen(errs []carga.ErrorFila) string {
	var out []string
	for _, e := range errs {
		f := 0
		if e.Fila != nil {
			f = *e.Fila
		}
		out = append(out, fmt.Sprintf("%d:%s:%s", f, e.Columna, e.Codigo))
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func TestRegistroValidoSeNormaliza(t *testing.T) {
	ps, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil),
		fila(3, map[string]string{"tipo_documento": "ce", "numero_documento": "X12345678", "apellido_paterno": "",
			"profesion": "enfermería", "nota": "12,7", "nacio_en_extranjero": "s"}),
	})
	if len(errs) > 0 {
		t.Fatalf("errores inesperados: %s", resumen(errs))
	}
	if len(ps) != 2 {
		t.Fatalf("esperaba 2 registros, obtuve %d", len(ps))
	}
	p := ps[1]
	if p.TipoDocumento != "CE" || p.Profesion != "ENFERMERIA" || p.Nota != "12.7" || !p.NacioEnExtranjero || p.FilaOrigen != 3 {
		t.Fatalf("registro normalizado incorrecto: %+v", p)
	}
	// RN-026: los nombres se guardan tal como vienen.
	if ps[0].Nombres != "ANA LUCÍA" || ps[0].ApellidoMaterno != "HUAMÁN" {
		t.Fatalf("los nombres no se normalizan: %+v", ps[0])
	}
}

// RN-013: SI/S/1 y NO/N/0.
func TestNacioEnExtranjero(t *testing.T) {
	for valor, esperado := range map[string]bool{"SI": true, "S": true, "1": true, "sí": true, "NO": false, "N": false, "0": false} {
		ps, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{fila(2, map[string]string{"nacio_en_extranjero": valor})})
		if len(errs) > 0 || ps[0].NacioEnExtranjero != esperado {
			t.Errorf("%q: esperaba %v, obtuve %+v %s", valor, esperado, ps, resumen(errs))
		}
	}
}

// Un caso por código de contracts/plantilla-padron.md (RN-022).
func TestUnErrorPorCodigo(t *testing.T) {
	casos := []struct {
		cambios  map[string]string
		esperado string
	}{
		{map[string]string{"proceso": "2026-I"}, "proceso:PROCESO_DISTINTO"},
		{map[string]string{"numero_documento": "1234567"}, "numero_documento:DOCUMENTO_INVALIDO"},
		{map[string]string{"numero_documento": "1234567A"}, "numero_documento:DOCUMENTO_INVALIDO"},
		{map[string]string{"tipo_documento": "CE", "numero_documento": "X1234567"}, "numero_documento:DOCUMENTO_INVALIDO"},
		{map[string]string{"tipo_documento": "CE", "numero_documento": "X1234567890AB"}, "numero_documento:DOCUMENTO_INVALIDO"},
		{map[string]string{"tipo_documento": "PASAPORTE"}, "tipo_documento:DOCUMENTO_INVALIDO"},
		{map[string]string{"nombres": ""}, "nombres:CAMPO_VACIO"},
		{map[string]string{"apellido_paterno": "", "apellido_materno": ""}, "apellido_paterno:CAMPO_VACIO"},
		{map[string]string{"profesion": "MEDICINA_VETERINARIA"}, "profesion:PROFESION_NO_ADMITIDA"},
		{map[string]string{"nota": "20.5"}, "nota:NOTA_FUERA_DE_RANGO"},
		{map[string]string{"nota": "-1"}, "nota:NOTA_FUERA_DE_RANGO"},
		{map[string]string{"nota": "14.12345"}, "nota:NOTA_FUERA_DE_RANGO"},
		{map[string]string{"nota": "catorce"}, "nota:NOTA_FUERA_DE_RANGO"},
		{map[string]string{"nacio_en_extranjero": "TAL VEZ"}, "nacio_en_extranjero:VALOR_NO_BOOLEANO"},
		{map[string]string{"nacio_en_extranjero": ""}, "nacio_en_extranjero:CAMPO_VACIO"},
	}
	for _, c := range casos {
		ps, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{fila(5, c.cambios)})
		if got := resumen(errs); got != "5:"+c.esperado {
			t.Errorf("%v: esperaba 5:%s, obtuve [%s]", c.cambios, c.esperado, got)
		}
		if len(ps) != 0 {
			t.Errorf("%v: un registro con error no se incorpora", c.cambios)
		}
	}
	// Las notas límite del rango son válidas.
	for _, n := range []string{"0", "20", "20.0000"} {
		if _, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{fila(2, map[string]string{"nota": n})}); len(errs) > 0 {
			t.Errorf("nota %s: %s", n, resumen(errs))
		}
	}
}

// RN-023: duplicado en la misma profesión; admitido en profesiones distintas.
func TestDuplicadoPorProfesion(t *testing.T) {
	_, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil), fila(3, map[string]string{"nota": "11"}), fila(4, map[string]string{"profesion": "ENFERMERIA"}),
	})
	if got := resumen(errs); got != "2:numero_documento:DUPLICADO,3:numero_documento:DUPLICADO" {
		t.Fatalf("duplicado: %s", got)
	}
}

// RN-049: la misma persona en dos profesiones con datos distintos da error en ambas filas.
func TestPersonaInconsistente(t *testing.T) {
	_, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil),
		fila(3, map[string]string{"profesion": "ENFERMERIA", "nombres": "ANA MARÍA"}),
	})
	if got := resumen(errs); got != "2:numero_documento:PERSONA_INCONSISTENTE,3:numero_documento:PERSONA_INCONSISTENTE" {
		t.Fatalf("nombres distintos: %s", got)
	}
	_, errs = Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil),
		fila(3, map[string]string{"profesion": "ENFERMERIA", "nacio_en_extranjero": "SI"}),
	})
	if got := resumen(errs); !strings.Contains(got, "PERSONA_INCONSISTENTE") {
		t.Fatalf("condición de nacido en el extranjero distinta: %s", got)
	}
	// Una fila con otro error no genera además una inconsistencia en cascada.
	_, errs = Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil),
		fila(3, map[string]string{"profesion": "ENFERMERIA", "nombres": ""}),
	})
	if got := resumen(errs); got != "3:nombres:CAMPO_VACIO" {
		t.Fatalf("sin cascada: %s", got)
	}
}

// RN-018: una columna adicional rechaza el archivo completo.
func TestColumnaExtra(t *testing.T) {
	contenido, err := os.ReadFile(filepath.Join("..", "..", "testdata", "padron_columna_extra.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if _, e := carga.Leer("padron_columna_extra.csv", contenido, Columnas); e == nil || e.Codigo != "COLUMNAS_INCORRECTAS" {
		t.Fatalf("esperaba COLUMNAS_INCORRECTAS, obtuve %v", e)
	}
}

// RN-013 y RN-026: nacio_en_extranjero entra en la forma canónica; la nota se compara por valor y
// los nombres tal como vienen.
func TestFormaCanonica(t *testing.T) {
	huella := func(cambios map[string]string) string {
		ps, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{fila(2, cambios)})
		if len(errs) > 0 {
			t.Fatal(resumen(errs))
		}
		texto, err := proceso.CanonicoPadron(Canonicos(ps))
		if err != nil {
			t.Fatal(err)
		}
		return proceso.Huella(texto)
	}
	base := huella(nil)
	if huella(map[string]string{"nota": "14,25"}) != base {
		t.Error("14.2500 y 14,25 deben coincidir")
	}
	if huella(map[string]string{"nacio_en_extranjero": "SI"}) == base {
		t.Error("la condición de nacido en el extranjero debe cambiar la huella")
	}
	if huella(map[string]string{"apellido_paterno": "Quispe"}) == base {
		t.Error("QUISPE y Quispe no deben coincidir")
	}
}
