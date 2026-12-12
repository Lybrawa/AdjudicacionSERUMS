package httpapi

import (
	"context"
	"log/slog"
	"time"
)

// Tarea es un trabajo periódico dentro de la API.
type Tarea struct {
	Nombre   string
	Cada     time.Duration
	Ejecutar func(ctx context.Context) error
}

// SegundoPlano agrupa las tareas periódicas de la API (las arma internal/composicion).
type SegundoPlano struct {
	Tareas []Tarea
}

// Ejecutar corre cada tarea con su intervalo hasta que el contexto termine.
func (s *SegundoPlano) Ejecutar(ctx context.Context) {
	for _, t := range s.Tareas {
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
