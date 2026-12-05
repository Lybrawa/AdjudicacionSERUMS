// Package gendatos genera ofertas y padrones sintéticos, con errores y diferencias sembrados, a
// partir de una semilla para que el resultado se repita (R-16). Los documentos de identidad y los
// nombres son inventados.
package gendatos

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ColumnasOferta y ColumnasPadron son los encabezados de las plantillas.
var (
	ColumnasOferta = []string{"proceso", "institucion", "codigo_renipress", "establecimiento", "departamento",
		"provincia", "distrito", "profesion", "modalidad", "grado_dificultad", "cantidad"}
	ColumnasPadron = []string{"proceso", "tipo_documento", "numero_documento", "apellido_paterno",
		"apellido_materno", "nombres", "profesion", "nota", "nacio_en_extranjero"}
)

// ProfesionesAdmitidas son las que admite el proceso de prueba 2026-II.
var ProfesionesAdmitidas = []string{"MEDICINA", "ENFERMERIA", "OBSTETRICIA", "ODONTOLOGIA",
	"QUIMICO_FARMACEUTICO", "NUTRICION", "PSICOLOGIA", "BIOLOGIA"}

// Opciones de generación.
type Opciones struct {
	Semilla       uint64
	Proceso       string
	Padron        int
	ErroresPadron int
	Oferta        int
	ErroresOferta int
	Salida        string
}

// ErrorEsperado es un error sembrado.
type ErrorEsperado struct {
	Fila    int    `json:"fila"`
	Columna string `json:"columna"`
	Codigo  string `json:"codigo"`
}

// Diferencia es una diferencia sembrada entre las dos copias del padrón.
type Diferencia struct {
	NumeroDocumento string   `json:"numero_documento"`
	Profesion       string   `json:"profesion"`
	Tipo            string   `json:"tipo"`
	Campos          []string `json:"campos,omitempty"`
}

// Totales de un archivo válido.
type Totales struct {
	Filas          int            `json:"filas"`
	Total          int            `json:"total"`
	PorProfesion   map[string]int `json:"por_profesion"`
	PorModalidad   map[string]int `json:"por_modalidad,omitempty"`
	PorInstitucion map[string]int `json:"por_institucion,omitempty"`
}

// Esperado es el contenido de esperado.json.
type Esperado struct {
	Semilla              uint64            `json:"semilla"`
	Proceso              string            `json:"proceso"`
	ProfesionesAdmitidas []string          `json:"profesiones_admitidas"`
	Archivos             map[string]string `json:"archivos"`
	Oferta               Totales           `json:"oferta"`
	ErroresOferta        []ErrorEsperado   `json:"errores_oferta"`
	Padron               Totales           `json:"padron"`
	ErroresPadron        []ErrorEsperado   `json:"errores_padron"`
	Diferencias          []Diferencia      `json:"diferencias"`
}

type establecimiento struct {
	codigo, nombre, ubigeo, institucion string
}

type ubigeo struct{ departamento, provincia, distrito string }

func leerCSV(fsys fs.FS, nombre string) ([][]string, error) {
	f, err := fsys.Open("seed/" + nombre)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	return filas[1:], nil
}

// Generar escribe los archivos y esperado.json en o.Salida. fsys contiene los catálogos semilla.
func Generar(o Opciones, fsys fs.FS) (*Esperado, error) {
	if o.Proceso == "" {
		o.Proceso = "2026-II"
	}
	if err := os.MkdirAll(o.Salida, 0o750); err != nil {
		return nil, err
	}
	r := rand.New(rand.NewPCG(o.Semilla, o.Semilla^0x5e12)) // #nosec G404 -- datos sintéticos reproducibles por semilla; no es material criptográfico
	ubis := map[string]ubigeo{}
	filasU, err := leerCSV(fsys, "ubigeo.csv")
	if err != nil {
		return nil, err
	}
	for _, f := range filasU {
		ubis[f[0]] = ubigeo{f[1], f[2], f[3]}
	}
	filasE, err := leerCSV(fsys, "establecimientos.csv")
	if err != nil {
		return nil, err
	}
	var ests []establecimiento
	for _, f := range filasE {
		ests = append(ests, establecimiento{f[0], f[1], f[2], f[3]})
	}
	esp := &Esperado{Semilla: o.Semilla, Proceso: o.Proceso, ProfesionesAdmitidas: ProfesionesAdmitidas,
		Archivos: map[string]string{}}

	oferta, err := generarOferta(r, o, ests, ubis, esp)
	if err != nil {
		return nil, err
	}
	_ = oferta
	if err := generarPadron(r, o, esp); err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(esp, "", "  ")
	if err := os.WriteFile(filepath.Join(o.Salida, "esperado.json"), b, 0o600); err != nil {
		return nil, err
	}
	return esp, nil
}

func escribirCSV(ruta string, columnas []string, filas [][]string) error {
	f, err := os.Create(ruta) // #nosec G304 -- ruta bajo el directorio de salida que elige quien ejecuta gendatos
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write(columnas); err != nil {
		return err
	}
	if err := w.WriteAll(filas); err != nil {
		return err
	}
	return f.Close()
}

func escribirXLSX(ruta string, columnas []string, filas [][]string) error {
	x := excelize.NewFile()
	defer x.Close()
	sw, err := x.NewStreamWriter("Sheet1")
	if err != nil {
		return err
	}
	fila := func(n int, v []string) error {
		celdas := make([]any, len(v))
		for i := range v {
			celdas[i] = v[i]
		}
		c, _ := excelize.CoordinatesToCellName(1, n)
		return sw.SetRow(c, celdas)
	}
	if err := fila(1, columnas); err != nil {
		return err
	}
	for i, v := range filas {
		if err := fila(i+2, v); err != nil {
			return err
		}
	}
	if err := sw.Flush(); err != nil {
		return err
	}
	return x.SaveAs(ruta)
}

func copiar(f [][]string) [][]string {
	c := make([][]string, len(f))
	for i := range f {
		c[i] = append([]string(nil), f[i]...)
	}
	return c
}

func generarOferta(r *rand.Rand, o Opciones, ests []establecimiento, ubis map[string]ubigeo, esp *Esperado) ([][]string, error) {
	modalidades := []string{"REMUNERADA", "EQUIVALENTE"}
	type terna struct{ e, p, m int }
	var ternas []terna
	for e := range ests {
		for p := range ProfesionesAdmitidas {
			for m := range modalidades {
				ternas = append(ternas, terna{e, p, m})
			}
		}
	}
	if o.Oferta > len(ternas) {
		return nil, fmt.Errorf("el catálogo admite como máximo %d plazas distintas", len(ternas))
	}
	r.Shuffle(len(ternas), func(i, j int) { ternas[i], ternas[j] = ternas[j], ternas[i] })
	ternas = ternas[:o.Oferta]
	tot := Totales{PorProfesion: map[string]int{}, PorModalidad: map[string]int{}, PorInstitucion: map[string]int{}}
	var filas [][]string
	for _, t := range ternas {
		e := ests[t.e]
		u := ubis[e.ubigeo]
		cant := 1 + r.IntN(3)
		prof, mod := ProfesionesAdmitidas[t.p], modalidades[t.m]
		// Algunas filas usan minúsculas o tildes distintas: deben aceptarse igual (RN-020).
		dep := u.departamento
		if r.IntN(10) == 0 {
			dep = strings.ToLower(dep)
		}
		filas = append(filas, []string{o.Proceso, e.institucion, e.codigo, e.nombre, dep, u.provincia, u.distrito,
			prof, mod, "GD-" + strconv.Itoa(1+r.IntN(5)), strconv.Itoa(cant)})
		tot.Filas++
		tot.Total += cant
		tot.PorProfesion[prof] += cant
		tot.PorModalidad[mod] += cant
		tot.PorInstitucion[e.institucion] += cant
	}
	esp.Oferta = tot
	if err := escribirXLSX(filepath.Join(o.Salida, "oferta_valida.xlsx"), ColumnasOferta, filas); err != nil {
		return nil, err
	}
	esp.Archivos["oferta_valida"] = "oferta_valida.xlsx"

	// Oferta con errores: la misma oferta con filas alteradas, un error por fila (el duplicado da dos).
	malas := copiar(filas)
	usadas := map[int]bool{}
	elegir := func() int {
		for {
			i := r.IntN(len(malas))
			if !usadas[i] {
				usadas[i] = true
				return i
			}
		}
	}
	col := func(n string) int {
		for i, c := range ColumnasOferta {
			if c == n {
				return i
			}
		}
		panic(n)
	}
	sembrar := []struct {
		codigo, columna string
		aplicar         func(f []string)
	}{
		{"PROCESO_DISTINTO", "proceso", func(f []string) { f[0] = "2025-I" }},
		{"CAMPO_VACIO", "institucion", func(f []string) { f[1] = "" }},
		{"INSTITUCION_DESCONOCIDA", "institucion", func(f []string) { f[1] = "DIRESA-INEXISTENTE" }},
		{"ESTABLECIMIENTO_INEXISTENTE", "codigo_renipress", func(f []string) { f[2] = "99999999" }},
		{"UBICACION_INCOHERENTE", "distrito", func(f []string) { f[6] = "DISTRITO EQUIVOCADO" }},
		{"PROFESION_NO_ADMITIDA", "profesion", func(f []string) { f[7] = "MEDICINA_VETERINARIA" }},
		{"MODALIDAD_INVALIDA", "modalidad", func(f []string) { f[8] = "AD HONOREM" }},
		{"GRADO_INVALIDO", "grado_dificultad", func(f []string) { f[9] = "GD-9" }},
		{"CANTIDAD_NO_POSITIVA", "cantidad", func(f []string) { f[10] = "0" }},
		{"CAMPO_VACIO", "cantidad", func(f []string) { f[10] = "" }},
	}
	var errores []ErrorEsperado
	for i := 0; len(errores) < o.ErroresOferta; i++ {
		if o.ErroresOferta-len(errores) >= 2 && i%len(sembrar) == len(sembrar)-1 {
			// Duplicado: la fila b repite la terna de la fila a (DUPLICADO en ambas, RN-021).
			a, b := elegir(), elegir()
			malas[b][1], malas[b][2], malas[b][3], malas[b][4], malas[b][5], malas[b][6] =
				malas[a][1], malas[a][2], malas[a][3], malas[a][4], malas[a][5], malas[a][6]
			malas[b][7], malas[b][8] = malas[a][7], malas[a][8]
			errores = append(errores, ErrorEsperado{a + 2, "codigo_renipress", "DUPLICADO"},
				ErrorEsperado{b + 2, "codigo_renipress", "DUPLICADO"})
			continue
		}
		s := sembrar[i%len(sembrar)]
		f := elegir()
		s.aplicar(malas[f])
		errores = append(errores, ErrorEsperado{f + 2, ColumnasOferta[col(s.columna)], s.codigo})
	}
	ordenar(errores)
	esp.ErroresOferta = errores
	if err := escribirCSV(filepath.Join(o.Salida, "oferta_errores.csv"), ColumnasOferta, malas); err != nil {
		return nil, err
	}
	esp.Archivos["oferta_errores"] = "oferta_errores.csv"
	return filas, nil
}

func ordenar(e []ErrorEsperado) {
	sort.Slice(e, func(i, j int) bool {
		if e[i].Fila != e[j].Fila {
			return e[i].Fila < e[j].Fila
		}
		return e[i].Codigo < e[j].Codigo
	})
}

var (
	apellidos = []string{"QUISPE", "HUAMÁN", "MAMANI", "FLORES", "CONDORI", "RAMOS", "CHÁVEZ", "TORRES",
		"ROJAS", "GARCÍA", "PÉREZ", "SÁNCHEZ", "VARGAS", "CASTILLO", "MENDOZA", "CRUZ", "ÑAUPARI", "YUPANQUI"}
	nombres = []string{"ANA", "LUIS", "MARÍA", "JOSÉ", "ROSA", "CARLOS", "LUCÍA", "JORGE", "ELENA", "MIGUEL",
		"SOFÍA", "PEDRO", "CARMEN", "JUAN", "PAOLA", "RAÚL"}
)

func generarPadron(r *rand.Rand, o Opciones, esp *Esperado) error {
	tot := Totales{PorProfesion: map[string]int{}}
	var filas [][]string
	usados := map[string]bool{}
	// RN-049: una persona que aparece en dos profesiones conserva sus nombres y su condición de
	// nacido en el extranjero.
	personas := map[string][]string{}
	for len(filas) < o.Padron {
		var tipo, doc string
		if r.IntN(50) == 0 {
			tipo, doc = "CE", fmt.Sprintf("X%08d", r.IntN(100_000_000))
		} else {
			tipo, doc = "DNI", fmt.Sprintf("%08d", 10_000_000+r.IntN(89_999_999))
		}
		prof := ProfesionesAdmitidas[r.IntN(len(ProfesionesAdmitidas))]
		if usados[doc+"|"+prof] {
			continue
		}
		usados[doc+"|"+prof] = true
		materno := apellidos[r.IntN(len(apellidos))]
		if r.IntN(40) == 0 {
			materno = ""
		}
		nota := fmt.Sprintf("%d.%04d", 10+r.IntN(10), r.IntN(10000))
		ext := "NO"
		if r.IntN(30) == 0 {
			ext = "SI"
		}
		persona := []string{apellidos[r.IntN(len(apellidos))], materno,
			nombres[r.IntN(len(nombres))] + " " + nombres[r.IntN(len(nombres))], ext}
		if previa, ok := personas[doc]; ok {
			persona = previa
		} else {
			personas[doc] = persona
		}
		filas = append(filas, []string{o.Proceso, tipo, doc, persona[0], persona[1], persona[2], prof, nota, persona[3]})
		tot.Filas++
		tot.Total++
		tot.PorProfesion[prof]++
	}
	esp.Padron = tot
	if err := escribirCSV(filepath.Join(o.Salida, "padron_valido.csv"), ColumnasPadron, filas); err != nil {
		return err
	}
	esp.Archivos["padron_valido"] = "padron_valido.csv"

	// Copia idéntica con las filas en otro orden (RN-026).
	otro := copiar(filas)
	r.Shuffle(len(otro), func(i, j int) { otro[i], otro[j] = otro[j], otro[i] })
	if err := escribirCSV(filepath.Join(o.Salida, "padron_otro_orden.csv"), ColumnasPadron, otro); err != nil {
		return err
	}
	esp.Archivos["padron_otro_orden"] = "padron_otro_orden.csv"

	// Copia con 3 diferencias: una fila solo en A (quitada), una solo en B (agregada) y una nota distinta.
	dif := copiar(filas)
	quitada := r.IntN(len(dif))
	q := dif[quitada]
	dif = append(dif[:quitada], dif[quitada+1:]...)
	cambiada := r.IntN(len(dif))
	nota := dif[cambiada][7]
	if nota[0] == '1' && nota[1] == '9' {
		dif[cambiada][7] = "10.5000"
	} else {
		dif[cambiada][7] = "19.9999"
	}
	nueva := []string{o.Proceso, "DNI", "00000001", "SINTÉTICO", "AGREGADO", "SOLO EN B", ProfesionesAdmitidas[0], "15.0000", "NO"}
	dif = append(dif, nueva)
	esp.Diferencias = []Diferencia{
		{NumeroDocumento: q[2], Profesion: q[6], Tipo: "SOLO_EN_A"},
		{NumeroDocumento: nueva[2], Profesion: nueva[6], Tipo: "SOLO_EN_B"},
		{NumeroDocumento: dif[cambiada][2], Profesion: dif[cambiada][6], Tipo: "VALORES_DISTINTOS", Campos: []string{"nota"}},
	}
	if err := escribirCSV(filepath.Join(o.Salida, "padron_3_diferencias.csv"), ColumnasPadron, dif); err != nil {
		return err
	}
	esp.Archivos["padron_3_diferencias"] = "padron_3_diferencias.csv"

	// Padrón con errores: el válido con filas alteradas, un error por fila (el duplicado da dos).
	malas := copiar(filas)
	usadas := map[int]bool{}
	elegir := func() int {
		for {
			i := r.IntN(len(malas))
			if !usadas[i] {
				usadas[i] = true
				return i
			}
		}
	}
	sembrar := []struct {
		codigo, columna string
		aplicar         func(f []string)
	}{
		{"PROCESO_DISTINTO", "proceso", func(f []string) { f[0] = "2026-I" }},
		{"DOCUMENTO_INVALIDO", "numero_documento", func(f []string) { f[1], f[2] = "DNI", "1234567" }},
		{"DOCUMENTO_INVALIDO", "tipo_documento", func(f []string) { f[1] = "PASAPORTE" }},
		{"CAMPO_VACIO", "nombres", func(f []string) { f[5] = "" }},
		{"CAMPO_VACIO", "apellido_paterno", func(f []string) { f[3], f[4] = "", "" }},
		{"PROFESION_NO_ADMITIDA", "profesion", func(f []string) { f[6] = "MEDICINA_VETERINARIA" }},
		{"NOTA_FUERA_DE_RANGO", "nota", func(f []string) { f[7] = "20.5000" }},
		{"VALOR_NO_BOOLEANO", "nacio_en_extranjero", func(f []string) { f[8] = "TAL VEZ" }},
	}
	colP := func(n string) string { return n }
	var errores []ErrorEsperado
	for i := 0; len(errores) < o.ErroresPadron; i++ {
		if o.ErroresPadron-len(errores) >= 2 && i%(len(sembrar)+1) == len(sembrar) {
			a, b := elegir(), elegir()
			// La fila b repite documento y profesión de a, con los mismos datos de la persona.
			malas[b][1], malas[b][2], malas[b][3], malas[b][4], malas[b][5], malas[b][6], malas[b][8] =
				malas[a][1], malas[a][2], malas[a][3], malas[a][4], malas[a][5], malas[a][6], malas[a][8]
			errores = append(errores, ErrorEsperado{a + 2, "numero_documento", "DUPLICADO"},
				ErrorEsperado{b + 2, "numero_documento", "DUPLICADO"})
			continue
		}
		s := sembrar[i%(len(sembrar)+1)%len(sembrar)]
		f := elegir()
		s.aplicar(malas[f])
		errores = append(errores, ErrorEsperado{f + 2, colP(s.columna), s.codigo})
	}
	ordenar(errores)
	esp.ErroresPadron = errores
	if err := escribirXLSX(filepath.Join(o.Salida, "padron_errores.xlsx"), ColumnasPadron, malas); err != nil {
		return err
	}
	esp.Archivos["padron_errores"] = "padron_errores.xlsx"
	return nil
}
