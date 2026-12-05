package proceso

import (
	"encoding/csv"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	esquema "serums/backend/db"
)

// hitosDeSemilla lee el catálogo de hitos real de db/seed/hitos_cronograma.csv (RN-048).
func hitosDeSemilla() []HitoCatalogo {
	f, err := esquema.Semillas.Open("seed/hitos_cronograma.csv")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		panic(err)
	}
	var hs []HitoCatalogo
	for _, fila := range filas[1:] {
		orden, _ := strconv.Atoi(fila[3])
		hs = append(hs, HitoCatalogo{Codigo: fila[0], Nombre: fila[1], Etapa: fila[2], Orden: orden, Obligatorio: fila[4] == "true"})
	}
	return hs
}

func sinHito(e ConfiguracionEntrada, hito string) ConfiguracionEntrada {
	copia := e
	copia.Cronograma = nil
	for _, h := range e.Cronograma {
		if h.Hito != hito {
			copia.Cronograma = append(copia.Cronograma, h)
		}
	}
	return copia
}

// catalogoPrueba reproduce db/seed/claves_regla.csv, parte de profesiones.csv y los hitos.
func catalogoPrueba() Catalogo {
	c := Catalogo{Claves: map[string]ClaveRegla{}, Profesiones: map[string]bool{}, Hitos: hitosDeSemilla()}
	for _, k := range []ClaveRegla{
		{Clave: "peso_evaluacion", TipoValor: TipoDecimal, Obligatoria: true},
		{Clave: "peso_promedio_ponderado", TipoValor: TipoDecimal, Obligatoria: true},
		{Clave: "decimales_puntaje", TipoValor: TipoEntero, Obligatoria: true},
		{Clave: "bonificaciones", TipoValor: TipoLista, Obligatoria: true},
		{Clave: "criterio_desempate", TipoValor: TipoListaOrdenada, Obligatoria: true},
		{Clave: "numero_llamados", TipoValor: TipoEntero, Obligatoria: true},
		{Clave: "intentos_por_turno", TipoValor: TipoEntero, Obligatoria: true},
		{Clave: "tiempo_turno_segundos", TipoValor: TipoEntero, Obligatoria: true},
		{Clave: "fases", TipoValor: TipoListaOrdenada, Obligatoria: true},
		{Clave: "nota_minima", TipoValor: TipoDecimal, Obligatoria: true},
		{Clave: "nota_maxima", TipoValor: TipoDecimal, Obligatoria: true},
		{Clave: "profesiones_admitidas", TipoValor: TipoLista, Obligatoria: true},
	} {
		c.Claves[k.Clave] = k
	}
	for _, p := range []string{"MEDICINA", "ENFERMERIA", "OBSTETRICIA", "ODONTOLOGIA",
		"QUIMICO_FARMACEUTICO", "NUTRICION", "PSICOLOGIA", "BIOLOGIA", "MEDICINA_VETERINARIA"} {
		c.Profesiones[p] = true
	}
	return c
}

func conValor(e ConfiguracionEntrada, clave, valor string) ConfiguracionEntrada {
	copia := e
	copia.Reglas = append([]Regla(nil), e.Reglas...)
	for i := range copia.Reglas {
		if copia.Reglas[i].Clave == clave {
			copia.Reglas[i].Valor = json.RawMessage(valor)
			return copia
		}
	}
	copia.Reglas = append(copia.Reglas, Regla{Clave: clave, Valor: json.RawMessage(valor), Norma: "Norma de prueba"})
	return copia
}

func sinRegla(e ConfiguracionEntrada, clave string) ConfiguracionEntrada {
	copia := e
	copia.Reglas = nil
	for _, r := range e.Reglas {
		if r.Clave != clave {
			copia.Reglas = append(copia.Reglas, r)
		}
	}
	return copia
}

func campos(errs []ErrorConfiguracion) string {
	var b []string
	for _, e := range errs {
		b = append(b, e.Campo)
	}
	return strings.Join(b, ",")
}

func exigeError(t *testing.T, errs []ErrorConfiguracion, campo string) {
	t.Helper()
	for _, e := range errs {
		if e.Campo == campo {
			return
		}
	}
	t.Fatalf("esperaba un error en %q; errores: [%s]", campo, campos(errs))
}

// RN-004, RN-005: la configuración del 2026-II del instructivo es válida y completa.
func TestConfiguracionDelInstructivoEsValidaYCompleta(t *testing.T) {
	e := ConfiguracionDeEjemplo()
	if errs := Validar(catalogoPrueba(), e, 1); len(errs) > 0 {
		t.Fatalf("la configuración de ejemplo debe ser válida: %v", errs)
	}
	if f := Faltantes(catalogoPrueba(), e); len(f) > 0 {
		t.Fatalf("la configuración de ejemplo debe estar completa: %v", f)
	}
	// RN-005: sin bonificaciones también es válida.
	if errs := Validar(catalogoPrueba(), conValor(e, "bonificaciones", "[]"), 1); len(errs) > 0 {
		t.Fatalf("bonificaciones vacía debe ser válida: %v", errs)
	}
}

func TestValidarTipoDeCadaValor(t *testing.T) {
	base := ConfiguracionDeEjemplo()
	casos := []struct{ clave, valor string }{
		{"peso_evaluacion", `"0.7"`},        // decimal como texto
		{"decimales_puntaje", `4.5`},        // entero con decimales
		{"decimales_puntaje", `"4"`},        // entero como texto
		{"bonificaciones", `"ninguna"`},     // lista que no es lista
		{"bonificaciones", `[1]`},           // lista de números
		{"criterio_desempate", `[]`},        // lista ordenada vacía
		{"criterio_desempate", `["A","A"]`}, // repetidos
		{"fases", `["REMUNERADA","OTRA"]`},  // RN-007
		{"profesiones_admitidas", `["ASTRONOMIA"]`},
	}
	for _, c := range casos {
		exigeError(t, Validar(catalogoPrueba(), conValor(base, c.clave, c.valor), 1), c.clave)
	}
	exigeError(t, Validar(catalogoPrueba(), conValor(base, "clave_inventada", `1`), 1), "clave_inventada")
}

func TestValidarReglasDeNegocio(t *testing.T) {
	base := ConfiguracionDeEjemplo()
	cat := catalogoPrueba()

	// Los pesos deben sumar exactamente 1 (aritmética decimal, no binaria).
	exigeError(t, Validar(cat, conValor(base, "peso_evaluacion", `0.75`), 1), "peso_evaluacion")
	if errs := Validar(cat, conValor(conValor(base, "peso_evaluacion", `0.1`), "peso_promedio_ponderado", `0.9`), 1); len(errs) > 0 {
		t.Fatalf("0.1 + 0.9 = 1 debe ser válido: %v", errs)
	}
	exigeError(t, Validar(cat, conValor(base, "nota_minima", `20`), 1), "nota_minima")
	exigeError(t, Validar(cat, conValor(base, "tiempo_turno_segundos", `9`), 1), "tiempo_turno_segundos")
	exigeError(t, Validar(cat, conValor(base, "numero_llamados", `0`), 1), "numero_llamados")
	exigeError(t, Validar(cat, conValor(base, "intentos_por_turno", `0`), 1), "intentos_por_turno")
	if errs := Validar(cat, conValor(base, "tiempo_turno_segundos", `10`), 1); len(errs) > 0 {
		t.Fatalf("10 segundos es el mínimo admitido: %v", errs)
	}
}

// RN-003: cada regla lleva su norma.
func TestNormaObligatoria(t *testing.T) {
	e := ConfiguracionDeEjemplo()
	e.Reglas = append([]Regla(nil), e.Reglas...)
	e.Reglas[0].Norma = "  "
	exigeError(t, Validar(catalogoPrueba(), e, 1), e.Reglas[0].Clave)
}

// RN-015: desde la versión 2 el cambio exige motivo.
func TestMotivoDesdeLaVersion2(t *testing.T) {
	e := ConfiguracionDeEjemplo()
	e.Motivo = ""
	if errs := Validar(catalogoPrueba(), e, 1); len(errs) > 0 {
		t.Fatalf("la versión 1 no exige motivo: %v", errs)
	}
	exigeError(t, Validar(catalogoPrueba(), e, 2), "motivo")
	e.Motivo = "Ajuste del tiempo de turno"
	if errs := Validar(catalogoPrueba(), e, 2); len(errs) > 0 {
		t.Fatalf("con motivo la versión 2 es válida: %v", errs)
	}
}

func TestHitosDelCronograma(t *testing.T) {
	e := ConfiguracionDeEjemplo()
	e.Cronograma = append([]Hito(nil), e.Cronograma...)
	e.Cronograma[0].Fin = e.Cronograma[0].Inicio
	exigeError(t, Validar(catalogoPrueba(), e, 1), "hito:"+e.Cronograma[0].Hito)

	e = ConfiguracionDeEjemplo()
	e.Cronograma = append(e.Cronograma, Hito{Hito: "FIESTA", Inicio: time.Now(), Fin: time.Now().Add(time.Hour)})
	exigeError(t, Validar(catalogoPrueba(), e, 1), "hito:FIESTA")

	e = ConfiguracionDeEjemplo()
	e.Cronograma = append(e.Cronograma, e.Cronograma[0])
	exigeError(t, Validar(catalogoPrueba(), e, 1), "hito:"+e.Cronograma[0].Hito)
}

// RN-002 a RN-006: una configuración parcial se puede guardar, pero no está completa.
func TestConfiguracionIncompletaIndicaQueFalta(t *testing.T) {
	e := sinRegla(ConfiguracionDeEjemplo(), "nota_maxima")
	e = conValor(e, "profesiones_admitidas", `[]`)
	e = sinHito(e, "ADJUDICACION_EQUIVALENTE")
	if errs := Validar(catalogoPrueba(), e, 1); len(errs) > 0 {
		t.Fatalf("una configuración parcial debe poder guardarse: %v", errs)
	}
	f := strings.Join(Faltantes(catalogoPrueba(), e), "\n")
	for _, esperado := range []string{"nota_maxima", "profesión admitida", "ADJUDICACION_EQUIVALENTE"} {
		if !strings.Contains(f, esperado) {
			t.Errorf("faltantes debe mencionar %q; obtuve:\n%s", esperado, f)
		}
	}
}

// RN-048: los hitos de inicio e inducción son opcionales.
func TestHitosOpcionalesNoHacenFalta(t *testing.T) {
	e := ConfiguracionDeEjemplo()
	for _, h := range hitosDeSemilla() {
		if !h.Obligatorio {
			e = sinHito(e, h.Codigo)
		}
	}
	if f := Faltantes(catalogoPrueba(), e); len(f) > 0 {
		t.Fatalf("sin hitos opcionales la configuración sigue completa: %v", f)
	}
}

// RN-048: los hitos de una fase de adjudicación solo se exigen si esa fase está en `fases`.
func TestHitosDeFaseSegunFases(t *testing.T) {
	e := conValor(ConfiguracionDeEjemplo(), "fases", `["REMUNERADA"]`)
	for _, h := range hitosDeSemilla() {
		if h.Etapa == EtapaAdjudicacionEquivalente {
			e = sinHito(e, h.Codigo)
		}
	}
	if f := Faltantes(catalogoPrueba(), e); len(f) > 0 {
		t.Fatalf("solo con fase remunerada no se exigen los hitos equivalentes: %v", f)
	}
	e = sinHito(e, "ADJUDICACION_REMUNERADA")
	if f := strings.Join(Faltantes(catalogoPrueba(), e), "\n"); !strings.Contains(f, "ADJUDICACION_REMUNERADA") {
		t.Fatalf("la fase remunerada exige su adjudicación; faltantes: %s", f)
	}
}

// El ejemplo trae todos los hitos del catálogo, con fechas en orden.
func TestEjemploTieneTodoElCronograma(t *testing.T) {
	e := ConfiguracionDeEjemplo()
	if len(e.Cronograma) != len(hitosDeSemilla()) {
		t.Fatalf("el ejemplo debe traer los %d hitos; trae %d", len(hitosDeSemilla()), len(e.Cronograma))
	}
	for i := 1; i < len(e.Cronograma); i++ {
		if e.Cronograma[i].Inicio.Before(e.Cronograma[i-1].Inicio) {
			t.Fatalf("%s empieza antes que %s", e.Cronograma[i].Hito, e.Cronograma[i-1].Hito)
		}
	}
}
