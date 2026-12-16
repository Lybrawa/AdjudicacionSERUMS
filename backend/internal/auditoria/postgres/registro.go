// Package postgres es el adaptador de persistencia del registro de auditoría (anillo de
// adaptadores, ADR 0001).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/auditoria/casosdeuso"
	"serums/backend/internal/plataforma"
)

// claveBloqueo serializa las inserciones en la cadena (pg_advisory_xact_lock).
const claveBloqueo int64 = 0x5e_a0d1_7000

// Registrar inserta la entrada en la misma transacción de la acción: toma la última entrada con
// bloqueo, calcula el hash y la inserta.
func Registrar(ctx context.Context, tx pgx.Tx, e auditoria.Entrada) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", claveBloqueo); err != nil {
		return err
	}
	anterior := auditoria.HashInicial
	err := tx.QueryRow(ctx, "SELECT hash FROM auditoria ORDER BY id DESC LIMIT 1").Scan(&anterior)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	e = auditoria.Preparar(e, time.Now())
	hash := auditoria.CalcularHash(anterior, e)
	_, err = tx.Exec(ctx, `INSERT INTO auditoria
		(ocurrido_en, usuario, rol, ip, accion, elemento_tipo, elemento_id, resultado, detalle, hash_anterior, hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		e.OcurridoEn, e.Usuario, e.Rol, e.IP, e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado,
		auditoria.DetalleCanonico(e.Detalle), anterior, hash)
	return err
}

// Repositorio implementa casosdeuso.Repositorio.
type Repositorio struct{ DB plataforma.Consultor }

// Recorrer entrega a fn cada entrada guardada, en orden; se detiene si fn devuelve false.
func (r Repositorio) Recorrer(ctx context.Context, fn func(auditoria.Registro) bool) error {
	filas, err := r.DB.Query(ctx, `SELECT id, ocurrido_en, usuario, rol, ip, accion, elemento_tipo,
		elemento_id, resultado, detalle, hash_anterior, hash FROM auditoria ORDER BY id`)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		var reg auditoria.Registro
		var detalle []byte
		if err := filas.Scan(&reg.ID, &reg.Entrada.OcurridoEn, &reg.Entrada.Usuario, &reg.Entrada.Rol,
			&reg.Entrada.IP, &reg.Entrada.Accion, &reg.Entrada.ElementoTipo, &reg.Entrada.ElementoID,
			&reg.Entrada.Resultado, &detalle, &reg.HashAnterior, &reg.Hash); err != nil {
			return err
		}
		reg.Entrada.Detalle = auditoria.DecodificarDetalle(detalle)
		if !fn(reg) {
			return nil
		}
	}
	return filas.Err()
}

// Una entrada pertenece al proceso si el proceso es el elemento, si aparece en la ruta rechazada
// por el middleware o si el detalle lo nombra (cargas, versiones y descargas).
const filtroProceso = `(elemento_id = $1 OR elemento_id LIKE '%' || $1 || '%' OR detalle->>'proceso_id' = $1)
	AND ($2 = '' OR accion = $2) AND ($3 = '' OR resultado = $3)
	AND ($4 = '' OR usuario ILIKE '%' || $4 || '%')`

// Consultar devuelve una página de la auditoría del proceso, la más reciente primero.
func (r Repositorio) Consultar(ctx context.Context, f casosdeuso.Filtro) ([]casosdeuso.EntradaJSON, int, error) {
	var total int
	if err := r.DB.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE `+filtroProceso, f.ProcesoID, f.Accion, f.Resultado, f.Usuario).Scan(&total); err != nil {
		return nil, 0, err
	}
	filas, err := r.DB.Query(ctx, `SELECT id, ocurrido_en, usuario, rol, ip, accion, elemento_tipo, elemento_id, resultado,
		detalle, hash FROM auditoria WHERE `+filtroProceso+` ORDER BY id DESC LIMIT $5 OFFSET $6`,
		f.ProcesoID, f.Accion, f.Resultado, f.Usuario, f.Tamano, (f.Pagina-1)*f.Tamano)
	if err != nil {
		return nil, 0, err
	}
	entradas, err := pgx.CollectRows(filas, func(fila pgx.CollectableRow) (casosdeuso.EntradaJSON, error) {
		var e casosdeuso.EntradaJSON
		var detalle []byte
		err := fila.Scan(&e.ID, &e.OcurridoEn, &e.Usuario, &e.Rol, &e.IP, &e.Accion, &e.ElementoTipo, &e.ElementoID,
			&e.Resultado, &detalle, &e.Hash)
		if err == nil && len(detalle) > 0 {
			err = json.Unmarshal(detalle, &e.Detalle)
		}
		e.OcurridoEn = e.OcurridoEn.UTC()
		return e, err
	})
	return entradas, total, err
}

// Acciones devuelve las acciones distintas de la auditoría del proceso, en orden alfabético.
func (r Repositorio) Acciones(ctx context.Context, procesoID string) ([]string, error) {
	filas, err := r.DB.Query(ctx, `SELECT DISTINCT accion FROM auditoria
		WHERE (elemento_id = $1 OR elemento_id LIKE '%' || $1 || '%' OR detalle->>'proceso_id' = $1) ORDER BY accion`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}
