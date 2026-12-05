package httpapi

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/acceso"
	"serums/backend/internal/plataforma"
)

// Tarea es un trabajo periódico dentro de la API.
type Tarea struct {
	Nombre   string
	Cada     time.Duration
	Ejecutar func(ctx context.Context) error
}

// SegundoPlano agrupa las tareas periódicas de la API.
type SegundoPlano struct {
	pool   *pgxpool.Pool
	Tareas []Tarea
}

// ProcesosEnSegundoPlano prepara las tareas periódicas: limpieza de sesiones e idempotencia, y las
// que agregan las funcionalidades (verificación de huellas y publicación).
func ProcesosEnSegundoPlano(cfg plataforma.Config, pool *pgxpool.Pool, cif *plataforma.Cifrador) (*SegundoPlano, error) {
	s := &SegundoPlano{pool: pool}
	s.Tareas = append(s.Tareas, Tarea{Nombre: "purgar-idempotencia", Cada: time.Hour,
		Ejecutar: AlmacenIdempotenciaPG{Pool: pool}.Purgar})
	for _, extra := range tareasExtra {
		t, err := extra(cfg, pool, cif)
		if err != nil {
			return nil, err
		}
		s.Tareas = append(s.Tareas, t...)
	}
	return s, nil
}

// tareasExtra las registran las funcionalidades que necesitan trabajo periódico.
var tareasExtra []func(plataforma.Config, *pgxpool.Pool, *plataforma.Cifrador) ([]Tarea, error)

// Ejecutar corre cada tarea con su intervalo hasta que el contexto termine.
func (s *SegundoPlano) Ejecutar(ctx context.Context, almacen *acceso.Almacen) {
	tareas := append([]Tarea{{Nombre: "purgar-sesiones", Cada: 10 * time.Minute, Ejecutar: almacen.Purgar}}, s.Tareas...)
	for _, t := range tareas {
		go func(t Tarea) {
			ticker := time.NewTicker(t.Cada)
			defer ticker.Stop()
			for {
				if err := t.Ejecutar(ctx); err != nil && ctx.Err() == nil {
					slog.Error("tarea en segundo plano falló", "tarea", t.Nombre, "error", err)
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}(t)
	}
	<-ctx.Done()
}
