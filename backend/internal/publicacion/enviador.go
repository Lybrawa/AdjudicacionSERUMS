package publicacion

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ArchivosPlantilla son los archivos del sitio público que se copian en el primer envío.
var ArchivosPlantilla = []string{"index.html", "app.js", "estilos.css", "_headers", "verificar.sh"}

// Enviador sube al destino las filas que aún no tienen un envío OK, en orden de secuencia y con
// reintentos de espera creciente; cada intento queda en publicacion_envio (R-21, principio II).
type Enviador struct {
	Pool         *pgxpool.Pool
	Destino      Destino
	ClavePublica []byte // PEM SPKI
	Plantilla    string // carpeta pagina-publica/; vacía para no copiar el sitio
	// Espera da cuánto esperar antes del intento n+1 de una fila (por defecto 2^n s, máximo 10 min).
	Espera       func(intentos int) time.Duration
	sitioEnviado bool
}

func (e *Enviador) espera(n int) time.Duration {
	if e.Espera != nil {
		return e.Espera(n)
	}
	d := time.Duration(1<<min(n, 10)) * time.Second
	return min(d, 10*time.Minute)
}

type pendiente struct {
	procesoID, nombre string
	secuencia         int
	intentos          int
	// transcurrido desde el último intento, medido con el reloj de la base (nil si no hubo).
	transcurrido *float64
}

// EnviarPendientes hace una pasada: por cada proceso, envía en orden sus filas pendientes y se
// detiene en la primera que falla, para que el archivo público nunca tenga huecos.
func (e *Enviador) EnviarPendientes(ctx context.Context) error {
	filas, err := e.Pool.Query(ctx, `SELECT p.proceso_id, pr.anio || '-' || pr.periodo, p.secuencia,
		(SELECT count(*) FROM publicacion_envio x WHERE x.proceso_id = p.proceso_id AND x.secuencia = p.secuencia)::int,
		extract(epoch FROM now() - (SELECT max(ocurrido_en) FROM publicacion_envio x
		  WHERE x.proceso_id = p.proceso_id AND x.secuencia = p.secuencia))::float8
		FROM publicacion p JOIN proceso pr ON pr.id = p.proceso_id
		WHERE NOT EXISTS (SELECT 1 FROM publicacion_envio x WHERE x.proceso_id = p.proceso_id
		  AND x.secuencia = p.secuencia AND x.resultado = 'OK')
		ORDER BY p.proceso_id, p.secuencia`)
	if err != nil {
		return err
	}
	pendientes, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (pendiente, error) {
		var p pendiente
		err := f.Scan(&p.procesoID, &p.nombre, &p.secuencia, &p.intentos, &p.transcurrido)
		return p, err
	})
	if err != nil {
		return err
	}
	detenido := map[string]bool{}
	for _, p := range pendientes {
		if detenido[p.procesoID] {
			continue
		}
		if p.transcurrido != nil && time.Duration(*p.transcurrido*float64(time.Second)) < e.espera(p.intentos) {
			detenido[p.procesoID] = true
			continue
		}
		if err := e.enviar(ctx, p); err != nil {
			detenido[p.procesoID] = true
			slog.Warn("no se pudo publicar una fila; se reintentará", "proceso", p.nombre, "secuencia", p.secuencia, "error", err)
		}
	}
	return nil
}

// archivoProceso arma procesos/<anio>-<periodo>.json con las filas hasta la secuencia dada.
type consultor interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func archivoProceso(ctx context.Context, q consultor, procesoID string, hasta int) ([]byte, error) {
	filas, err := q.Query(ctx, `SELECT contenido_txt FROM publicacion WHERE proceso_id = $1 AND secuencia <= $2
		ORDER BY secuencia`, procesoID, hasta)
	if err != nil {
		return nil, err
	}
	textos, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	lista := make([]json.RawMessage, len(textos))
	for i, t := range textos {
		lista[i] = json.RawMessage(t)
	}
	return json.MarshalIndent(lista, "", "  ")
}

func (e *Enviador) enviar(ctx context.Context, p pendiente) error {
	contenido, err := archivoProceso(ctx, e.Pool, p.procesoID, p.secuencia)
	if err != nil {
		return err
	}
	indice, err := e.indice(ctx)
	if err != nil {
		return err
	}
	archivos := map[string][]byte{
		"procesos/" + p.nombre + ".json": contenido,
		"procesos/indice.json":           indice,
		"clave-publica.pem":              e.ClavePublica,
	}
	if !e.sitioEnviado && e.Plantilla != "" {
		for _, nombre := range ArchivosPlantilla {
			b, err := os.ReadFile(filepath.Join(e.Plantilla, nombre)) // #nosec G304 -- directorio de plantilla de la configuración y nombres fijos de ArchivosPlantilla
			if err != nil {
				return fmt.Errorf("plantilla del sitio público: %w", err)
			}
			archivos[nombre] = b
		}
	}
	commit, errEnvio := e.Destino.Publicar(ctx, archivos, fmt.Sprintf("Proceso %s: fila %d", p.nombre, p.secuencia))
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
	if _, err := e.Pool.Exec(ctx, `INSERT INTO publicacion_envio (proceso_id, secuencia, intento, resultado, commit_sha, detalle)
		VALUES ($1, $2, $3, $4, $5, nullif($6, ''))`, p.procesoID, p.secuencia, p.intentos+1, resultado, sha, detalle); err != nil {
		return err
	}
	return errEnvio
}

// indice lista los procesos con alguna fila, para que la página pública los encuentre.
func (e *Enviador) indice(ctx context.Context) ([]byte, error) {
	filas, err := e.Pool.Query(ctx, `SELECT DISTINCT pr.anio || '-' || pr.periodo FROM publicacion p
		JOIN proceso pr ON pr.id = p.proceso_id ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	nombres, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"procesos": nombres})
}
