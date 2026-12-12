// Package catalogo describe los catálogos: instituciones, establecimientos, ubigeo, profesiones,
// grados de dificultad, claves de regla e hitos (entidades, ADR 0001). Lee los CSV de semilla y
// arma las filas con sus columnas normalizadas; catalogo/postgres las guarda.
package catalogo

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"path"

	"serums/backend/internal/carga"
)

// Archivos de semilla, en el orden en que se cargan (las claves foráneas lo exigen).
const (
	Instituciones    = "instituciones.csv"
	Ubigeo           = "ubigeo.csv"
	Establecimientos = "establecimientos.csv"
	Profesiones      = "profesiones.csv"
	Grados           = "grados.csv"
	ClavesRegla      = "claves_regla.csv"
	Hitos            = "hitos_cronograma.csv"
)

// Orden es el orden de carga de los archivos.
var Orden = []string{Instituciones, Ubigeo, Establecimientos, Profesiones, Grados, ClavesRegla, Hitos}

// Lote son las filas de un archivo, listas para insertar.
type Lote struct {
	Archivo string
	Filas   [][]any
}

// LeerCSV lee seed/<nombre> y devuelve sus filas sin el encabezado.
func LeerCSV(fsys fs.FS, nombre string) ([][]string, error) {
	f, err := fsys.Open(path.Join("seed", nombre))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", nombre, err)
	}
	if len(filas) < 2 {
		return nil, fmt.Errorf("%s está vacío", nombre)
	}
	return filas[1:], nil
}

// Fila arma los valores de una fila del archivo; las columnas normalizadas se calculan con
// carga.Normalizar (RN-020).
func Fila(archivo string, f []string) []any {
	switch archivo {
	case Instituciones:
		return []any{f[0], f[1], carga.Normalizar(f[1]), f[2]}
	case Ubigeo:
		return []any{f[0], f[1], f[2], f[3], carga.Normalizar(f[1]), carga.Normalizar(f[2]), carga.Normalizar(f[3])}
	case Establecimientos:
		return []any{f[0], f[1], f[2], f[3]}
	case Profesiones:
		return []any{f[0], f[1], carga.Normalizar(f[1])}
	case Grados:
		return []any{f[0]}
	case ClavesRegla:
		return []any{f[0], f[1], f[2] == "true", f[3]}
	case Hitos:
		return []any{f[0], f[1], f[2], f[3], f[4] == "true"}
	}
	return nil
}

// Leer lee todos los archivos de semilla, en orden.
func Leer(fsys fs.FS) ([]Lote, error) {
	lotes := make([]Lote, 0, len(Orden))
	for _, archivo := range Orden {
		filas, err := LeerCSV(fsys, archivo)
		if err != nil {
			return nil, err
		}
		l := Lote{Archivo: archivo, Filas: make([][]any, len(filas))}
		for i, f := range filas {
			l.Filas[i] = Fila(archivo, f)
		}
		lotes = append(lotes, l)
	}
	return lotes, nil
}
