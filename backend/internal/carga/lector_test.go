package carga

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

var columnasPrueba = []string{"proceso", "tipo_documento", "numero_documento", "nota"}

func xlsxDe(t *testing.T, filas [][]any, preparar func(f *excelize.File)) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	for i, fila := range filas {
		celda, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow("Sheet1", celda, &fila); err != nil {
			t.Fatal(err)
		}
	}
	if preparar != nil {
		preparar(f)
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func codigoDe(e *ErrorArchivo) string {
	if e == nil {
		return ""
	}
	return e.Codigo
}

// lectorInfinito produce bytes sin fin y cuenta cuántos se leyeron.
type lectorInfinito struct{ leidos int64 }

func (l *lectorInfinito) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	l.leidos += int64(len(p))
	return len(p), nil
}

// RN-024: no supera 20 MB.
func TestArchivoMayorA20MBSeCortaSinLeerloEntero(t *testing.T) {
	l := &lectorInfinito{}
	_, demasiado, err := LeerLimitado(l, TamanoMaximo)
	if err != nil {
		t.Fatal(err)
	}
	if !demasiado {
		t.Fatal("un archivo de más de 20 MB debe marcarse como demasiado grande")
	}
	if l.leidos > TamanoMaximo+64*1024 {
		t.Fatalf("se leyeron %d bytes; el corte debe ocurrir justo después de 20 MB", l.leidos)
	}
	_, demasiado, _ = LeerLimitado(strings.NewReader("abc"), TamanoMaximo)
	if demasiado {
		t.Fatal("un archivo pequeño no debe marcarse como demasiado grande")
	}
	if e := ErrorTamano(); e.Codigo != "ARCHIVO_DEMASIADO_GRANDE" {
		t.Fatalf("código inesperado %q", e.Codigo)
	}
}

// RN-024: solo .xlsx o .csv válidos.
func TestXlsxQueNoEsZipEsFormatoInvalido(t *testing.T) {
	_, e := Leer("padron.xlsx", []byte("esto no es un zip"), columnasPrueba)
	if codigoDe(e) != "FORMATO_INVALIDO" {
		t.Fatalf("esperaba FORMATO_INVALIDO, obtuve %q", codigoDe(e))
	}
	_, e = Leer("padron.pdf", []byte("%PDF-1.4"), columnasPrueba)
	if codigoDe(e) != "FORMATO_INVALIDO" {
		t.Fatalf("extensión no admitida: esperaba FORMATO_INVALIDO, obtuve %q", codigoDe(e))
	}
}

func TestXlsxQueSuperaLosLimitesDeDescompresion(t *testing.T) {
	filas := [][]any{{"proceso", "tipo_documento", "numero_documento", "nota"}}
	for i := 0; i < 2000; i++ {
		filas = append(filas, []any{"2026-II", "DNI", fmt.Sprintf("9%07d", i), strings.Repeat("1", 50)})
	}
	contenido := xlsxDe(t, filas, nil)
	_, e := LeerConLimites("bomba.xlsx", contenido, columnasPrueba, Limites{
		Descomprimido: 64 * 1024, XMLDescomprimido: 32 * 1024, Filas: FilasMaximas,
	})
	if codigoDe(e) != "FORMATO_INVALIDO" {
		t.Fatalf("esperaba FORMATO_INVALIDO por los límites de descompresión, obtuve %q", codigoDe(e))
	}
}

// RN-024: no más de 100 000 filas de datos.
func TestMasDeCienMilFilasEsFormatoInvalido(t *testing.T) {
	var b strings.Builder
	b.WriteString("proceso,tipo_documento,numero_documento,nota\n")
	for i := 0; i < FilasMaximas+1; i++ {
		b.WriteString("2026-II,DNI,90000001,14\n")
	}
	_, e := Leer("padron.csv", []byte(b.String()), columnasPrueba)
	if codigoDe(e) != "FORMATO_INVALIDO" {
		t.Fatalf("esperaba FORMATO_INVALIDO, obtuve %q", codigoDe(e))
	}
}

// RN-024: exactamente las columnas de la plantilla, ninguna adicional.
func TestEncabezadosDistintosOEnOtroOrden(t *testing.T) {
	casos := map[string]string{
		"otro orden":     "tipo_documento,proceso,numero_documento,nota\n2026-II,DNI,1,1\n",
		"faltante":       "proceso,tipo_documento,numero_documento\n2026-II,DNI,1\n",
		"extra (RN-018)": "proceso,tipo_documento,numero_documento,nota,discapacidad\n2026-II,DNI,1,1,NO\n",
	}
	for nombre, csv := range casos {
		_, e := Leer("padron.csv", []byte(csv), columnasPrueba)
		if codigoDe(e) != "COLUMNAS_INCORRECTAS" {
			t.Errorf("%s: esperaba COLUMNAS_INCORRECTAS, obtuve %q", nombre, codigoDe(e))
		}
	}
}

func TestEncabezadosSinDistinguirMayusculasNiTildes(t *testing.T) {
	tabla, e := Leer("padron.csv", []byte("PROCESO, Tipo_Documento ,numero_documento,NOTA\n2026-II,DNI,90000001,14\n"), columnasPrueba)
	if e != nil {
		t.Fatalf("no esperaba error: %v", e)
	}
	if len(tabla.Filas) != 1 || tabla.Filas[0].Numero != 2 || tabla.Formato != "CSV" {
		t.Fatalf("tabla inesperada: %+v", tabla)
	}
}

// RN-024: el archivo no está vacío.
func TestSoloEncabezadosEsArchivoVacio(t *testing.T) {
	_, e := Leer("vacio.csv", []byte("proceso,tipo_documento,numero_documento,nota\n"), columnasPrueba)
	if codigoDe(e) != "ARCHIVO_VACIO" {
		t.Fatalf("esperaba ARCHIVO_VACIO, obtuve %q", codigoDe(e))
	}
	contenido := xlsxDe(t, [][]any{{"proceso", "tipo_documento", "numero_documento", "nota"}}, nil)
	_, e = Leer("vacio.xlsx", contenido, columnasPrueba)
	if codigoDe(e) != "ARCHIVO_VACIO" {
		t.Fatalf("xlsx: esperaba ARCHIVO_VACIO, obtuve %q", codigoDe(e))
	}
}

// conFormula reemplaza la celda D2 del libro por una fórmula con su último resultado guardado,
// tal como la guarda Excel.
func conFormula(t *testing.T, xlsx []byte) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(xlsx), int64(len(xlsx)))
	if err != nil {
		t.Fatal(err)
	}
	var salida bytes.Buffer
	zw := zip.NewWriter(&salida)
	celda := regexp.MustCompile(`<c r="D2"[^>]*?(/>|>.*?</c>)`)
	for _, f := range zr.File {
		r, _ := f.Open()
		datos, _ := io.ReadAll(r)
		r.Close()
		if strings.HasSuffix(f.Name, "sheet1.xml") {
			datos = celda.ReplaceAll(datos, []byte(`<c r="D2" t="str"><f>HYPERLINK("http://malicioso.test","x")</f><v>14.25</v></c>`))
		}
		w, _ := zw.Create(f.Name)
		_, _ = w.Write(datos)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return salida.Bytes()
}

func TestCeldaConFormulaSeLeeComoSuValorDeTexto(t *testing.T) {
	contenido := conFormula(t, xlsxDe(t, [][]any{
		{"proceso", "tipo_documento", "numero_documento", "nota"},
		{"2026-II", "DNI", "90000001", "0"},
	}, nil))
	tabla, e := Leer("padron.xlsx", contenido, columnasPrueba)
	if e != nil {
		t.Fatalf("no esperaba error: %v", e)
	}
	if tabla.Formato != "XLSX" {
		t.Fatalf("formato %q", tabla.Formato)
	}
	if v := tabla.Filas[0].Valores[3]; v != "14.25" {
		t.Fatalf("la celda con fórmula debe leerse como su valor guardado, obtuve %q", v)
	}
}

func TestCsvConBOMYFilasEnBlancoIgnoradas(t *testing.T) {
	tabla, e := Leer("padron.csv", []byte("\xEF\xBB\xBFproceso,tipo_documento,numero_documento,nota\n\n2026-II,DNI,90000001,14\n,,,\n"), columnasPrueba)
	if e != nil {
		t.Fatalf("no esperaba error: %v", e)
	}
	if len(tabla.Filas) != 1 || tabla.Filas[0].Numero != 3 {
		t.Fatalf("esperaba una fila (la 3 del archivo): %+v", tabla.Filas)
	}
}

var _ io.Reader = (*lectorInfinito)(nil)

func TestErrorArchivoTexto(t *testing.T) {
	if (&ErrorArchivo{Codigo: "ARCHIVO_VACIO", Motivo: "sin datos"}).Error() != "ARCHIVO_VACIO: sin datos" {
		t.Fatal("texto del error")
	}
}
