// Comando migrate aplica las migraciones con goose: migrate up | down | status.
// Usa DATABASE_URL_MIGRACION (dueño del esquema); si no existe, DATABASE_URL.
package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	esquema "serums/backend/db"
)

func main() {
	if err := ejecutar(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func ejecutar() error {
	orden := "up"
	if len(os.Args) > 1 {
		orden = os.Args[1]
	}
	url := os.Getenv("DATABASE_URL_MIGRACION")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		return fmt.Errorf("defina DATABASE_URL_MIGRACION o DATABASE_URL")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer db.Close()
	goose.SetBaseFS(esquema.Migraciones)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	switch orden {
	case "up":
		return goose.Up(db, "migrations")
	case "down":
		return goose.Down(db, "migrations")
	case "status":
		return goose.Status(db, "migrations")
	default:
		return fmt.Errorf("orden desconocida %q (use up, down o status)", orden)
	}
}
