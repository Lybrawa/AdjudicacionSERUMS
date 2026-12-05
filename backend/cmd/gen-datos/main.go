// Comando gen-datos genera la oferta y el padrón sintéticos del quickstart (R-16).
package main

import (
	"flag"
	"fmt"
	"os"

	esquema "serums/backend/db"
	"serums/backend/internal/gendatos"
)

func main() {
	o := gendatos.Opciones{}
	flag.Uint64Var(&o.Semilla, "semilla", 2026, "semilla para repetir el resultado")
	flag.StringVar(&o.Proceso, "proceso", "2026-II", "proceso de los archivos")
	flag.IntVar(&o.Padron, "padron", 40000, "registros del padrón")
	flag.IntVar(&o.ErroresPadron, "errores-padron", 25, "errores sembrados en el padrón")
	flag.IntVar(&o.Oferta, "oferta", 15000, "plazas de la oferta")
	flag.IntVar(&o.ErroresOferta, "errores-oferta", 25, "errores sembrados en la oferta")
	flag.StringVar(&o.Salida, "salida", "testdata/generados", "carpeta de salida")
	flag.Parse()
	esp, err := gendatos.Generar(o, esquema.Semillas)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("oferta: %d filas (%d plazas); padrón: %d registros; archivos en %s\n",
		esp.Oferta.Filas, esp.Oferta.Total, esp.Padron.Filas, o.Salida)
}
