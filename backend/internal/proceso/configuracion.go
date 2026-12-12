package proceso

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

// Tipos de valor de las claves de regla (catálogo clave_regla).
const (
	TipoDecimal       = "decimal"
	TipoEntero        = "entero"
	TipoLista         = "lista"
	TipoListaOrdenada = "lista_ordenada"
)

// FasesAdmitidas son las modalidades de adjudicación (RN-007).
var FasesAdmitidas = map[string]bool{"REMUNERADA": true, "EQUIVALENTE": true}

// Etapas del cronograma (catálogo hito_catalogo, RN-048).
const (
	EtapaAdjudicacionRemunerada  = "ADJUDICACION_REMUNERADA"
	EtapaAdjudicacionEquivalente = "ADJUDICACION_EQUIVALENTE"
)

// faseDeEtapa dice qué fase exige los hitos de cada etapa de adjudicación.
var faseDeEtapa = map[string]string{
	EtapaAdjudicacionRemunerada:  "REMUNERADA",
	EtapaAdjudicacionEquivalente: "EQUIVALENTE",
}

// ClaveRegla es una fila del catálogo de reglas configurables.
type ClaveRegla struct {
	Clave       string `json:"clave"`
	TipoValor   string `json:"tipo_valor"`
	Obligatoria bool   `json:"obligatoria"`
	Descripcion string `json:"descripcion,omitempty"`
}

// HitoCatalogo es una actividad del cronograma oficial (db/seed/hitos_cronograma.csv, RN-048).
type HitoCatalogo struct {
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Etapa       string `json:"etapa"`
	Orden       int    `json:"orden"`
	Obligatorio bool   `json:"obligatorio"`
}

// Catalogo reúne lo que la validación necesita de los catálogos.
type Catalogo struct {
	Claves      map[string]ClaveRegla
	Profesiones map[string]bool
	// Hitos en el orden del cronograma.
	Hitos []HitoCatalogo
}

func (c Catalogo) hito(codigo string) (HitoCatalogo, bool) {
	for _, h := range c.Hitos {
		if h.Codigo == codigo {
			return h, true
		}
	}
	return HitoCatalogo{}, false
}

// Regla es un valor de la configuración con la norma que lo sustenta (RN-003).
type Regla struct {
	Clave string          `json:"clave"`
	Valor json.RawMessage `json:"valor"`
	Norma string          `json:"norma"`
}

// Hito es una etapa del cronograma.
type Hito struct {
	Hito   string    `json:"hito"`
	Inicio time.Time `json:"inicio"`
	Fin    time.Time `json:"fin"`
}

// ConfiguracionEntrada es lo que envía el usuario al guardar una versión.
type ConfiguracionEntrada struct {
	Motivo     string  `json:"motivo,omitempty"`
	Reglas     []Regla `json:"reglas"`
	Cronograma []Hito  `json:"cronograma"`
}

// Configuracion es una versión guardada.
type Configuracion struct {
	ConfiguracionEntrada
	ID        string    `json:"-"`
	Numero    int       `json:"numero"`
	Completa  bool      `json:"completa"`
	Faltantes []string  `json:"faltantes,omitempty"`
	Origen    string    `json:"-"`
	CreadoPor string    `json:"creado_por"`
	CreadoEn  time.Time `json:"creado_en"`
}

// ErrorConfiguracion señala un campo inválido.
type ErrorConfiguracion struct {
	Campo  string
	Motivo string
}

func (e ErrorConfiguracion) String() string { return e.Campo + ": " + e.Motivo }

// RechazoConfiguracion convierte los errores en un 422 CONFIGURACION_INVALIDA.
func RechazoConfiguracion(errs []ErrorConfiguracion) *Rechazo {
	r := Invalido("CONFIGURACION_INVALIDA", "La configuración tiene valores inválidos")
	for _, e := range errs {
		r.Faltantes = append(r.Faltantes, e.String())
	}
	return r
}

// NumeroRegla interpreta el valor JSON de una regla numérica.
func NumeroRegla(raw json.RawMessage) (*big.Rat, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	n, ok := v.(json.Number)
	if !ok {
		return nil, false
	}
	return new(big.Rat).SetString(n.String())
}

// ListaTextos interpreta el valor JSON de una regla de tipo lista.
func ListaTextos(raw json.RawMessage) ([]string, bool) {
	var v []any
	if err := json.Unmarshal(raw, &v); err != nil || v == nil {
		return nil, false
	}
	out := make([]string, 0, len(v))
	for _, x := range v {
		s, ok := x.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func repetido(xs []string) (string, bool) {
	vistos := map[string]bool{}
	for _, x := range xs {
		if vistos[x] {
			return x, true
		}
		vistos[x] = true
	}
	return "", false
}

// Validar comprueba cada regla según su tipo y las reglas de negocio entre claves. Una
// configuración parcial es válida: lo que falta lo dice Faltantes. numeroVersion es el número
// que tendrá la versión (el motivo es obligatorio desde la 2).
func Validar(cat Catalogo, e ConfiguracionEntrada, numeroVersion int) []ErrorConfiguracion {
	var errs []ErrorConfiguracion
	mal := func(campo, motivo string, args ...any) {
		errs = append(errs, ErrorConfiguracion{Campo: campo, Motivo: fmt.Sprintf(motivo, args...)})
	}
	if numeroVersion >= 2 && strings.TrimSpace(e.Motivo) == "" {
		mal("motivo", "es obligatorio desde la versión 2")
	}

	numeros := map[string]*big.Rat{}
	vistas := map[string]bool{}
	for _, r := range e.Reglas {
		k, ok := cat.Claves[r.Clave]
		if !ok {
			mal(r.Clave, "no es una clave de regla conocida")
			continue
		}
		if vistas[r.Clave] {
			mal(r.Clave, "está repetida")
			continue
		}
		vistas[r.Clave] = true
		if len(strings.TrimSpace(r.Norma)) < 3 {
			mal(r.Clave, "falta la norma que sustenta la regla")
		}
		if len(bytes.TrimSpace(r.Valor)) == 0 {
			mal(r.Clave, "falta el valor")
			continue
		}
		switch k.TipoValor {
		case TipoDecimal:
			n, ok := NumeroRegla(r.Valor)
			if !ok {
				mal(r.Clave, "debe ser un número")
				continue
			}
			numeros[r.Clave] = n
		case TipoEntero:
			n, ok := NumeroRegla(r.Valor)
			if !ok || !n.IsInt() {
				mal(r.Clave, "debe ser un número entero")
				continue
			}
			numeros[r.Clave] = n
		case TipoLista, TipoListaOrdenada:
			xs, ok := ListaTextos(r.Valor)
			if !ok {
				mal(r.Clave, "debe ser una lista de textos no vacíos")
				continue
			}
			if x, rep := repetido(xs); rep {
				mal(r.Clave, "el elemento %q está repetido", x)
			}
			if k.TipoValor == TipoListaOrdenada && len(xs) == 0 {
				mal(r.Clave, "debe tener al menos un elemento")
			}
			switch r.Clave {
			case "fases":
				for _, x := range xs {
					if !FasesAdmitidas[x] {
						mal(r.Clave, "%q no es una fase; solo REMUNERADA o EQUIVALENTE", x)
					}
				}
			case "profesiones_admitidas":
				for _, x := range xs {
					if !cat.Profesiones[x] {
						mal(r.Clave, "%q no está en el catálogo de profesiones", x)
					}
				}
			}
		}
	}

	cero, uno := new(big.Rat), big.NewRat(1, 1)
	entre := func(clave string, min, max *big.Rat, texto string) {
		if n, ok := numeros[clave]; ok && (min != nil && n.Cmp(min) < 0 || max != nil && n.Cmp(max) > 0) {
			mal(clave, "%s", texto)
		}
	}
	entre("peso_evaluacion", cero, uno, "debe estar entre 0 y 1")
	entre("peso_promedio_ponderado", cero, uno, "debe estar entre 0 y 1")
	entre("decimales_puntaje", cero, big.NewRat(10, 1), "debe estar entre 0 y 10")
	entre("tiempo_turno_segundos", big.NewRat(10, 1), nil, "debe ser al menos 10 segundos")
	entre("numero_llamados", uno, nil, "debe ser al menos 1")
	entre("intentos_por_turno", uno, nil, "debe ser al menos 1")
	pe, ok1 := numeros["peso_evaluacion"]
	pp, ok2 := numeros["peso_promedio_ponderado"]
	if ok1 && ok2 && new(big.Rat).Add(pe, pp).Cmp(uno) != 0 {
		mal("peso_evaluacion", "peso_evaluacion + peso_promedio_ponderado debe sumar 1")
	}
	nmin, ok1 := numeros["nota_minima"]
	nmax, ok2 := numeros["nota_maxima"]
	if ok1 && ok2 && nmin.Cmp(nmax) >= 0 {
		mal("nota_minima", "debe ser menor que nota_maxima")
	}

	hitos := map[string]bool{}
	for _, h := range e.Cronograma {
		campo := "hito:" + h.Hito
		_, conocido := cat.hito(h.Hito)
		switch {
		case !conocido:
			mal(campo, "no es un hito del catálogo del cronograma (GET /hitos-cronograma)")
		case hitos[h.Hito]:
			mal(campo, "está repetido")
		case h.Inicio.IsZero() || h.Fin.IsZero() || !h.Inicio.Before(h.Fin):
			mal(campo, "el inicio debe ser anterior al fin")
		}
		hitos[h.Hito] = true
	}
	return errs
}

// Faltantes dice qué le falta a una configuración válida para estar completa: todas las claves
// obligatorias con su norma, al menos una profesión admitida y todos los hitos (RN-002 a RN-006).
func Faltantes(cat Catalogo, e ConfiguracionEntrada) []string {
	presentes := map[string]Regla{}
	for _, r := range e.Reglas {
		presentes[r.Clave] = r
	}
	claves := make([]string, 0, len(cat.Claves))
	for k := range cat.Claves {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	var f []string
	for _, k := range claves {
		r, ok := presentes[k]
		switch {
		case !cat.Claves[k].Obligatoria:
		case !ok:
			f = append(f, "Falta la regla "+k)
		case strings.TrimSpace(r.Norma) == "":
			f = append(f, "Falta la norma de la regla "+k)
		}
	}
	if r, ok := presentes["profesiones_admitidas"]; ok {
		if xs, _ := ListaTextos(r.Valor); len(xs) == 0 {
			f = append(f, "Falta al menos una profesión admitida")
		}
	}
	// Fases declaradas; sin la regla `fases` se exigen las dos.
	fases := map[string]bool{"REMUNERADA": true, "EQUIVALENTE": true}
	if r, ok := presentes["fases"]; ok {
		if xs, valida := ListaTextos(r.Valor); valida {
			fases = map[string]bool{}
			for _, x := range xs {
				fases[x] = true
			}
		}
	}
	hitos := map[string]bool{}
	for _, h := range e.Cronograma {
		hitos[h.Hito] = true
	}
	for _, h := range cat.Hitos {
		if !h.Obligatorio || hitos[h.Codigo] {
			continue
		}
		if fase, deFase := faseDeEtapa[h.Etapa]; deFase && !fases[fase] {
			continue
		}
		f = append(f, "Falta el hito "+h.Codigo+" del cronograma ("+h.Nombre+")")
	}
	return f
}

// cronogramaDeEjemplo: código, días desde el 17 de agosto de 2026 y duración en días. Fechas
// sintéticas, en el orden del catálogo.
var cronogramaDeEjemplo = []struct {
	hito        string
	desde, dias int
}{
	{"CONVOCATORIA", 0, 1}, {"PUBLICACION_CRONOGRAMA", 0, 1}, {"PUBLICACION_INSTRUCTIVO", 0, 1},
	{"PUBLICACION_OFERTA", 1, 1}, {"INSCRIPCION", 2, 7}, {"REVISION_INSCRIPCIONES", 9, 5},
	{"PUBLICACION_APTOS_OBSERVADOS", 15, 1}, {"SUBSANACION_OBSERVACIONES", 17, 2},
	{"PUBLICACION_APTOS_NO_APTOS", 22, 1}, {"PUBLICACION_APTOS_REMUNERADA", 23, 1},
	{"PUBLICACION_PROGRAMA_REMUNERADA", 24, 1}, {"ADJUDICACION_REMUNERADA", 28, 3},
	{"PUBLICACION_ADJUDICADOS_REMUNERADA", 31, 1}, {"PUBLICACION_APTOS_EQUIVALENTE", 32, 1},
	{"PUBLICACION_PROGRAMA_EQUIVALENTE", 33, 1}, {"ADJUDICACION_EQUIVALENTE", 35, 2},
	{"PUBLICACION_ADJUDICADOS_EQUIVALENTE", 37, 1}, {"INICIO_SERUMS", 45, 1},
	{"PRESENTACION_DOCUMENTOS", 45, 5}, {"INDUCCION_INSTITUCIONES", 46, 2},
	{"INDUCCION_SECTOR_EDUCACION", 47, 2}, {"INDUCCION_NACIONAL", 48, 2}, {"INDUCCION_REGIONAL", 50, 3},
	{"DESPLAZAMIENTO", 53, 4}, {"INDUCCION_REDES", 55, 3}, {"INICIO_ACTIVIDADES", 58, 1},
}

// ConfiguracionDeEjemplo es la configuración sintética del 2026-II que usan las pruebas y el
// entorno de demostración (RN-004: pesos 0,70 y 0,30 con 4 decimales).
func ConfiguracionDeEjemplo() ConfiguracionEntrada {
	norma := func(n int) string {
		return fmt.Sprintf("Instructivo SERUMS 2026-II (ejemplo sintético), numeral %d", n)
	}
	regla := func(clave, valor string, n int) Regla {
		return Regla{Clave: clave, Valor: json.RawMessage(valor), Norma: norma(n)}
	}
	// 08:00 en Lima (UTC-5) del día de inicio hasta las 18:00 del último día.
	base := time.Date(2026, time.August, 17, 13, 0, 0, 0, time.UTC)
	cronograma := make([]Hito, 0, len(cronogramaDeEjemplo))
	for _, c := range cronogramaDeEjemplo {
		inicio := base.AddDate(0, 0, c.desde)
		cronograma = append(cronograma, Hito{Hito: c.hito, Inicio: inicio, Fin: inicio.AddDate(0, 0, c.dias-1).Add(10 * time.Hour)})
	}
	return ConfiguracionEntrada{
		Cronograma: cronograma,
		Reglas: []Regla{
			regla("peso_evaluacion", "0.70", 1),
			regla("peso_promedio_ponderado", "0.30", 1),
			regla("decimales_puntaje", "4", 2),
			regla("bonificaciones", `[]`, 3), // RN-005: desde 2026-II no hay bonificaciones
			regla("criterio_desempate", `["NOTA_EVALUACION","PROMEDIO_PONDERADO","FECHA_DE_INSCRIPCION"]`, 4),
			regla("numero_llamados", "3", 5),
			regla("intentos_por_turno", "2", 5),
			regla("tiempo_turno_segundos", "60", 5),
			regla("fases", `["REMUNERADA","EQUIVALENTE"]`, 6),
			regla("nota_minima", "0", 7),
			regla("nota_maxima", "20", 7),
			regla("profesiones_admitidas", `["MEDICINA","ENFERMERIA","OBSTETRICIA","ODONTOLOGIA","QUIMICO_FARMACEUTICO","NUTRICION","PSICOLOGIA","BIOLOGIA"]`, 8),
		},
	}
}
