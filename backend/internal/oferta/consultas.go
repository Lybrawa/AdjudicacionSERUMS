package oferta

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Consultas SQL de la oferta (R-03: SQL escrito a mano con pgx), cubiertas por
// tests/integration/oferta_*_test.go y tests/contract/oferta_test.go.

// Ámbito de la oferta nacional (las cargas parciales usan el id de la institución, historia 6).
const AmbitoNacional = "NACIONAL"

// Estados de una versión de la oferta.
const (
	EstadoBorrador    = "BORRADOR"
	EstadoAprobada    = "APROBADA"
	EstadoDevuelta    = "DEVUELTA"
	EstadoReemplazada = "REEMPLAZADA"
)

// Version es una versión de la oferta con sus totales (esquema OfertaVersion del contrato).
type Version struct {
	ID            string     `json:"id"`
	ProcesoID     string     `json:"-"`
	Numero        int        `json:"numero"`
	Ambito        string     `json:"ambito"`
	Estado        string     `json:"estado"`
	CargaID       *string    `json:"-"`
	CreadoPor     string     `json:"creado_por"`
	CreadoEn      time.Time  `json:"creado_en"`
	AprobadoPor   *string    `json:"aprobado_por"`
	AprobadoEn    *time.Time `json:"aprobado_en"`
	Resolucion    *string    `json:"resolucion"`
	Observaciones *string    `json:"observaciones"`
	Totales       Totales    `json:"totales"`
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
)

func escanearVersion(f pgx.Row) (*Version, error) {
	var v Version
	err := f.Scan(&v.ID, &v.ProcesoID, &v.Numero, &v.Ambito, &v.Estado, &v.CargaID, &v.CreadoPor, &v.CreadoEn,
		&v.AprobadoPor, &v.AprobadoEn, &v.Resolucion, &v.Observaciones)
	return &v, err
}

func conTotales(ctx context.Context, q plataforma.Consultor, vs []*Version) error {
	ids := make([]string, len(vs))
	for i, v := range vs {
		ids[i] = v.ID
	}
	tot, err := TotalesDeVersiones(ctx, q, ids)
	if err != nil {
		return err
	}
	for _, v := range vs {
		v.Totales = tot[v.ID]
	}
	return nil
}

// Versiones devuelve el historial de un ámbito, la más reciente primero (FR-017).
func Versiones(ctx context.Context, q plataforma.Consultor, procesoID, ambito string) ([]*Version, error) {
	filas, err := q.Query(ctx, sqlVersiones, procesoID, ambito)
	if err != nil {
		return nil, err
	}
	vs, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (*Version, error) { return escanearVersion(f) })
	if err != nil {
		return nil, err
	}
	return vs, conTotales(ctx, q, vs)
}

// Vigente devuelve la versión no reemplazada del ámbito o NO_ENCONTRADO.
func Vigente(ctx context.Context, q plataforma.Consultor, procesoID, ambito string) (*Version, error) {
	v, err := escanearVersion(q.QueryRow(ctx, sqlVigente, procesoID, ambito))
	if err == pgx.ErrNoRows {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El proceso aún no tiene oferta")
	}
	if err != nil {
		return nil, err
	}
	return v, conTotales(ctx, q, []*Version{v})
}

// VersionDe devuelve una versión del proceso o NO_ENCONTRADO.
func VersionDe(ctx context.Context, q plataforma.Consultor, procesoID, versionID string) (*Version, error) {
	if !proceso.EsUUID(versionID) || !proceso.EsUUID(procesoID) {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La versión no existe")
	}
	v, err := escanearVersion(q.QueryRow(ctx, sqlVersionDe, versionID, procesoID))
	if err == pgx.ErrNoRows {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La versión no existe")
	}
	return v, err
}

// PlazaDetalle es una plaza con los nombres de su establecimiento y ubicación (esquema Plaza).
type PlazaDetalle struct {
	InstitucionID   string `json:"institucion_id"`
	CodigoRenipress string `json:"codigo_renipress"`
	Establecimiento string `json:"establecimiento"`
	Ubigeo          string `json:"ubigeo"`
	Departamento    string `json:"departamento"`
	Provincia       string `json:"provincia"`
	Distrito        string `json:"distrito"`
	Profesion       string `json:"profesion"`
	Modalidad       string `json:"modalidad"`
	Grado           string `json:"grado_dificultad"`
	Cantidad        int    `json:"cantidad"`
}

// Plazas devuelve una página de plazas de la versión y el total que cumple el filtro.
func Plazas(ctx context.Context, q plataforma.Consultor, versionID, profesion, institucion string, pagina, tamano int) ([]PlazaDetalle, int, error) {
	var total int
	if err := q.QueryRow(ctx, sqlContarPlazas, versionID, profesion, institucion).Scan(&total); err != nil {
		return nil, 0, err
	}
	filas, err := q.Query(ctx, sqlPlazas, versionID, profesion, institucion, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, 0, err
	}
	ps, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (PlazaDetalle, error) {
		var p PlazaDetalle
		err := f.Scan(&p.InstitucionID, &p.CodigoRenipress, &p.Establecimiento, &p.Ubigeo, &p.Departamento,
			&p.Provincia, &p.Distrito, &p.Profesion, &p.Modalidad, &p.Grado, &p.Cantidad)
		return p, err
	})
	return ps, total, err
}

// insertarVersion reemplaza la versión vigente del ámbito y crea la nueva con sus plazas por COPY.
func insertarVersion(ctx context.Context, tx pgx.Tx, procesoID, ambito, origen, cargaID, usuario string, reapertura *string, plazas []Plaza) (*Version, error) {
	var numero int
	if err := tx.QueryRow(ctx, sqlSiguiente, procesoID, ambito).Scan(&numero); err != nil {
		return nil, err
	}
	// La carga de una versión que se reemplaza sin haberse aprobado queda NO_APROBADA (R-18).
	if _, err := tx.Exec(ctx, `UPDATE carga SET estado = 'NO_APROBADA', motivo_estado = 'Oferta reemplazada por una carga nueva'
		WHERE estado = 'ACEPTADA' AND id IN (SELECT carga_id FROM oferta_version
		  WHERE proceso_id = $1 AND ambito = $2 AND estado <> 'REEMPLAZADA' AND carga_id IS NOT NULL)`, procesoID, ambito); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, sqlReemplazar, procesoID, ambito); err != nil {
		return nil, err
	}
	var origenCarga *string // nula en una consolidación o una restauración
	if cargaID != "" {
		origenCarga = &cargaID
	}
	v, err := escanearVersion(tx.QueryRow(ctx, sqlInsertarVersion, procesoID, numero, ambito, origen, origenCarga, usuario, reapertura))
	if err != nil {
		return nil, err
	}
	filas := make([][]any, len(plazas))
	for i, p := range plazas {
		filas[i] = []any{v.ID, p.FilaOrigen, p.InstitucionID, p.CodigoRenipress, p.Ubigeo, p.Profesion,
			p.Modalidad, p.Grado, p.Cantidad}
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"plaza"}, []string{"oferta_version_id", "fila_origen",
		"institucion_id", "codigo_renipress", "ubigeo", "profesion_codigo", "modalidad", "grado_dificultad",
		"cantidad"}, pgx.CopyFromRows(filas))
	if err != nil {
		return nil, err
	}
	v.Totales = TotalesDePlazas(plazas)
	return v, nil
}

// CargarCatalogo lee los catálogos y las profesiones admitidas en la configuración vigente.
func CargarCatalogo(ctx context.Context, q plataforma.Consultor, procesoID string) (*Catalogo, error) {
	c := NuevoCatalogo()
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
	admitidas, err := proceso.ProfesionesAdmitidas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	c.Admitir(admitidas...)
	return c, nil
}

func init() {
	// La preparación del proceso pregunta si la oferta nacional está aprobada (RN-016).
	proceso.OfertaAprobada = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) {
		var ok bool
		err := q.QueryRow(ctx, sqlAprobada, procesoID).Scan(&ok)
		return ok, err
	}
}
