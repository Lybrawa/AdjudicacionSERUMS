package padron

import (
	"fmt"
	"math/big"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"

	"serums/backend/internal/carga"
	"serums/backend/internal/proceso"
)

const (
	cProceso = iota
	cTipo
	cDocumento
	cPaterno
	cMaterno
	cNombres
	cProfesion
	cNota
	cExtranjero
)

// Catalogo reúne lo que la validación del padrón necesita.
type Catalogo struct {
	profesiones map[string]string // código o nombre normalizado → código
	admitidas   map[string]bool
	notaMin     *big.Rat
	notaMax     *big.Rat
}

// NuevoCatalogo crea un catálogo con el rango de notas de la configuración vigente.
func NuevoCatalogo(notaMin, notaMax string) *Catalogo {
	c := &Catalogo{profesiones: map[string]string{}, admitidas: map[string]bool{}}
	c.notaMin, _ = new(big.Rat).SetString(notaMin)
	c.notaMax, _ = new(big.Rat).SetString(notaMax)
	return c
}

// AgregarProfesion registra una profesión, que se reconoce por código o por nombre.
func (c *Catalogo) AgregarProfesion(codigo, nombre string) {
	c.profesiones[carga.Normalizar(codigo)] = codigo
	c.profesiones[carga.Normalizar(nombre)] = codigo
}

// Admitir marca las profesiones admitidas en el proceso (RN-006).
func (c *Catalogo) Admitir(codigos ...string) {
	for _, p := range codigos {
		c.admitidas[p] = true
	}
}

// Postulante es un registro válido del padrón. Los nombres se guardan tal como vienen (sin
// espacios al inicio o al final), porque la comparación de las dos cargas los toma literales
// (RN-026); la nota, en forma decimal canónica.
type Postulante struct {
	FilaOrigen        int
	TipoDocumento     string
	NumeroDocumento   string
	ApellidoPaterno   string
	ApellidoMaterno   string
	Nombres           string
	Profesion         string
	Nota              string
	NacioEnExtranjero bool
}

// Canonicos convierte los registros a la forma canónica de la huella (R-12).
func Canonicos(ps []Postulante) []proceso.PostulanteCanon {
	out := make([]proceso.PostulanteCanon, len(ps))
	for i, p := range ps {
		out[i] = proceso.PostulanteCanon{TipoDocumento: p.TipoDocumento, NumeroDocumento: p.NumeroDocumento,
			ApellidoPaterno: p.ApellidoPaterno, ApellidoMaterno: p.ApellidoMaterno, Nombres: p.Nombres,
			ProfesionCodigo: p.Profesion, Nota: p.Nota, NacioEnExtranjero: p.NacioEnExtranjero}
	}
	return out
}

func soloDigitos(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func alfanumerico(s string) bool {
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			return false
		}
	}
	return s != ""
}

var booleanos = map[string]bool{"SI": true, "S": true, "1": true, "NO": false, "N": false, "0": false}

// Validar revisa todos los registros y devuelve los válidos y todos los errores (FR-020, FR-021,
// RN-022, RN-023, RN-049). Un error no produce otros en cascada.
func Validar(cat *Catalogo, nombreProceso string, filas []carga.Fila) ([]Postulante, []carga.ErrorFila) {
	var errs []carga.ErrorFila
	proc := carga.Normalizar(nombreProceso)
	candidatos := make([]Postulante, 0, len(filas))
	conError := map[int]bool{}

	for _, f := range filas {
		n := f.Numero
		mal := func(col int, codigo, motivo string, args ...any) {
			fila := n
			errs = append(errs, carga.ErrorFila{Fila: &fila, Columna: Columnas[col], Valor: f.Valores[col],
				Codigo: codigo, Motivo: fmt.Sprintf(motivo, args...)})
			conError[n] = true
		}
		v := func(col int) string { return strings.TrimSpace(f.Valores[col]) }
		p := Postulante{FilaOrigen: n, ApellidoPaterno: norm.NFC.String(v(cPaterno)),
			ApellidoMaterno: norm.NFC.String(v(cMaterno)), Nombres: norm.NFC.String(v(cNombres))}

		for _, col := range []int{cProceso, cTipo, cDocumento, cNombres, cProfesion, cNota, cExtranjero} {
			if v(col) == "" {
				mal(col, "CAMPO_VACIO", "La columna %s es obligatoria", Columnas[col])
			}
		}
		if p.ApellidoPaterno == "" && p.ApellidoMaterno == "" {
			mal(cPaterno, "CAMPO_VACIO", "Debe tener al menos un apellido")
		}
		if v(cProceso) != "" && carga.Normalizar(v(cProceso)) != proc {
			mal(cProceso, "PROCESO_DISTINTO", "El registro es del proceso %s y se carga en el %s", v(cProceso), nombreProceso)
		}
		if v(cTipo) != "" {
			p.TipoDocumento = carga.Normalizar(v(cTipo))
			switch p.TipoDocumento {
			case "DNI", "CE":
			default:
				mal(cTipo, "DOCUMENTO_INVALIDO", "El tipo de documento debe ser DNI o CE")
				p.TipoDocumento = ""
			}
		}
		if doc := v(cDocumento); doc != "" {
			p.NumeroDocumento = doc
			switch p.TipoDocumento {
			case "DNI":
				if len(doc) != 8 || !soloDigitos(doc) {
					mal(cDocumento, "DOCUMENTO_INVALIDO", "El DNI debe tener 8 dígitos")
				}
			case "CE":
				if len(doc) < 9 || len(doc) > 12 || !alfanumerico(doc) {
					mal(cDocumento, "DOCUMENTO_INVALIDO", "El carné de extranjería debe tener de 9 a 12 caracteres alfanuméricos")
				}
			}
		}
		if v(cProfesion) != "" {
			codigo, ok := cat.profesiones[carga.Normalizar(v(cProfesion))]
			if !ok || !cat.admitidas[codigo] {
				mal(cProfesion, "PROFESION_NO_ADMITIDA", "La profesión %s no está admitida en el proceso", v(cProfesion))
			}
			p.Profesion = codigo
		}
		if v(cNota) != "" {
			texto := strings.ReplaceAll(v(cNota), ",", ".")
			r, ok := new(big.Rat).SetString(texto)
			decimales := 0
			if i := strings.IndexByte(texto, '.'); i >= 0 {
				decimales = len(texto) - i - 1
			}
			switch {
			case !ok || strings.ContainsAny(texto, "eE/"):
				mal(cNota, "NOTA_FUERA_DE_RANGO", "La nota debe ser un número")
			case decimales > 4:
				mal(cNota, "NOTA_FUERA_DE_RANGO", "La nota admite hasta 4 decimales")
			case cat.notaMin != nil && r.Cmp(cat.notaMin) < 0 || cat.notaMax != nil && r.Cmp(cat.notaMax) > 0:
				mal(cNota, "NOTA_FUERA_DE_RANGO", "La nota debe estar entre %s y %s",
					cat.notaMin.FloatString(0), cat.notaMax.FloatString(0))
			default:
				p.Nota, _ = proceso.DecimalCanonico(texto)
			}
		}
		if v(cExtranjero) != "" {
			b, ok := booleanos[carga.Normalizar(v(cExtranjero))]
			if !ok {
				mal(cExtranjero, "VALOR_NO_BOOLEANO", "nacio_en_extranjero debe ser SI o NO")
			}
			p.NacioEnExtranjero = b
		}
		candidatos = append(candidatos, p)
	}

	// RN-023: el mismo documento repetido en la misma profesión da DUPLICADO en todas sus filas.
	porClave := map[string][]int{}
	for i, p := range candidatos {
		if p.NumeroDocumento != "" && p.Profesion != "" {
			k := p.NumeroDocumento + "|" + p.Profesion
			porClave[k] = append(porClave[k], i)
		}
	}
	for _, idx := range porClave {
		if len(idx) < 2 {
			continue
		}
		for _, i := range idx {
			fila := candidatos[i].FilaOrigen
			errs = append(errs, carga.ErrorFila{Fila: &fila, Columna: Columnas[cDocumento], Valor: candidatos[i].NumeroDocumento,
				Codigo: "DUPLICADO", Motivo: fmt.Sprintf("El documento %s se repite en la profesión %s",
					candidatos[i].NumeroDocumento, candidatos[i].Profesion)})
			conError[fila] = true
		}
	}

	// RN-049: entre los registros sin otros errores, la misma persona tiene los mismos datos en
	// todas sus profesiones.
	porPersona := map[string][]int{}
	for i, p := range candidatos {
		if !conError[p.FilaOrigen] {
			porPersona[p.NumeroDocumento] = append(porPersona[p.NumeroDocumento], i)
		}
	}
	for doc, idx := range porPersona {
		if len(idx) < 2 {
			continue
		}
		datos := map[string]bool{}
		for _, i := range idx {
			p := candidatos[i]
			datos[fmt.Sprint(p.ApellidoPaterno, "|", p.ApellidoMaterno, "|", p.Nombres, "|", p.NacioEnExtranjero)] = true
		}
		if len(datos) < 2 {
			continue
		}
		for _, i := range idx {
			fila := candidatos[i].FilaOrigen
			errs = append(errs, carga.ErrorFila{Fila: &fila, Columna: Columnas[cDocumento], Valor: doc,
				Codigo: "PERSONA_INCONSISTENTE", Motivo: fmt.Sprintf(
					"El documento %s figura en varias profesiones con nombres o condición de nacido en el extranjero distintos", doc)})
			conError[fila] = true
		}
	}

	validos := make([]Postulante, 0, len(candidatos))
	for _, p := range candidatos {
		if !conError[p.FilaOrigen] {
			validos = append(validos, p)
		}
	}
	pos := map[string]int{}
	for i, c := range Columnas {
		pos[c] = i
	}
	sort.SliceStable(errs, func(i, j int) bool {
		if *errs[i].Fila != *errs[j].Fila {
			return *errs[i].Fila < *errs[j].Fila
		}
		return pos[errs[i].Columna] < pos[errs[j].Columna]
	})
	return validos, errs
}
