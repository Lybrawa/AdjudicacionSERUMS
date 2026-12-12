// Package casosdeuso contiene el caso de uso de los catálogos (anillo de casos de uso, ADR 0001):
// sembrarlos desde los CSV. Guarda las filas por el puerto Destino; catalogo/postgres lo implementa.
package casosdeuso

import (
	"context"
	"fmt"
	"io/fs"

	"serums/backend/internal/catalogo"
)

// Destino guarda las filas de un archivo de semilla; las existentes no se tocan.
type Destino interface {
	Insertar(ctx context.Context, archivo string, filas [][]any) error
}

// Sembrar lee los catálogos y los guarda en orden. Si falta o está mal un CSV, falla antes de
// guardar nada.
func Sembrar(ctx context.Context, d Destino, fsys fs.FS) error {
	lotes, err := catalogo.Leer(fsys)
	if err != nil {
		return err
	}
	for _, l := range lotes {
		if err := d.Insertar(ctx, l.Archivo, l.Filas); err != nil {
			return fmt.Errorf("%s: %w", l.Archivo, err)
		}
	}
	return nil
}
