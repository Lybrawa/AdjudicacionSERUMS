// Package postgres es el adaptador de persistencia de las cargas (anillo de adaptadores, ADR 0001):
// implementa los puertos de carga/casosdeuso con SQL escrito a mano sobre pgx.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/carga"
	"serums/backend/internal/carga/casosdeuso"
	"serums/backend/internal/plataforma"
)

// UnidadDeTrabajo implementa casosdeuso.UnidadDeTrabajo con una transacción de PostgreSQL.
type UnidadDeTrabajo struct {
	Pool *pgxpool.Pool
}

// Ejecutar abre la transacción, entrega los repositorios ligados a ella y confirma o revierte.
func (u UnidadDeTrabajo) Ejecutar(ctx context.Context, fn func(casosdeuso.Repositorios) error) error {
	return plataforma.EnTransaccion(ctx, u.Pool, func(tx pgx.Tx) error { return fn(Repositorios(tx)) })
}

// Repositorios devuelve los repositorios ligados a tx. Lo usan también los módulos aún no migrados
// que registran cargas dentro de su propia transacción.
func Repositorios(tx pgx.Tx) casosdeuso.Repositorios {
	return casosdeuso.Repositorios{Cargas: Cargas{tx}, Auditoria: Auditor{tx}}
}

// Auditor implementa casosdeuso.Auditor sobre el registro encadenado.
type Auditor struct{ Tx pgx.Tx }

// Registrar añade la entrada en la transacción.
func (a Auditor) Registrar(ctx context.Context, e auditoria.Entrada) error {
	return auditoriapg.Registrar(ctx, a.Tx, e)
}

// Cargas implementa casosdeuso.RepositorioCargas.
type Cargas struct{ DB plataforma.Consultor }

// ColumnasCargaJSON son las columnas que llena EscanearCargaJSON.
const ColumnasCargaJSON = `id, tipo, institucion_id, reapertura_id, nombre_archivo, tamano_bytes, sha256_archivo,
	estado, motivo_estado, filas_totales, filas_con_error, subido_por, subido_en, analisis_antivirus`

// EscanearCargaJSON lee una fila con ColumnasCargaJSON y calcula si q puede descargarla.
func EscanearCargaJSON(f pgx.Row, q carga.Quien) (casosdeuso.CargaJSON, error) {
	var c casosdeuso.CargaJSON
	err := f.Scan(&c.ID, &c.Tipo, &c.InstitucionID, &c.ReaperturaID, &c.NombreArchivo, &c.TamanoBytes, &c.SHA256Archivo,
		&c.Estado, &c.MotivoEstado, &c.FilasTotales, &c.FilasConError, &c.SubidoPor, &c.SubidoEn, &c.AnalisisAntivirus)
	c.SubidoEn = c.SubidoEn.UTC()
	c.PuedeDescargar = carga.PuedeDescargar(c.Tipo, c.InstitucionID, q)
	return c, err
}

// Listar devuelve una página del registro de archivos y el total.
func (r Cargas) Listar(ctx context.Context, f casosdeuso.Filtro) ([]casosdeuso.CargaJSON, int, error) {
	var total int
	filtro := `FROM carga WHERE proceso_id = $1 AND ($2 = '' OR tipo = $2) AND ($3 = '' OR estado = $3)
		AND (NOT $4 OR institucion_id = $5) AND ($6 = '' OR id::text = $6)`
	if err := r.DB.QueryRow(ctx, `SELECT count(*) `+filtro, f.ProcesoID, f.Tipo, f.Estado, f.Acotada, f.Institucion, f.CargaID).Scan(&total); err != nil {
		return nil, 0, err
	}
	filas, err := r.DB.Query(ctx, `SELECT `+ColumnasCargaJSON+` `+filtro+` ORDER BY subido_en DESC, id LIMIT $7 OFFSET $8`,
		f.ProcesoID, f.Tipo, f.Estado, f.Acotada, f.Institucion, f.CargaID, f.Tamano, (f.Pagina-1)*f.Tamano)
	if err != nil {
		return nil, 0, err
	}
	cargas, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (casosdeuso.CargaJSON, error) {
		return EscanearCargaJSON(f, carga.Quien{})
	})
	return cargas, total, err
}

// Almacenado devuelve lo guardado de la carga, o nil si no existe.
func (r Cargas) Almacenado(ctx context.Context, id string) (*carga.Almacenado, error) {
	var a carga.Almacenado
	err := r.DB.QueryRow(ctx, `SELECT tipo, proceso_id, institucion_id, nombre_archivo, contenido, analisis_antivirus
		FROM carga WHERE id = $1`, id).Scan(&a.Tipo, &a.ProcesoID, &a.InstitucionID, &a.Nombre, &a.Cifrado, &a.Analisis)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// Institucion devuelve la institución de la carga; existe es false si no existe.
func (r Cargas) Institucion(ctx context.Context, id string) (*string, bool, error) {
	var institucion *string
	err := r.DB.QueryRow(ctx, "SELECT institucion_id FROM carga WHERE id = $1", id).Scan(&institucion)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	return institucion, err == nil, err
}

// Errores devuelve todos los errores de la carga, en orden de fila.
func (r Cargas) Errores(ctx context.Context, id string) ([]carga.ErrorFila, error) {
	filas, err := r.DB.Query(ctx, `SELECT fila, columna, valor, codigo_motivo, motivo FROM carga_error
		WHERE carga_id = $1 ORDER BY fila NULLS FIRST, id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (carga.ErrorFila, error) {
		var x carga.ErrorFila
		err := f.Scan(&x.Fila, &x.Columna, &x.Valor, &x.Codigo, &x.Motivo)
		return x, err
	})
}

// PendientesDeAnalisis devuelve hasta lote archivos con análisis PENDIENTE.
func (r Cargas) PendientesDeAnalisis(ctx context.Context, lote int) ([]casosdeuso.Pendiente, error) {
	filas, err := r.DB.Query(ctx, `SELECT id, contenido FROM carga WHERE analisis_antivirus = 'PENDIENTE'
		AND contenido IS NOT NULL ORDER BY subido_en LIMIT $1`, lote)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (casosdeuso.Pendiente, error) {
		var p casosdeuso.Pendiente
		err := f.Scan(&p.ID, &p.Cifrado)
		return p, err
	})
}

// FijarAnalisis guarda el resultado del análisis si la carga sigue PENDIENTE.
func (r Cargas) FijarAnalisis(ctx context.Context, id, estado string) error {
	_, err := r.DB.Exec(ctx, `UPDATE carga SET analisis_antivirus = $2 WHERE id = $1 AND analisis_antivirus = 'PENDIENTE'`,
		id, estado)
	return err
}
