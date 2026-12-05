package proceso

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

// Forma canónica (R-12): una línea por registro, campos en el orden de data-model.md separados por
// "|", texto en NFC, decimales con punto y sin ceros sobrantes, booleanos true/false, líneas
// ordenadas por la clave única y terminadas en "\n". Dentro de un campo, "\" y "|" se escapan.

// ReglaCanon es una regla de la configuración.
type ReglaCanon struct {
	Clave string
	Valor json.RawMessage
	Norma string
}

// HitoCanon es un hito del cronograma.
type HitoCanon struct {
	Hito   string
	Inicio time.Time
	Fin    time.Time
}

// PlazaCanon es una fila de la oferta.
type PlazaCanon struct {
	InstitucionID   string
	CodigoRenipress string
	Ubigeo          string
	ProfesionCodigo string
	Modalidad       string
	GradoDificultad string
	Cantidad        int
}

// PostulanteCanon es un registro del padrón.
type PostulanteCanon struct {
	TipoDocumento     string
	NumeroDocumento   string
	ApellidoPaterno   string
	ApellidoMaterno   string
	Nombres           string
	ProfesionCodigo   string
	Nota              string
	NacioEnExtranjero bool
}

var escapar = strings.NewReplacer(`\`, `\\`, "|", `\|`, "\n", `\n`, "\r", `\r`)

func texto(s string) string { return escapar.Replace(norm.NFC.String(s)) }

func linea(campos ...string) string { return strings.Join(campos, "|") + "\n" }

// DecimalCanonico escribe el número con punto y sin ceros sobrantes ("14.2500" → "14.25").
func DecimalCanonico(s string) (string, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	r, ok := new(big.Rat).SetString(s)
	if !ok || s == "" {
		return "", fmt.Errorf("%q no es un número", s)
	}
	if r.IsInt() {
		return r.Num().String(), nil
	}
	// Representación decimal exacta con hasta 20 decimales, sin ceros a la derecha.
	t := r.FloatString(20)
	t = strings.TrimRight(t, "0")
	t = strings.TrimSuffix(t, ".")
	if t == "-0" {
		t = "0"
	}
	return t, nil
}

// JSONCanonico reescribe un valor JSON con las claves ordenadas, sin espacios y con los números
// en forma canónica.
func JSONCanonico(v json.RawMessage) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(v))
	dec.UseNumber()
	var x any
	if err := dec.Decode(&x); err != nil {
		return "", err
	}
	var b strings.Builder
	if err := escribirJSON(&b, x); err != nil {
		return "", err
	}
	return b.String(), nil
}

func escribirJSON(b *strings.Builder, x any) error {
	switch v := x.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case json.Number:
		d, err := DecimalCanonico(v.String())
		if err != nil {
			return err
		}
		b.WriteString(d)
	case string:
		s, _ := json.Marshal(norm.NFC.String(v))
		b.Write(s)
	case []any:
		b.WriteByte('[')
		for i, e := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := escribirJSON(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case map[string]any:
		claves := make([]string, 0, len(v))
		for k := range v {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		b.WriteByte('{')
		for i, k := range claves {
			if i > 0 {
				b.WriteByte(',')
			}
			s, _ := json.Marshal(norm.NFC.String(k))
			b.Write(s)
			b.WriteByte(':')
			if err := escribirJSON(b, v[k]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("tipo JSON no admitido %T", x)
	}
	return nil
}

func fecha(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// CanonicoConfiguracion: clave|valor|norma ordenadas por clave; luego hito|inicio|fin por hito.
func CanonicoConfiguracion(reglas []ReglaCanon, hitos []HitoCanon) (string, error) {
	r := append([]ReglaCanon(nil), reglas...)
	sort.Slice(r, func(i, j int) bool { return r[i].Clave < r[j].Clave })
	h := append([]HitoCanon(nil), hitos...)
	sort.Slice(h, func(i, j int) bool { return h[i].Hito < h[j].Hito })
	var b strings.Builder
	for _, x := range r {
		v, err := JSONCanonico(x.Valor)
		if err != nil {
			return "", fmt.Errorf("regla %s: %w", x.Clave, err)
		}
		b.WriteString(linea(texto(x.Clave), texto(v), texto(x.Norma)))
	}
	for _, x := range h {
		b.WriteString(linea(texto(x.Hito), fecha(x.Inicio), fecha(x.Fin)))
	}
	return b.String(), nil
}

// CanonicoOferta ordena por codigo_renipress, profesion_codigo y modalidad.
func CanonicoOferta(plazas []PlazaCanon) string {
	p := append([]PlazaCanon(nil), plazas...)
	sort.Slice(p, func(i, j int) bool {
		if p[i].CodigoRenipress != p[j].CodigoRenipress {
			return p[i].CodigoRenipress < p[j].CodigoRenipress
		}
		if p[i].ProfesionCodigo != p[j].ProfesionCodigo {
			return p[i].ProfesionCodigo < p[j].ProfesionCodigo
		}
		return p[i].Modalidad < p[j].Modalidad
	})
	var b strings.Builder
	b.Grow(len(p) * 64)
	for _, x := range p {
		b.WriteString(linea(texto(x.InstitucionID), texto(x.CodigoRenipress), texto(x.Ubigeo),
			texto(x.ProfesionCodigo), texto(x.Modalidad), texto(x.GradoDificultad), strconv.Itoa(x.Cantidad)))
	}
	return b.String()
}

// LineaPostulante es la línea canónica de un registro del padrón (sin el salto final).
func LineaPostulante(x PostulanteCanon) (string, error) {
	nota, err := DecimalCanonico(x.Nota)
	if err != nil {
		return "", err
	}
	return strings.Join([]string{texto(x.TipoDocumento), texto(x.NumeroDocumento), texto(x.ApellidoPaterno),
		texto(x.ApellidoMaterno), texto(x.Nombres), texto(x.ProfesionCodigo), nota,
		strconv.FormatBool(x.NacioEnExtranjero)}, "|"), nil
}

// CanonicoPadron ordena por numero_documento y profesion_codigo.
func CanonicoPadron(registros []PostulanteCanon) (string, error) {
	p := append([]PostulanteCanon(nil), registros...)
	sort.Slice(p, func(i, j int) bool {
		if p[i].NumeroDocumento != p[j].NumeroDocumento {
			return p[i].NumeroDocumento < p[j].NumeroDocumento
		}
		return p[i].ProfesionCodigo < p[j].ProfesionCodigo
	})
	var b strings.Builder
	b.Grow(len(p) * 80)
	for _, x := range p {
		l, err := LineaPostulante(x)
		if err != nil {
			return "", fmt.Errorf("documento %s: %w", x.NumeroDocumento, err)
		}
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// Huella es el SHA-256 en hexadecimal del texto UTF-8.
func Huella(texto string) string {
	s := sha256.Sum256([]byte(texto))
	return hex.EncodeToString(s[:])
}
