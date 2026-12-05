// Package carga lee de forma segura los archivos subidos, normaliza textos, produce el reporte de
// errores y registra cada intento de carga (R-07, R-08, R-18).
package carga

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Límites de RN-024.
const (
	TamanoMaximo = 20 << 20
	FilasMaximas = 100_000
)

// Limites de lectura; los de descompresión protegen de archivos "bomba".
type Limites struct {
	Descomprimido    int64
	XMLDescomprimido int64
	Filas            int
}

// LimitesPorDefecto son los que usa la API.
var LimitesPorDefecto = Limites{Descomprimido: 200 << 20, XMLDescomprimido: 100 << 20, Filas: FilasMaximas}

// ErrorArchivo es un error del archivo completo.
type ErrorArchivo struct {
	Codigo string
	Motivo string
}

func (e *ErrorArchivo) Error() string { return e.Codigo + ": " + e.Motivo }

func errArchivo(codigo, motivo string) *ErrorArchivo {
	return &ErrorArchivo{Codigo: codigo, Motivo: motivo}
}

// ErrorTamano es el error de un archivo de más de 20 MB.
func ErrorTamano() *ErrorArchivo {
	return errArchivo("ARCHIVO_DEMASIADO_GRANDE", "El archivo supera el máximo de 20 MB")
}

// Fila es una fila de datos con su número en el archivo (la de encabezados es la 1).
type Fila struct {
	Numero  int
	Valores []string
}

// Tabla es el contenido leído.
type Tabla struct {
	Formato string // XLSX o CSV
	Filas   []Fila
}

// LeerLimitado lee como máximo max bytes; si el contenido es mayor, se detiene y lo indica sin
// leer el resto.
func LeerLimitado(r io.Reader, max int64) ([]byte, bool, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(b)) > max {
		return nil, true, nil
	}
	return b, false, nil
}

// FormatoPorNombre devuelve XLSX o CSV según la extensión, o "" si no se admite.
func FormatoPorNombre(nombre string) string {
	switch strings.ToLower(filepath.Ext(nombre)) {
	case ".xlsx":
		return "XLSX"
	case ".csv":
		return "CSV"
	}
	return ""
}

// Leer lee un .xlsx o .csv con los límites por defecto.
func Leer(nombre string, contenido []byte, columnas []string) (*Tabla, *ErrorArchivo) {
	return LeerConLimites(nombre, contenido, columnas, LimitesPorDefecto)
}

// LeerConLimites valida tamaño, tipo real del contenido, encabezados exactos y número de filas, y
// devuelve solo valores de texto.
func LeerConLimites(nombre string, contenido []byte, columnas []string, lim Limites) (*Tabla, *ErrorArchivo) {
	if len(contenido) > TamanoMaximo {
		return nil, ErrorTamano()
	}
	formato := FormatoPorNombre(nombre)
	var filas []Fila
	var e *ErrorArchivo
	switch formato {
	case "XLSX":
		// Firma ZIP: el contenido debe empezar por PK\x03\x04.
		if !bytes.HasPrefix(contenido, []byte("PK\x03\x04")) {
			return nil, errArchivo("FORMATO_INVALIDO", "El archivo .xlsx no es un libro de Excel válido")
		}
		filas, e = leerXLSX(contenido, lim)
	case "CSV":
		if bytes.HasPrefix(contenido, []byte("PK\x03\x04")) || !utf8.Valid(contenido) {
			return nil, errArchivo("FORMATO_INVALIDO", "El archivo .csv debe ser texto UTF-8 separado por comas")
		}
		filas, e = leerCSV(contenido, lim)
	default:
		return nil, errArchivo("FORMATO_INVALIDO", "Solo se aceptan archivos .xlsx o .csv")
	}
	if e != nil {
		return nil, e
	}
	if len(filas) == 0 {
		return nil, errArchivo("ARCHIVO_VACIO", "El archivo no tiene encabezados ni datos")
	}
	if !encabezadosIguales(filas[0].Valores, columnas) {
		return nil, errArchivo("COLUMNAS_INCORRECTAS",
			"Los encabezados deben ser exactamente, en este orden: "+strings.Join(columnas, ", "))
	}
	t := &Tabla{Formato: formato}
	for _, f := range filas[1:] {
		if filaVacia(f.Valores) {
			continue
		}
		valores := make([]string, len(columnas))
		for j := range columnas {
			if j < len(f.Valores) {
				valores[j] = strings.TrimSpace(f.Valores[j])
			}
		}
		t.Filas = append(t.Filas, Fila{Numero: f.Numero, Valores: valores})
		if len(t.Filas) > lim.Filas {
			return nil, errArchivo("FORMATO_INVALIDO", "El archivo supera el máximo de 100 000 filas")
		}
	}
	if len(t.Filas) == 0 {
		return nil, errArchivo("ARCHIVO_VACIO", "El archivo solo tiene encabezados")
	}
	return t, nil
}

func encabezadosIguales(f []string, columnas []string) bool {
	// Se ignoran columnas vacías al final (Excel a veces las agrega).
	for len(f) > 0 && strings.TrimSpace(f[len(f)-1]) == "" {
		f = f[:len(f)-1]
	}
	if len(f) != len(columnas) {
		return false
	}
	for i := range f {
		if Normalizar(f[i]) != Normalizar(columnas[i]) {
			return false
		}
	}
	return true
}

func filaVacia(f []string) bool {
	for _, v := range f {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func leerCSV(contenido []byte, lim Limites) ([]Fila, *ErrorArchivo) {
	contenido = bytes.TrimPrefix(contenido, []byte("\xEF\xBB\xBF"))
	r := csv.NewReader(bytes.NewReader(contenido))
	r.FieldsPerRecord = -1
	r.LazyQuotes = false
	var filas []Fila
	for {
		f, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errArchivo("FORMATO_INVALIDO", "El archivo .csv tiene un formato inválido: "+err.Error())
		}
		linea, _ := r.FieldPos(0)
		filas = append(filas, Fila{Numero: linea, Valores: f})
		if len(filas) > lim.Filas+1 && !filaVacia(f) {
			return nil, errArchivo("FORMATO_INVALIDO", "El archivo supera el máximo de 100 000 filas")
		}
	}
	return filas, nil
}

func leerXLSX(contenido []byte, lim Limites) ([]Fila, *ErrorArchivo) {
	invalido := errArchivo("FORMATO_INVALIDO", "El archivo .xlsx no es un libro de Excel válido o es demasiado grande al descomprimirse")
	f, err := excelize.OpenReader(bytes.NewReader(contenido), excelize.Options{
		UnzipSizeLimit:    lim.Descomprimido,
		UnzipXMLSizeLimit: lim.XMLDescomprimido,
	})
	if err != nil {
		return nil, invalido
	}
	defer f.Close()
	hojas := f.GetSheetList()
	if len(hojas) == 0 {
		return nil, invalido
	}
	filasXLSX, err := f.Rows(hojas[0])
	if err != nil {
		return nil, invalido
	}
	defer filasXLSX.Close()
	var filas []Fila
	numero := 0
	for filasXLSX.Next() {
		numero++
		// Columns devuelve el valor guardado de cada celda: de una fórmula se toma su último
		// resultado, nunca se evalúa.
		f, err := filasXLSX.Columns()
		if err != nil {
			return nil, invalido
		}
		filas = append(filas, Fila{Numero: numero, Valores: f})
		if len(filas) > lim.Filas+1 && !filaVacia(f) {
			return nil, errArchivo("FORMATO_INVALIDO", "El archivo supera el máximo de 100 000 filas")
		}
	}
	if filasXLSX.Error() != nil {
		return nil, invalido
	}
	return filas, nil
}
