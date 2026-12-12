// Comando seed carga los catálogos sintéticos de db/seed. Usa DATABASE_URL_MIGRACION (dueño del
// esquema, porque la API solo puede leer los catálogos).
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"

	esquema "serums/backend/db"
	catalogopg "serums/backend/internal/catalogo/postgres"
	"serums/backend/internal/plataforma"
)

func main() {
	if err := ejecutar(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func ejecutar() error {
	url := os.Getenv("DATABASE_URL_MIGRACION")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		return fmt.Errorf("defina DATABASE_URL_MIGRACION o DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := plataforma.NuevoPool(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		return catalogopg.Sembrar(ctx, tx, esquema.Semillas)
	}); err != nil {
		return err
	}
	fmt.Println("catálogos cargados")
	return nil
}
