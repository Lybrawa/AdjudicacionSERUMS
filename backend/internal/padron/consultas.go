package padron

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Consultas SQL del padrón (R-03: SQL escrito a mano con pgx), cubiertas por
// tests/integration/padron_*_test.go y tests/contract/padron_test.go.

// Estados de una versión del padrón.
const (
	EsperandoSegundaCarga = "ESPERANDO_SEGUNDA_CARGA"
	PendienteAprobacion   = "PENDIENTE_APROBACION"
	Aprobado              = "APROBADO"
	NoAprobado            = "NO_APROBADO"
	Reemplazado           = "REEMPLAZADO"
)

// Totales del padrón: total y desglose por profesión (FR-023).
type Totales struct {
	Total        int            `json:"total"`
	PorProfesion map[string]int `json:"por_profesion"`
}

// TotalesDe calcula los totales de registros ya validados.
func TotalesDe(ps []Postulante) Totales {
	t := Totales{PorProfesion: map[string]int{}}
	for _, p := range ps {
		t.Total++
		t.PorProfesion[p.Profesion]++
	}
	return t
}

// Version es una versión del padrón (esquema PadronVersion).
type Version struct {
	ID            string           `json:"id"`
	ProcesoID     string           `json:"-"`
	Numero        int              `json:"numero"`
	Estado        string           `json:"estado"`
	Origen        string           `json:"origen"`
	CargaAID      string           `json:"-"`
	CargaBID      *string          `json:"-"`
	CargaA        *carga.CargaJSON `json:"carga_a"`
	CargaB        *carga.CargaJSON `json:"carga_b"`
	Coinciden     *bool            `json:"coinciden"`
	Diferencias   int              `json:"diferencias"`
	DecididoPor   *string          `json:"decidido_por"`
	DecididoEn    *time.Time       `json:"decidido_en"`
	MotivoRechazo *string          `json:"motivo_rechazo"`
	Totales       Totales          `json:"totales"`
}

const columnasVersion = `id, proceso_id, numero, estado, origen, carga_a_id, carga_b_id, coinciden, decidido_por,
	decidido_en, motivo_rechazo`

func escanearVersion(f pgx.Row) (*Version, error) {
	var v Version
	err := f.Scan(&v.ID, &v.ProcesoID, &v.Numero, &v.Estado, &v.Origen, &v.CargaAID, &v.CargaBID, &v.Coinciden,
		&v.DecididoPor, &v.DecididoEn, &v.MotivoRechazo)
	return &v, err
}

var errNoExiste = proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La versión del padrón no existe")

// completar añade a cada versión sus cargas, sus totales y el número de diferencias.
func completar(ctx context.Context, q plataforma.Consultor, quien carga.Quien, vs ...*Version) error {
	for _, v := range vs {
		ca, err := carga.EscanearCargaJSON(q.QueryRow(ctx, `SELECT `+carga.ColumnasCargaJSON+` FROM carga WHERE id = $1`, v.CargaAID), quien)
		if err != nil {
			return err
		}
		v.CargaA = &ca
		if v.CargaBID != nil {
			cb, err := carga.EscanearCargaJSON(q.QueryRow(ctx, `SELECT `+carga.ColumnasCargaJSON+` FROM carga WHERE id = $1`, *v.CargaBID), quien)
			if err != nil {
				return err
			}
			v.CargaB = &cb
		}
		v.Totales = Totales{PorProfesion: map[string]int{}}
		filas, err := q.Query(ctx, `SELECT profesion_codigo, count(*)::int FROM postulante_habilitado
			WHERE carga_id = $1 GROUP BY profesion_codigo`, v.CargaAID)
		if err != nil {
			return err
		}
		for filas.Next() {
			var prof string
			var n int
			if err := filas.Scan(&prof, &n); err != nil {
				filas.Close()
				return err
			}
			v.Totales.PorProfesion[prof] = n
			v.Totales.Total += n
		}
		filas.Close()
		if err := filas.Err(); err != nil {
			return err
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM comparacion_diferencia WHERE padron_version_id = $1`, v.ID).
			Scan(&v.Diferencias); err != nil {
			return err
		}
	}
	return nil
}

// Versiones devuelve el historial del padrón, la más reciente primero (FR-025).
func Versiones(ctx context.Context, q plataforma.Consultor, procesoID string, quien carga.Quien) ([]*Version, error) {
	filas, err := q.Query(ctx, `SELECT `+columnasVersion+` FROM padron_version WHERE proceso_id = $1 ORDER BY numero DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	vs, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (*Version, error) { return escanearVersion(f) })
	if err != nil {
		return nil, err
	}
	return vs, completar(ctx, q, quien, vs...)
}

// Vigente devuelve el padrón aprobado vigente o NO_ENCONTRADO (RN-016).
func Vigente(ctx context.Context, q plataforma.Consultor, procesoID string, quien carga.Quien) (*Version, error) {
	v, err := escanearVersion(q.QueryRow(ctx, `SELECT `+columnasVersion+` FROM padron_version
		WHERE proceso_id = $1 AND estado = 'APROBADO' ORDER BY numero DESC LIMIT 1`, procesoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El proceso aún no tiene padrón aprobado")
	}
	if err != nil {
		return nil, err
	}
	return v, completar(ctx, q, quien, v)
}

// VersionDe devuelve una versión del proceso, sin completar.
func VersionDe(ctx context.Context, q plataforma.Consultor, procesoID, versionID string, bloquear bool) (*Version, error) {
	if !proceso.EsUUID(procesoID) || !proceso.EsUUID(versionID) {
		return nil, errNoExiste
	}
	sql := `SELECT ` + columnasVersion + ` FROM padron_version WHERE id = $1 AND proceso_id = $2`
	if bloquear {
		sql += ` FOR UPDATE`
	}
	v, err := escanearVersion(q.QueryRow(ctx, sql, versionID, procesoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoExiste
	}
	return v, err
}

// enCurso devuelve la versión ESPERANDO_SEGUNDA_CARGA o PENDIENTE_APROBACION del proceso, o nil.
func enCurso(ctx context.Context, q plataforma.Consultor, procesoID string) (*Version, string, error) {
	v, err := escanearVersion(q.QueryRow(ctx, `SELECT `+columnasVersion+` FROM padron_version
		WHERE proceso_id = $1 AND estado IN ('ESPERANDO_SEGUNDA_CARGA', 'PENDIENTE_APROBACION') FOR UPDATE`, procesoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	var autorA string
	err = q.QueryRow(ctx, `SELECT subido_por FROM carga WHERE id = $1`, v.CargaAID).Scan(&autorA)
	return v, autorA, err
}

// insertarPostulantes copia los registros de una carga con COPY.
func insertarPostulantes(ctx context.Context, tx pgx.Tx, cargaID string, ps []Postulante) error {
	filas := make([][]any, len(ps))
	for i, p := range ps {
		filas[i] = []any{cargaID, p.FilaOrigen, p.TipoDocumento, p.NumeroDocumento, p.ApellidoPaterno, p.ApellidoMaterno,
			p.Nombres, p.Profesion, p.Nota, p.NacioEnExtranjero}
	}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"postulante_habilitado"}, []string{"carga_id", "fila_origen", "tipo_documento",
		"numero_documento", "apellido_paterno", "apellido_materno", "nombres", "profesion_codigo", "nota",
		"nacio_en_extranjero"}, pgx.CopyFromRows(filas))
	return err
}

// postulantesDe lee los registros de una carga.
func postulantesDe(ctx context.Context, q plataforma.Consultor, cargaID string) ([]Postulante, error) {
	filas, err := q.Query(ctx, `SELECT fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno,
		nombres, profesion_codigo, nota::text, nacio_en_extranjero FROM postulante_habilitado WHERE carga_id = $1`, cargaID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (Postulante, error) {
		var p Postulante
		err := f.Scan(&p.FilaOrigen, &p.TipoDocumento, &p.NumeroDocumento, &p.ApellidoPaterno, &p.ApellidoMaterno,
			&p.Nombres, &p.Profesion, &p.Nota, &p.NacioEnExtranjero)
		return p, err
	})
}

// sqlDiferencias guarda las diferencias entre la carga A ($2) y la B ($3) de la versión ($1). La
// nota se compara como número; los demás campos, tal como están guardados (RN-026).
const sqlDiferencias = `INSERT INTO comparacion_diferencia (padron_version_id, numero_documento, profesion_codigo, tipo, campos)
	SELECT $1, coalesce(a.numero_documento, b.numero_documento), coalesce(a.profesion_codigo, b.profesion_codigo),
	  CASE WHEN a.carga_id IS NULL THEN 'SOLO_EN_B' WHEN b.carga_id IS NULL THEN 'SOLO_EN_A' ELSE 'VALORES_DISTINTOS' END,
	  CASE WHEN a.carga_id IS NULL OR b.carga_id IS NULL THEN '{}'::text[] ELSE array_remove(ARRAY[
	    CASE WHEN a.tipo_documento <> b.tipo_documento THEN 'tipo_documento' END,
	    CASE WHEN a.apellido_paterno <> b.apellido_paterno THEN 'apellido_paterno' END,
	    CASE WHEN a.apellido_materno <> b.apellido_materno THEN 'apellido_materno' END,
	    CASE WHEN a.nombres <> b.nombres THEN 'nombres' END,
	    CASE WHEN a.nota <> b.nota THEN 'nota' END,
	    CASE WHEN a.nacio_en_extranjero <> b.nacio_en_extranjero THEN 'nacio_en_extranjero' END], NULL) END
	FROM (SELECT * FROM postulante_habilitado WHERE carga_id = $2) a
	FULL OUTER JOIN (SELECT * FROM postulante_habilitado WHERE carga_id = $3) b
	  ON a.numero_documento = b.numero_documento AND a.profesion_codigo = b.profesion_codigo
	WHERE a.carga_id IS NULL OR b.carga_id IS NULL
	   OR (a.tipo_documento, a.apellido_paterno, a.apellido_materno, a.nombres, a.nota, a.nacio_en_extranjero)
	      IS DISTINCT FROM (b.tipo_documento, b.apellido_paterno, b.apellido_materno, b.nombres, b.nota, b.nacio_en_extranjero)`

// Diferencia es un registro distinto entre las dos cargas (esquema DiferenciaPadron).
type Diferencia struct {
	NumeroDocumento string            `json:"numero_documento"`
	Profesion       string            `json:"profesion"`
	Tipo            string            `json:"tipo"`
	Campos          []string          `json:"campos"`
	ValoresA        map[string]string `json:"valores_a,omitempty"`
	ValoresB        map[string]string `json:"valores_b,omitempty"`
}

// Enmascarar deja visibles solo los 3 últimos caracteres del documento.
func Enmascarar(doc string) string {
	if len(doc) <= 3 {
		return strings.Repeat("*", len(doc))
	}
	return strings.Repeat("*", len(doc)-3) + doc[len(doc)-3:]
}

// columnasComparables son los campos que puede listar una diferencia, en el orden de la consulta.
var columnasComparables = []string{"tipo_documento", "apellido_paterno", "apellido_materno", "nombres", "nota", "nacio_en_extranjero"}

// Diferencias devuelve una página de las diferencias de la versión, con el valor de cada campo
// distinto en cada carga (FR-040), y su total.
func Diferencias(ctx context.Context, q plataforma.Consultor, v *Version, pagina, tamano int, enmascarar bool) ([]Diferencia, int, error) {
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM comparacion_diferencia WHERE padron_version_id = $1`, v.ID).Scan(&total); err != nil {
		return nil, 0, err
	}
	cargaB := ""
	if v.CargaBID != nil {
		cargaB = *v.CargaBID
	}
	valores := func(alias string) string {
		return alias + ".tipo_documento, " + alias + ".apellido_paterno, " + alias + ".apellido_materno, " + alias +
			".nombres, " + alias + ".nota::text, CASE WHEN " + alias + ".nacio_en_extranjero THEN 'SI' ELSE 'NO' END"
	}
	filas, err := q.Query(ctx, `SELECT d.numero_documento, d.profesion_codigo, d.tipo, d.campos, `+valores("a")+`, `+valores("b")+`
		FROM comparacion_diferencia d
		LEFT JOIN postulante_habilitado a ON a.carga_id = $2 AND a.numero_documento = d.numero_documento AND a.profesion_codigo = d.profesion_codigo
		LEFT JOIN postulante_habilitado b ON b.carga_id::text = $3 AND b.numero_documento = d.numero_documento AND b.profesion_codigo = d.profesion_codigo
		WHERE d.padron_version_id = $1 ORDER BY d.numero_documento, d.profesion_codigo LIMIT $4 OFFSET $5`,
		v.ID, v.CargaAID, cargaB, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, 0, err
	}
	ds, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (Diferencia, error) {
		var d Diferencia
		a := make([]*string, len(columnasComparables))
		b := make([]*string, len(columnasComparables))
		destinos := []any{&d.NumeroDocumento, &d.Profesion, &d.Tipo, &d.Campos}
		for i := range a {
			destinos = append(destinos, &a[i])
		}
		for i := range b {
			destinos = append(destinos, &b[i])
		}
		if err := f.Scan(destinos...); err != nil {
			return d, err
		}
		if d.Tipo == "VALORES_DISTINTOS" {
			d.ValoresA, d.ValoresB = map[string]string{}, map[string]string{}
			for i, col := range columnasComparables {
				for _, c := range d.Campos {
					if c == col && a[i] != nil && b[i] != nil {
						d.ValoresA[col], d.ValoresB[col] = *a[i], *b[i]
					}
				}
			}
		}
		if enmascarar {
			d.NumeroDocumento = Enmascarar(d.NumeroDocumento)
		}
		return d, nil
	})
	return ds, total, err
}

func init() {
	// La preparación del proceso pregunta si hay un padrón aprobado (RN-016).
	proceso.PadronAprobado = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) {
		var ok bool
		err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM padron_version WHERE proceso_id = $1 AND estado = 'APROBADO')`,
			procesoID).Scan(&ok)
		return ok, err
	}
}
