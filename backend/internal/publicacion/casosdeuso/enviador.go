package casosdeuso

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"serums/backend/internal/publicacion"
)

// Enviador sube al destino las filas que aún no tienen un envío OK, en orden de secuencia y con
// reintentos de espera creciente; cada intento queda registrado (R-21, principio II).
type Enviador struct {
	Envios       Envios
	Destino      Destino
	ClavePublica []byte // PEM SPKI
	// Plantilla lee un archivo del sitio público para el primer envío; nil para no copiar el sitio.
	Plantilla func(nombre string) ([]byte, error)
	// Espera da cuánto esperar antes del intento n+1 de una fila (por defecto EsperaPorDefecto).
	Espera       func(intentos int) time.Duration
	sitioEnviado bool
}

func (e *Enviador) espera(n int) time.Duration {
	if e.Espera != nil {
		return e.Espera(n)
	}
	return publicacion.EsperaPorDefecto(n)
}

// EnviarPendientes hace una pasada: por cada proceso, envía en orden sus filas pendientes y se
// detiene en la primera que falla, para que el archivo público nunca tenga huecos.
func (e *Enviador) EnviarPendientes(ctx context.Context) error {
	pendientes, err := e.Envios.Pendientes(ctx)
	if err != nil {
		return err
	}
	detenido := map[string]bool{}
	for _, p := range pendientes {
		if detenido[p.ProcesoID] {
			continue
		}
		if p.Transcurrido != nil && *p.Transcurrido < e.espera(p.Intentos) {
			detenido[p.ProcesoID] = true
			continue
		}
		if err := e.enviar(ctx, p); err != nil {
			detenido[p.ProcesoID] = true
			slog.Warn("no se pudo publicar una fila; se reintentará", "proceso", p.Nombre, "secuencia", p.Secuencia, "error", err)
		}
	}
	return nil
}

func (e *Enviador) enviar(ctx context.Context, p publicacion.Pendiente) error {
	textos, err := e.Envios.Contenidos(ctx, p.ProcesoID, p.Secuencia)
	if err != nil {
		return err
	}
	contenido, err := publicacion.ArchivoProceso(textos)
	if err != nil {
		return err
	}
	nombres, err := e.Envios.Nombres(ctx)
	if err != nil {
		return err
	}
	indice, err := publicacion.Indice(nombres)
	if err != nil {
		return err
	}
	archivos := map[string][]byte{
		publicacion.RutaProceso(p.Nombre): contenido,
		publicacion.RutaIndice:            indice,
		publicacion.RutaClavePublica:      e.ClavePublica,
	}
	if !e.sitioEnviado && e.Plantilla != nil {
		for _, nombre := range publicacion.ArchivosPlantilla {
			b, err := e.Plantilla(nombre)
			if err != nil {
				return fmt.Errorf("plantilla del sitio público: %w", err)
			}
			archivos[nombre] = b
		}
	}
	commit, errEnvio := e.Destino.Publicar(ctx, archivos, fmt.Sprintf("Proceso %s: fila %d", p.Nombre, p.Secuencia))
	resultado, detalle := "OK", ""
	var sha *string
	if errEnvio != nil {
		resultado, detalle = "ERROR", errEnvio.Error()
	} else {
		e.sitioEnviado = true
		if commit != "" {
			sha = &commit
		}
	}
	if err := e.Envios.Registrar(ctx, p, resultado, sha, detalle); err != nil {
		return err
	}
	return errEnvio
}
