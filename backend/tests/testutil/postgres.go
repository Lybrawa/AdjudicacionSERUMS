// Package testutil reúne los arneses de prueba compartidos: PostgreSQL real con testcontainers y
// sesiones de prueba sin pasar por Keycloak.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // driver database/sql para goose
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	esquema "serums/backend/db"
	catalogopg "serums/backend/internal/catalogo/postgres"
	"serums/backend/internal/plataforma"
)

const (
	usuarioDuenio = "serums_owner"
	claveDuenio   = "prueba-duenio"
	claveAPI      = "prueba-api"
	plantilla     = "serums_plantilla"
)

// BaseDePrueba es una base de datos nueva y migrada, exclusiva de una prueba.
type BaseDePrueba struct {
	// API se conecta con el rol serums_api, el mismo que usa la API en producción.
	API *pgxpool.Pool
	// Duenio se conecta como superusuario; sirve para simular alteraciones directas.
	Duenio *pgxpool.Pool
	// URLAPI es la cadena de conexión del rol serums_api.
	URLAPI string
}

var (
	unaVez      sync.Once
	errInicio   error
	host        string
	contadorBDs atomic.Int64
)

func iniciar() {
	ctx := context.Background()
	var c *tcpostgres.PostgresContainer
	var err error
	// Cuando varios paquetes de prueba arrancan a la vez, la detección del proveedor de Docker
	// falla a veces en Windows; se reintenta.
	for intento := 0; intento < 5; intento++ {
		c, err = tcpostgres.Run(ctx, "postgres:17",
			tcpostgres.WithDatabase(plantilla),
			tcpostgres.WithUsername(usuarioDuenio),
			tcpostgres.WithPassword(claveDuenio),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).WithStartupTimeout(90*time.Second)),
		)
		if err == nil {
			break
		}
		time.Sleep(time.Duration(500*(intento+1)) * time.Millisecond)
	}
	if err != nil {
		errInicio = fmt.Errorf("levantar PostgreSQL: %w", err)
		return
	}
	h, err := c.Host(ctx)
	if err != nil {
		errInicio = err
		return
	}
	p, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		errInicio = err
		return
	}
	host = fmt.Sprintf("%s:%s", h, p.Port())

	db, err := sql.Open("pgx", url(usuarioDuenio, claveDuenio, plantilla))
	if err != nil {
		errInicio = err
		return
	}
	defer db.Close()
	if err = Migrar(db); err != nil {
		errInicio = err
		return
	}
	if _, errInicio = db.Exec(fmt.Sprintf("ALTER ROLE serums_api LOGIN PASSWORD '%s'", claveAPI)); errInicio != nil {
		return
	}
	// Los catálogos sintéticos quedan en la plantilla: toda base de prueba los tiene.
	duenio, err := pgxpool.New(ctx, url(usuarioDuenio, claveDuenio, plantilla))
	if err != nil {
		errInicio = err
		return
	}
	defer duenio.Close()
	errInicio = plataforma.EnTransaccion(ctx, duenio, func(tx pgx.Tx) error {
		return catalogopg.Sembrar(ctx, tx, esquema.Semillas)
	})
}

// Migrar aplica todas las migraciones de goose sobre la conexión dada.
func Migrar(db *sql.DB) error {
	goose.SetBaseFS(esquema.Migraciones)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("migrar: %w", err)
	}
	return nil
}

func url(usuario, clave, base string) string {
	return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable", usuario, clave, host, base)
}

// Postgres devuelve una base nueva creada desde la plantilla migrada. Se borra al terminar la
// prueba. Si Docker no está disponible, la prueba falla con un mensaje claro.
func Postgres(t testing.TB) *BaseDePrueba {
	t.Helper()
	unaVez.Do(iniciar)
	if errInicio != nil {
		t.Fatalf("PostgreSQL de prueba no disponible (¿Docker está corriendo?): %v", errInicio)
	}
	ctx := context.Background()
	nombre := fmt.Sprintf("prueba_%d_%d", time.Now().UnixNano()%1_000_000, contadorBDs.Add(1))

	admin, err := pgxpool.New(ctx, url(usuarioDuenio, claveDuenio, "postgres"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if _, err = admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", nombre, plantilla)); err != nil {
		t.Fatalf("crear base de prueba: %v", err)
	}

	urlAPI := url("serums_api", claveAPI, nombre)
	api, err := pgxpool.New(ctx, urlAPI)
	if err != nil {
		t.Fatal(err)
	}
	duenio, err := pgxpool.New(ctx, url(usuarioDuenio, claveDuenio, nombre))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		api.Close()
		duenio.Close()
		a, err := pgxpool.New(context.Background(), url(usuarioDuenio, claveDuenio, "postgres"))
		if err == nil {
			_, _ = a.Exec(context.Background(), fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", nombre))
			a.Close()
		}
	})
	return &BaseDePrueba{API: api, Duenio: duenio, URLAPI: urlAPI}
}

// EjecutarSQL ejecuta varias sentencias como superusuario (por ejemplo, para forzar un estado).
func (b *BaseDePrueba) EjecutarSQL(t testing.TB, sentencias ...string) {
	t.Helper()
	for _, s := range sentencias {
		if strings.TrimSpace(s) == "" {
			continue
		}
		if _, err := b.Duenio.Exec(context.Background(), s); err != nil {
			t.Fatalf("SQL %q: %v", s, err)
		}
	}
}
