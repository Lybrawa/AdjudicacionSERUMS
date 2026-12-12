// Package postgres es el adaptador de persistencia de la oferta (anillo de adaptadores, ADR 0001):
// implementa los puertos de oferta/casosdeuso con SQL escrito a mano sobre pgx (R-03) y registra
// la oferta como fuente de integridad del proceso. Lo cubren tests/integration/oferta_*_test.go y
// tests/contract/oferta_test.go.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/carga"
	cargapg "serums/backend/internal/carga/postgres"
	"serums/backend/internal/oferta"
	"serums/backend/internal/oferta/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// NuevoServicio une los casos de uso de la oferta con este adaptador.
func NuevoServicio(pool *pgxpool.Pool, cif *plataforma.Cifrador, esc antivirus.Escaner) *casosdeuso.Servicio {
	return &casosdeuso.Servicio{UT: UnidadDeTrabajo{Pool: pool, Cifrador: cif}, Antivirus: esc}
}

// UnidadDeTrabajo implementa casosdeuso.UnidadDeTrabajo con una transacción de PostgreSQL.
type UnidadDeTrabajo struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
}

// Ejecutar abre la transacción, entrega los repositorios ligados a ella y confirma o revierte.
func (u UnidadDeTrabajo) Ejecutar(ctx context.Context, fn func(casosdeuso.Repositorios) error) error {
	return plataforma.EnTransaccion(ctx, u.Pool, func(tx pgx.Tx) error {
		return fn(casosdeuso.Repositorios{Oferta: Oferta{tx},
			Procesos: procesopg.Operaciones{Tx: tx, Elemento: proceso.ElementoOferta},
			Cargas:   cargas{tx, u.Cifrador}, Auditoria: auditor{tx}})
	})
}

type auditor struct{ tx pgx.Tx }

func (a auditor) Registrar(ctx context.Context, e auditoria.Entrada) error {
	return auditoriapg.Registrar(ctx, a.tx, e)
}

type cargas struct {
	tx  pgx.Tx
	cif *plataforma.Cifrador
}

func (c cargas) Registrar(ctx context.Context, k *carga.Carga, errores []carga.ErrorFila) error {
	return cargapg.RegistrarCarga(ctx, c.tx, c.cif, k, errores)
}

func (c cargas) Aprobar(ctx context.Context, id string) error {
	_, err := c.tx.Exec(ctx, `UPDATE carga SET estado = 'APROBADA' WHERE id = $1 AND estado = 'ACEPTADA'`, id)
	return err
}

const columnasVersion = `id, proceso_id, numero, ambito, estado, carga_id, creado_por, creado_en,
	aprobado_por, aprobado_en, resolucion, observaciones`

const (
	sqlVersiones = `SELECT ` + columnasVersion + ` FROM oferta_version
		WHERE proceso_id = $1 AND ambito = $2 ORDER BY numero DESC`
	sqlVigente = `SELECT ` + columnasVersion + ` FROM oferta_version
		WHERE proceso_id = $1 AND ambito = $2 AND estado <> 'REEMPLAZADA'`
	sqlVersionDe  = `SELECT ` + columnasVersion + ` FROM oferta_version WHERE id = $1 AND proceso_id = $2`
	sqlSiguiente  = `SELECT coalesce(max(numero), 0) + 1 FROM oferta_version WHERE proceso_id = $1 AND ambito = $2`
	sqlReemplazar = `UPDATE oferta_version SET estado = 'REEMPLAZADA'
		WHERE proceso_id = $1 AND ambito = $2 AND estado <> 'REEMPLAZADA'`
	sqlInsertarVersion = `INSERT INTO oferta_version (proceso_id, numero, ambito, estado, origen, carga_id, creado_por, reapertura_id)
		VALUES ($1, $2, $3, 'BORRADOR', $4, $5, $6, $7) RETURNING ` + columnasVersion
	sqlContarPlazas = `SELECT count(*) FROM plaza WHERE oferta_version_id = $1
		AND ($2 = '' OR profesion_codigo = $2) AND ($3 = '' OR institucion_id = $3)`
	sqlPlazas = `SELECT p.institucion_id, p.codigo_renipress, e.nombre, p.ubigeo, u.departamento, u.provincia,
		u.distrito, p.profesion_codigo, p.modalidad, p.grado_dificultad, p.cantidad
		FROM plaza p
		JOIN establecimiento e ON e.codigo_renipress = p.codigo_renipress
		JOIN ubigeo u ON u.codigo = p.ubigeo
		WHERE p.oferta_version_id = $1 AND ($2 = '' OR p.profesion_codigo = $2) AND ($3 = '' OR p.institucion_id = $3)
		ORDER BY p.fila_origen LIMIT $4 OFFSET $5`
	sqlAprobada = `SELECT EXISTS (SELECT 1 FROM oferta_version
		WHERE proceso_id = $1 AND ambito = 'NACIONAL' AND estado = 'APROBADA')`
	sqlTotales = `SELECT oferta_version_id, profesion_codigo, modalidad, institucion_id, sum(cantidad)::int
		FROM plaza WHERE oferta_version_id = ANY($1)
		GROUP BY oferta_version_id, profesion_codigo, modalidad, institucion_id`
)

func escanearVersion(f pgx.Row) (*oferta.Version, error) {
	var v oferta.Version
	err := f.Scan(&v.ID, &v.ProcesoID, &v.Numero, &v.Ambito, &v.Estado, &v.CargaID, &v.CreadoPor, &v.CreadoEn,
		&v.AprobadoPor, &v.AprobadoEn, &v.Resolucion, &v.Observaciones)
	return &v, err
}

// versionONil devuelve nil (sin error) si la fila no existe.
func versionONil(f pgx.Row) (*oferta.Version, error) {
	v, err := escanearVersion(f)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

// Oferta implementa casosdeuso.RepositorioOferta.
type Oferta struct{ Tx pgx.Tx }

// Version devuelve la versión del proceso, o nil si no existe.
func (o Oferta) Version(ctx context.Context, procesoID, versionID string, bloquear bool) (*oferta.Version, error) {
	sql := sqlVersionDe
	if bloquear {
		sql += ` FOR UPDATE`
	}
	return versionONil(o.Tx.QueryRow(ctx, sql, versionID, procesoID))
}

// Vigente devuelve la versión no reemplazada del ámbito, o nil.
func (o Oferta) Vigente(ctx context.Context, procesoID, ambito string) (*oferta.Version, error) {
	return versionONil(o.Tx.QueryRow(ctx, sqlVigente, procesoID, ambito))
}

// Versiones devuelve el historial de un ámbito, la más reciente primero.
func (o Oferta) Versiones(ctx context.Context, procesoID, ambito string) ([]*oferta.Version, error) {
	filas, err := o.Tx.Query(ctx, sqlVersiones, procesoID, ambito)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (*oferta.Version, error) { return escanearVersion(f) })
}

// Totales llena los totales de cada versión con una sola consulta.
func (o Oferta) Totales(ctx context.Context, vs []*oferta.Version) error {
	ids := make([]string, len(vs))
	for i, v := range vs {
		ids[i] = v.ID
		v.Totales = oferta.NuevosTotales()
	}
	filas, err := o.Tx.Query(ctx, sqlTotales, ids)
	if err != nil {
		return err
	}
	defer filas.Close()
	porID := make(map[string]*oferta.Version, len(vs))
	for _, v := range vs {
		porID[v.ID] = v
	}
	for filas.Next() {
		var id, prof, mod, inst string
		var n int
		if err := filas.Scan(&id, &prof, &mod, &inst, &n); err != nil {
			return err
		}
		porID[id].Totales.Sumar(prof, mod, inst, n)
	}
	return filas.Err()
}

// Insertar reemplaza la versión vigente del ámbito y crea la nueva con sus plazas por COPY.
func (o Oferta) Insertar(ctx context.Context, nv casosdeuso.NuevaVersion, plazas []oferta.Plaza) (*oferta.Version, error) {
	var numero int
	if err := o.Tx.QueryRow(ctx, sqlSiguiente, nv.ProcesoID, nv.Ambito).Scan(&numero); err != nil {
		return nil, err
	}
	// La carga de una versión que se reemplaza sin haberse aprobado queda NO_APROBADA (R-18).
	if _, err := o.Tx.Exec(ctx, `UPDATE carga SET estado = 'NO_APROBADA', motivo_estado = 'Oferta reemplazada por una carga nueva'
		WHERE estado = 'ACEPTADA' AND id IN (SELECT carga_id FROM oferta_version
		  WHERE proceso_id = $1 AND ambito = $2 AND estado <> 'REEMPLAZADA' AND carga_id IS NOT NULL)`, nv.ProcesoID, nv.Ambito); err != nil {
		return nil, err
	}
	if _, err := o.Tx.Exec(ctx, sqlReemplazar, nv.ProcesoID, nv.Ambito); err != nil {
		return nil, err
	}
	var origenCarga *string // nula en una consolidación o una restauración
	if nv.CargaID != "" {
		origenCarga = &nv.CargaID
	}
	v, err := escanearVersion(o.Tx.QueryRow(ctx, sqlInsertarVersion, nv.ProcesoID, numero, nv.Ambito, nv.Origen, origenCarga,
		nv.Usuario, nv.Reapertura))
	if err != nil {
		return nil, err
	}
	if err := copiarPlazas(ctx, o.Tx, v.ID, plazas); err != nil {
		return nil, err
	}
	v.Totales = oferta.TotalesDePlazas(plazas)
	return v, nil
}

func copiarPlazas(ctx context.Context, tx pgx.Tx, versionID string, plazas []oferta.Plaza) error {
	filas := make([][]any, len(plazas))
	for i, p := range plazas {
		filas[i] = []any{versionID, p.FilaOrigen, p.InstitucionID, p.CodigoRenipress, p.Ubigeo, p.Profesion,
			p.Modalidad, p.Grado, p.Cantidad}
	}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"plaza"}, []string{"oferta_version_id", "fila_origen",
		"institucion_id", "codigo_renipress", "ubigeo", "profesion_codigo", "modalidad", "grado_dificultad",
		"cantidad"}, pgx.CopyFromRows(filas))
	return err
}

// Aprobar deja la versión APROBADA con la resolución.
func (o Oferta) Aprobar(ctx context.Context, versionID, usuario, resolucion string) (*oferta.Version, error) {
	return escanearVersion(o.Tx.QueryRow(ctx, `UPDATE oferta_version SET estado = 'APROBADA', aprobado_por = $2,
		aprobado_en = now(), resolucion = $3 WHERE id = $1 RETURNING `+columnasVersion, versionID, usuario, resolucion))
}

// Devolver deja la versión DEVUELTA con las observaciones.
func (o Oferta) Devolver(ctx context.Context, versionID, observaciones string) (*oferta.Version, error) {
	return escanearVersion(o.Tx.QueryRow(ctx, `UPDATE oferta_version SET estado = 'DEVUELTA', observaciones = $2
		WHERE id = $1 RETURNING `+columnasVersion, versionID, observaciones))
}

// Plazas devuelve una página de plazas de la versión y el total que cumple el filtro.
func (o Oferta) Plazas(ctx context.Context, versionID, profesion, institucion string, pagina, tamano int) ([]oferta.PlazaDetalle, int, error) {
	var total int
	if err := o.Tx.QueryRow(ctx, sqlContarPlazas, versionID, profesion, institucion).Scan(&total); err != nil {
		return nil, 0, err
	}
	filas, err := o.Tx.Query(ctx, sqlPlazas, versionID, profesion, institucion, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, 0, err
	}
	ps, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (oferta.PlazaDetalle, error) {
		var p oferta.PlazaDetalle
		err := f.Scan(&p.InstitucionID, &p.CodigoRenipress, &p.Establecimiento, &p.Ubigeo, &p.Departamento,
			&p.Provincia, &p.Distrito, &p.Profesion, &p.Modalidad, &p.Grado, &p.Cantidad)
		return p, err
	})
	return ps, total, err
}

// Avance devuelve, por institución, su carga parcial vigente y cuántas plazas suma.
func (o Oferta) Avance(ctx context.Context, procesoID string) ([]oferta.AvanceInstitucion, error) {
	filas, err := o.Tx.Query(ctx, `SELECT i.id, i.nombre, v.id, coalesce(sum(p.cantidad), 0)::int
		FROM institucion i
		LEFT JOIN oferta_version v ON v.proceso_id = $1 AND v.ambito = i.id AND v.estado <> 'REEMPLAZADA'
		LEFT JOIN plaza p ON p.oferta_version_id = v.id
		GROUP BY i.id, i.nombre, v.id ORDER BY i.nombre`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (oferta.AvanceInstitucion, error) {
		var x oferta.AvanceInstitucion
		err := f.Scan(&x.InstitucionID, &x.Nombre, &x.VersionID, &x.TotalPlazas)
		x.Cargo = x.VersionID != nil
		return x, err
	})
}

// PlazasParciales devuelve las plazas de la carga parcial vigente de cada institución.
func (o Oferta) PlazasParciales(ctx context.Context, procesoID string) ([]oferta.Plaza, error) {
	filas, err := o.Tx.Query(ctx, `SELECT p.institucion_id, p.codigo_renipress, p.ubigeo, p.profesion_codigo,
		p.modalidad, p.grado_dificultad, p.cantidad
		FROM oferta_version v JOIN plaza p ON p.oferta_version_id = v.id AND p.institucion_id = v.ambito
		WHERE v.proceso_id = $1 AND v.ambito <> 'NACIONAL' AND v.estado <> 'REEMPLAZADA'
		ORDER BY v.ambito, p.fila_origen`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (oferta.Plaza, error) {
		var x oferta.Plaza
		err := f.Scan(&x.InstitucionID, &x.CodigoRenipress, &x.Ubigeo, &x.Profesion, &x.Modalidad, &x.Grado, &x.Cantidad)
		return x, err
	})
}

// InstitucionesFuera devuelve las instituciones del catálogo que no están en la lista.
func (o Oferta) InstitucionesFuera(ctx context.Context, incluidas []string) ([]string, error) {
	filas, err := o.Tx.Query(ctx, `SELECT id FROM institucion WHERE id <> ALL($1) ORDER BY id`, incluidas)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}

// Catalogo lee los catálogos de instituciones, ubigeos, establecimientos y profesiones.
func (o Oferta) Catalogo(ctx context.Context) (*oferta.Catalogo, error) {
	return catalogo(ctx, o.Tx)
}

func catalogo(ctx context.Context, q plataforma.Consultor) (*oferta.Catalogo, error) {
	c := oferta.NuevoCatalogo()
	consultas := []struct {
		sql string
		fn  func(v []string)
	}{
		{`SELECT id FROM institucion`, func(v []string) { c.AgregarInstitucion(v[0]) }},
		{`SELECT codigo, departamento, provincia, distrito FROM ubigeo`, func(v []string) { c.AgregarUbigeo(v[0], v[1], v[2], v[3]) }},
		{`SELECT codigo_renipress, ubigeo, institucion_id FROM establecimiento`, func(v []string) { c.AgregarEstablecimiento(v[0], v[1], v[2]) }},
		{`SELECT codigo, nombre FROM profesion`, func(v []string) { c.AgregarProfesion(v[0], v[1]) }},
	}
	for _, cs := range consultas {
		filas, err := q.Query(ctx, cs.sql)
		if err != nil {
			return nil, err
		}
		for filas.Next() {
			vals, err := filas.Values()
			if err != nil {
				filas.Close()
				return nil, err
			}
			texto := make([]string, len(vals))
			for i, x := range vals {
				texto[i], _ = x.(string)
			}
			cs.fn(texto)
		}
		filas.Close()
		if err := filas.Err(); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// CargarCatalogo lee los catálogos y admite las profesiones de la configuración vigente.
func CargarCatalogo(ctx context.Context, q plataforma.Consultor, procesoID string) (*oferta.Catalogo, error) {
	c, err := catalogo(ctx, q)
	if err != nil {
		return nil, err
	}
	admitidas, err := procesopg.ProfesionesAdmitidas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	c.Admitir(admitidas...)
	return c, nil
}

func init() {
	// La preparación del proceso pregunta si la oferta nacional está aprobada (RN-016).
	procesopg.OfertaAprobada = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) {
		var ok bool
		err := q.QueryRow(ctx, sqlAprobada, procesoID).Scan(&ok)
		return ok, err
	}
}
