// Package esquema expone las migraciones SQL y los catálogos semilla embebidos en el binario.
package esquema

import "embed"

// Migraciones contiene los archivos de goose de db/migrations.
//
//go:embed migrations/*.sql
var Migraciones embed.FS

// Semillas contiene los catálogos sintéticos de db/seed.
//
//go:embed seed/*.csv
var Semillas embed.FS
