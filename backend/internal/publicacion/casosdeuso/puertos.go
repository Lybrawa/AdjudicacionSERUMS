// Package casosdeuso contiene los casos de uso de la página pública de huellas (anillo de casos de
// uso, ADR 0001): encolar una fila firmada en la transacción del llamador y enviar las pendientes al
// sitio público. Habla con la base por los puertos de este archivo (publicacion/postgres) y con el
// sitio por Destino (publicacion/sitio).
package casosdeuso

import (
	"context"

	"serums/backend/internal/publicacion"
)

// Destino publica archivos del sitio público y devuelve el commit que los registra (si lo hay).
// Las rutas son relativas a la raíz del sitio (p. ej. procesos/2026-II.json).
type Destino interface {
	Publicar(ctx context.Context, archivos map[string][]byte, mensaje string) (commit string, err error)
	// Leer devuelve un archivo publicado (lo usa la verificación contra la copia pública).
	Leer(ctx context.Context, ruta string) ([]byte, error)
}

// Cola guarda las filas firmadas (patrón outbox, R-21) en la transacción del llamador.
type Cola interface {
	// Ultima devuelve la secuencia y el hash de la última fila del proceso (0 y nil si no hay).
	Ultima(ctx context.Context, procesoID string) (int, *string, error)
	Insertar(ctx context.Context, procesoID string, f *publicacion.Fila) error
}

// Envios lee las filas por enviar y registra cada intento (publicacion_envio).
type Envios interface {
	// Pendientes devuelve las filas sin envío OK, por proceso y en orden de secuencia.
	Pendientes(ctx context.Context) ([]publicacion.Pendiente, error)
	// Contenidos devuelve el JSON de las filas del proceso hasta la secuencia dada, en orden.
	Contenidos(ctx context.Context, procesoID string, hasta int) ([]string, error)
	// Nombres devuelve los procesos con alguna fila, el más reciente primero.
	Nombres(ctx context.Context) ([]string, error)
	Registrar(ctx context.Context, p publicacion.Pendiente, resultado string, commit *string, detalle string) error
}
