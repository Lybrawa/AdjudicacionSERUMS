package carga

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

// FR-037, R-08
func TestReporteCSVConBOMYFormulasNeutralizadas(t *testing.T) {
	fila := 7
	errores := []ErrorFila{
		{Fila: &fila, Columna: "nota", Valor: "25", Codigo: "NOTA_FUERA_DE_RANGO", Motivo: "La nota 25 está fuera del rango 0 a 20"},
		{Fila: &fila, Columna: "nombres", Valor: "=HYPERLINK(\"x\")", Codigo: "CAMPO_VACIO", Motivo: "m"},
		{Fila: &fila, Columna: "a", Valor: "+1", Codigo: "X", Motivo: "-m"},
		{Fila: &fila, Columna: "b", Valor: "@SUMA", Codigo: "X", Motivo: "m"},
		{Fila: &fila, Columna: "c", Valor: "\tx", Codigo: "X", Motivo: "m"},
		{Fila: &fila, Columna: "d", Valor: "\rx", Codigo: "X", Motivo: "m"},
		{Fila: nil, Columna: "", Valor: "", Codigo: "COLUMNAS_INCORRECTAS", Motivo: "Encabezados distintos"},
	}
	var buf bytes.Buffer
	if err := EscribirReporte(&buf, errores); err != nil {
		t.Fatal(err)
	}
	salida := buf.Bytes()
	if !bytes.HasPrefix(salida, []byte("\xEF\xBB\xBF")) {
		t.Fatal("el reporte debe empezar con el BOM de UTF-8")
	}
	registros, err := csv.NewReader(bytes.NewReader(salida[3:])).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(registros[0], ",") != "fila,columna,valor,motivo" {
		t.Fatalf("encabezados inesperados: %v", registros[0])
	}
	if registros[1][0] != "7" || registros[1][2] != "25" {
		t.Fatalf("fila inesperada: %v", registros[1])
	}
	for i, esperado := range []string{"'=HYPERLINK(\"x\")", "'+1", "'@SUMA", "'\tx", "'\rx"} {
		if got := registros[i+2][2]; got != esperado {
			t.Errorf("valor %d: obtuve %q, esperaba %q", i, got, esperado)
		}
	}
	if registros[3][3] != "'-m" {
		t.Errorf("el motivo que empieza con - también se neutraliza: %q", registros[3][3])
	}
	if registros[7][0] != "" {
		t.Errorf("un error del archivo completo no tiene fila: %q", registros[7][0])
	}
}
