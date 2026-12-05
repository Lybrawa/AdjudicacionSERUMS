package proceso

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDecimalCanonico(t *testing.T) {
	casos := map[string]string{
		"14.2500": "14.25", "14,2500": "14.25", "14.0": "14", "014.50": "14.5",
		"0.70": "0.7", "0": "0", "20": "20", "-0.0": "0", "1E1": "10",
	}
	for entrada, esperado := range casos {
		got, err := DecimalCanonico(entrada)
		if err != nil || got != esperado {
			t.Errorf("DecimalCanonico(%q) = %q, %v; esperaba %q", entrada, got, err, esperado)
		}
	}
	if _, err := DecimalCanonico("abc"); err == nil {
		t.Error("un valor no numérico debe dar error")
	}
}

func padronDePrueba() []PostulanteCanon {
	return []PostulanteCanon{
		{TipoDocumento: "DNI", NumeroDocumento: "90000002", ApellidoPaterno: "QUISPE", Nombres: "ANA", ProfesionCodigo: "MEDICINA", Nota: "14.2500", NacioEnExtranjero: false},
		{TipoDocumento: "CE", NumeroDocumento: "X12345678", ApellidoPaterno: "PEREZ", Nombres: "JUAN", ProfesionCodigo: "ENFERMERIA", Nota: "12.7", NacioEnExtranjero: true},
		{TipoDocumento: "DNI", NumeroDocumento: "90000002", ApellidoPaterno: "QUISPE", Nombres: "ANA", ProfesionCodigo: "ENFERMERIA", Nota: "11", NacioEnExtranjero: false},
	}
}

func TestCanonicoPadronIgualEnOtroOrden(t *testing.T) {
	a := padronDePrueba()
	b := []PostulanteCanon{a[2], a[0], a[1]}
	ca, err := CanonicoPadron(a)
	if err != nil {
		t.Fatal(err)
	}
	cb, _ := CanonicoPadron(b)
	if ca != cb || Huella(ca) != Huella(cb) {
		t.Fatal("los mismos registros en otro orden deben dar la misma forma canónica y huella")
	}
	lineas := strings.Split(strings.TrimSuffix(ca, "\n"), "\n")
	if !strings.HasSuffix(ca, "\n") || len(lineas) != 3 {
		t.Fatalf("cada línea debe terminar en \\n: %q", ca)
	}
	// Orden por numero_documento y luego profesion_codigo.
	esperada := "DNI|90000002|QUISPE||ANA|ENFERMERIA|11|false"
	if lineas[0] != esperada {
		t.Fatalf("primera línea %q; esperaba %q", lineas[0], esperada)
	}
	if lineas[1] != "DNI|90000002|QUISPE||ANA|MEDICINA|14.25|false" {
		t.Fatalf("la nota debe ir con punto y sin ceros sobrantes: %q", lineas[1])
	}
	if lineas[2] != "CE|X12345678|PEREZ||JUAN|ENFERMERIA|12.7|true" {
		t.Fatalf("booleano true: %q", lineas[2])
	}
}

func TestCanonicoTextoEnNFC(t *testing.T) {
	nfd := padronDePrueba()[:1]
	nfd[0].Nombres = "MARI\u0301A" // I + tilde combinada
	nfc := padronDePrueba()[:1]
	nfc[0].Nombres = "MARÍA"
	a, _ := CanonicoPadron(nfd)
	b, _ := CanonicoPadron(nfc)
	if a != b {
		t.Fatalf("el texto debe normalizarse a NFC: %q vs %q", a, b)
	}
}

func TestCanonicoSeparadorEscapado(t *testing.T) {
	p := padronDePrueba()[:1]
	p[0].Nombres = `A|B\C`
	c, _ := CanonicoPadron(p)
	if !strings.Contains(c, `A\|B\\C`) {
		t.Fatalf("el separador y la barra invertida deben escaparse: %q", c)
	}
}

func TestCanonicoOferta(t *testing.T) {
	a := []PlazaCanon{
		{InstitucionID: "DIRESA-AYACUCHO", CodigoRenipress: "00003372", Ubigeo: "050101", ProfesionCodigo: "MEDICINA", Modalidad: "REMUNERADA", GradoDificultad: "GD-3", Cantidad: 1},
		{InstitucionID: "DIRESA-AYACUCHO", CodigoRenipress: "00003372", Ubigeo: "050101", ProfesionCodigo: "ENFERMERIA", Modalidad: "EQUIVALENTE", GradoDificultad: "GD-3", Cantidad: 2},
		{InstitucionID: "ESSALUD", CodigoRenipress: "00001000", Ubigeo: "150101", ProfesionCodigo: "MEDICINA", Modalidad: "REMUNERADA", GradoDificultad: "GD-1", Cantidad: 3},
	}
	b := []PlazaCanon{a[1], a[2], a[0]}
	ca, cb := CanonicoOferta(a), CanonicoOferta(b)
	if ca != cb {
		t.Fatal("la oferta en otro orden debe dar la misma forma canónica")
	}
	esperado := "ESSALUD|00001000|150101|MEDICINA|REMUNERADA|GD-1|3\n" +
		"DIRESA-AYACUCHO|00003372|050101|ENFERMERIA|EQUIVALENTE|GD-3|2\n" +
		"DIRESA-AYACUCHO|00003372|050101|MEDICINA|REMUNERADA|GD-3|1\n"
	if ca != esperado {
		t.Fatalf("forma canónica de la oferta:\n%s\nesperaba:\n%s", ca, esperado)
	}
}

func TestCanonicoConfiguracion(t *testing.T) {
	ini := time.Date(2026, 12, 1, 8, 0, 0, 0, time.FixedZone("PET", -5*3600))
	reglas := []ReglaCanon{
		{Clave: "peso_promedio_ponderado", Valor: json.RawMessage(`0.30`), Norma: "Instructivo 2026-II"},
		{Clave: "bonificaciones", Valor: json.RawMessage(`[]`), Norma: "DS 005-97-SA"},
		{Clave: "criterio_desempate", Valor: json.RawMessage(`{"b": 2, "a": "fecha"}`), Norma: "N"},
	}
	hitos := []HitoCanon{
		{Hito: "inscripcion", Inicio: ini, Fin: ini.Add(48 * time.Hour)},
		{Hito: "adjudicacion", Inicio: ini.Add(72 * time.Hour), Fin: ini.Add(96 * time.Hour)},
	}
	a, err := CanonicoConfiguracion(reglas, hitos)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := CanonicoConfiguracion([]ReglaCanon{reglas[2], reglas[0], reglas[1]}, []HitoCanon{hitos[1], hitos[0]})
	if a != b {
		t.Fatal("la configuración en otro orden debe dar la misma forma canónica")
	}
	esperado := "bonificaciones|[]|DS 005-97-SA\n" +
		`criterio_desempate|{"a":"fecha","b":2}|N` + "\n" +
		"peso_promedio_ponderado|0.3|Instructivo 2026-II\n" +
		"adjudicacion|2026-12-04T13:00:00Z|2026-12-05T13:00:00Z\n" +
		"inscripcion|2026-12-01T13:00:00Z|2026-12-03T13:00:00Z\n"
	if a != esperado {
		t.Fatalf("forma canónica de la configuración:\n%s\nesperaba:\n%s", a, esperado)
	}
	if len(Huella(a)) != 64 {
		t.Fatal("la huella es SHA-256 en hexadecimal")
	}
}
