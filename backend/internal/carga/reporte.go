package carga

import (
	"encoding/csv"
	"io"
	"strconv"
)

// ErrorFila es un error de validación de una fila (o del archivo completo si Fila es nil).
type ErrorFila struct {
	Fila    *int
	Columna string
	Valor   string
	Codigo  string
	Motivo  string
}

// neutralizar antepone un apóstrofo a los valores que una hoja de cálculo interpretaría como
// fórmula (R-08).
func neutralizar(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// EscribirReporte escribe el CSV de errores en UTF-8 con BOM y columnas fila,columna,valor,motivo
// (FR-037).
func EscribirReporte(w io.Writer, errores []ErrorFila) error {
	if _, err := w.Write([]byte("\xEF\xBB\xBF")); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"fila", "columna", "valor", "motivo"}); err != nil {
		return err
	}
	for _, e := range errores {
		fila := ""
		if e.Fila != nil {
			fila = strconv.Itoa(*e.Fila)
		}
		if err := cw.Write([]string{fila, neutralizar(e.Columna), neutralizar(e.Valor), neutralizar(e.Motivo)}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
