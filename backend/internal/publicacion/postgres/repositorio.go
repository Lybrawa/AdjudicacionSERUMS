// Package postgres implementa con PostgreSQL los puertos de la publicación (adaptador, ADR 0001) y
// conecta la cola de filas con el cierre del proceso.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/internal/publicacion"
	"serums/backend/internal/publicacion/casosdeuso"
)

// Cola implementa casosdeuso.Cola en la transacción del llamador.
type Cola struct{ Tx pgx.Tx }

// Ultima devuelve la secuencia y el hash de la última fila del proceso.
func (c Cola) Ultima(ctx context.Context, procesoID string) (int, *string, error) {
	var secuencia int
	var hash *string
	err := c.Tx.QueryRow(ctx, `SELECT secuencia, hash FROM publicacion WHERE proceso_id = $1 ORDER BY secuencia DESC LIMIT 1`,
		procesoID).Scan(&secuencia, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, nil
	}
	return secuencia, hash, err
}

// Insertar guarda la fila firmada.
func (c Cola) Insertar(ctx context.Context, procesoID string, f *publicacion.Fila) error {
	_, err := c.Tx.Exec(ctx, `INSERT INTO publicacion (proceso_id, secuencia, tipo, contenido, contenido_txt, hash_anterior, hash, firma)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, procesoID, f.Secuencia, f.Tipo, json.RawMessage(f.JSON), string(f.JSON),
		f.HashAnterior, f.Hash, f.Firma)
	return err
}

// Activar conecta la publicación con el cierre: cada cierre encola su fila (T122). Con f nil la
// desconecta.
func Activar(f *publicacion.Firmante) {
	if f == nil {
		procesopg.DespuesDeCerrar = nil
		return
	}
	procesopg.DespuesDeCerrar = func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, info proceso.CierreInfo, huellas []proceso.HuellaGuardada) error {
		return casosdeuso.FilaDeCierre(ctx, Cola{Tx: tx}, f, p, info, huellas, time.Now())
	}
}

// Listar devuelve las filas del proceso, en orden, con su estado de envío.
func Listar(ctx context.Context, q plataforma.Consultor, procesoID string) ([]publicacion.Publicacion, error) {
	filas, err := q.Query(ctx, `SELECT p.secuencia, p.tipo, p.contenido_txt, p.hash_anterior, p.hash, p.firma,
		e.commit_sha IS NOT NULL OR e.id IS NOT NULL, e.commit_sha
		FROM publicacion p
		LEFT JOIN LATERAL (SELECT id, commit_sha FROM publicacion_envio
		  WHERE proceso_id = p.proceso_id AND secuencia = p.secuencia AND resultado = 'OK' ORDER BY id LIMIT 1) e ON true
		WHERE p.proceso_id = $1 ORDER BY p.secuencia`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (publicacion.Publicacion, error) {
		var p publicacion.Publicacion
		var contenido string
		err := f.Scan(&p.Secuencia, &p.Tipo, &contenido, &p.HashAnterior, &p.Hash, &p.Firma, &p.Publicada, &p.CommitSHA)
		p.Contenido = json.RawMessage(contenido)
		return p, err
	})
}

// Registro implementa casosdeuso.Registro.
type Registro struct{ Pool *pgxpool.Pool }

// Listar devuelve las filas del proceso con su estado de envío.
func (r Registro) Listar(ctx context.Context, procesoID string) ([]publicacion.Publicacion, error) {
	return Listar(ctx, r.Pool, procesoID)
}

// UltimaSecuenciaHuellas devuelve la última secuencia del proceso con huellas vigentes (todas
// menos INCIDENTE), o 0.
func UltimaSecuenciaHuellas(ctx context.Context, q plataforma.Consultor, procesoID string) (int, error) {
	var ultima int
	err := q.QueryRow(ctx, `SELECT coalesce(max(secuencia), 0) FROM publicacion WHERE proceso_id = $1 AND tipo <> 'INCIDENTE'`,
		procesoID).Scan(&ultima)
	return ultima, err
}

// Envios implementa casosdeuso.Envios.
type Envios struct{ Pool *pgxpool.Pool }

// Pendientes devuelve las filas sin envío OK.
func (e Envios) Pendientes(ctx context.Context) ([]publicacion.Pendiente, error) {
	filas, err := e.Pool.Query(ctx, `SELECT p.proceso_id, pr.anio || '-' || pr.periodo, p.secuencia,
		(SELECT count(*) FROM publicacion_envio x WHERE x.proceso_id = p.proceso_id AND x.secuencia = p.secuencia)::int,
		extract(epoch FROM now() - (SELECT max(ocurrido_en) FROM publicacion_envio x
		  WHERE x.proceso_id = p.proceso_id AND x.secuencia = p.secuencia))::float8
		FROM publicacion p JOIN proceso pr ON pr.id = p.proceso_id
		WHERE NOT EXISTS (SELECT 1 FROM publicacion_envio x WHERE x.proceso_id = p.proceso_id
		  AND x.secuencia = p.secuencia AND x.resultado = 'OK')
		ORDER BY p.proceso_id, p.secuencia`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (publicacion.Pendiente, error) {
		var p publicacion.Pendiente
		var segundos *float64
		err := f.Scan(&p.ProcesoID, &p.Nombre, &p.Secuencia, &p.Intentos, &segundos)
		if segundos != nil {
			d := time.Duration(*segundos * float64(time.Second))
			p.Transcurrido = &d
		}
		return p, err
	})
}

// Contenidos devuelve el JSON de las filas hasta la secuencia dada.
func (e Envios) Contenidos(ctx context.Context, procesoID string, hasta int) ([]string, error) {
	filas, err := e.Pool.Query(ctx, `SELECT contenido_txt FROM publicacion WHERE proceso_id = $1 AND secuencia <= $2
		ORDER BY secuencia`, procesoID, hasta)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}

// Nombres devuelve los procesos con alguna fila.
func (e Envios) Nombres(ctx context.Context) ([]string, error) {
	filas, err := e.Pool.Query(ctx, `SELECT DISTINCT pr.anio || '-' || pr.periodo FROM publicacion p
		JOIN proceso pr ON pr.id = p.proceso_id ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}

// Registrar guarda un intento de envío.
func (e Envios) Registrar(ctx context.Context, p publicacion.Pendiente, resultado string, commit *string, detalle string) error {
	_, err := e.Pool.Exec(ctx, `INSERT INTO publicacion_envio (proceso_id, secuencia, intento, resultado, commit_sha, detalle)
		VALUES ($1, $2, $3, $4, $5, nullif($6, ''))`, p.ProcesoID, p.Secuencia, p.Intentos+1, resultado, commit, detalle)
	return err
}

// NuevoEnviador arma el enviador sobre PostgreSQL; plantilla es la carpeta pagina-publica/ (vacía
// para no copiar el sitio).
func NuevoEnviador(pool *pgxpool.Pool, destino casosdeuso.Destino, clavePublica []byte, plantilla string) *casosdeuso.Enviador {
	e := &casosdeuso.Enviador{Envios: Envios{Pool: pool}, Destino: destino, ClavePublica: clavePublica}
	if plantilla != "" {
		e.Plantilla = func(nombre string) ([]byte, error) {
			return os.ReadFile(filepath.Join(plantilla, nombre)) // #nosec G304 -- directorio de plantilla de la configuración y nombres fijos de ArchivosPlantilla
		}
	}
	return e
}
