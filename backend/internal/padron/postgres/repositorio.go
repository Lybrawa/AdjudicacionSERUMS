// Package postgres es el adaptador de persistencia del padrón (anillo de adaptadores, ADR 0001):
// implementa los puertos de padron/casosdeuso con SQL escrito a mano sobre pgx (R-03) y registra
// el padrón como fuente de integridad del proceso. Lo cubren tests/integration/padron_*_test.go y
// tests/contract/padron_test.go.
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
	cargacu "serums/backend/internal/carga/casosdeuso"
	cargapg "serums/backend/internal/carga/postgres"
	"serums/backend/internal/padron"
	"serums/backend/internal/padron/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// NuevoServicio une los casos de uso del padrón con este adaptador.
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
		return fn(casosdeuso.Repositorios{Padron: Padron{tx}, Procesos: procesopg.Operaciones{Tx: tx, Elemento: proceso.ElementoPadron}, Cargas: Cargas{tx, u.Cifrador},
			Auditoria: auditor{tx}})
	})
}

type auditor struct{ tx pgx.Tx }

func (a auditor) Registrar(ctx context.Context, e auditoria.Entrada) error {
	return auditoriapg.Registrar(ctx, a.tx, e)
}

// Cargas implementa casosdeuso.Cargas.
type Cargas struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

// Registrar inserta la carga con su archivo cifrado y sus errores.
func (c Cargas) Registrar(ctx context.Context, k *carga.Carga, errores []carga.ErrorFila) error {
	return cargapg.RegistrarCarga(ctx, c.Tx, c.Cifrador, k, errores)
}

// CuantasDe cuenta cuántas de las cargas subió el usuario.
func (c Cargas) CuantasDe(ctx context.Context, ids []string, usuario string) (int, error) {
	var n int
	err := c.Tx.QueryRow(ctx, `SELECT count(*) FROM carga WHERE id = ANY($1::text[]::uuid[]) AND subido_por = $2`, ids, usuario).Scan(&n)
	return n, err
}

// FijarEstado cambia el estado de las cargas; el motivo solo si no es vacío.
func (c Cargas) FijarEstado(ctx context.Context, ids []string, estado, motivo string) error {
	_, err := c.Tx.Exec(ctx, `UPDATE carga SET estado = $2, motivo_estado = CASE WHEN $3 = '' THEN motivo_estado ELSE $3 END
		WHERE id = ANY($1::text[]::uuid[])`, ids, estado, motivo)
	return err
}

// Ficha devuelve la carga en el esquema del contrato.
func (c Cargas) Ficha(ctx context.Context, id string, q carga.Quien) (*cargacu.CargaJSON, error) {
	f, err := cargapg.EscanearCargaJSON(c.Tx.QueryRow(ctx, `SELECT `+cargapg.ColumnasCargaJSON+` FROM carga WHERE id = $1`, id), q)
	return &f, err
}

const columnasVersion = `id, proceso_id, numero, estado, origen, carga_a_id, carga_b_id, coinciden, decidido_por,
	decidido_en, motivo_rechazo`

func escanearVersion(f pgx.Row) (*padron.Version, error) {
	var v padron.Version
	err := f.Scan(&v.ID, &v.ProcesoID, &v.Numero, &v.Estado, &v.Origen, &v.CargaAID, &v.CargaBID, &v.Coinciden,
		&v.DecididoPor, &v.DecididoEn, &v.MotivoRechazo)
	return &v, err
}

// versionONil devuelve nil (sin error) si la fila no existe.
func versionONil(f pgx.Row) (*padron.Version, error) {
	v, err := escanearVersion(f)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

// Padron implementa casosdeuso.RepositorioPadron.
type Padron struct{ DB pgx.Tx }

// EnCurso devuelve, bloqueada, la versión en curso del proceso y el autor de su carga A.
func (r Padron) EnCurso(ctx context.Context, procesoID string) (*padron.Version, string, error) {
	v, err := versionONil(r.DB.QueryRow(ctx, `SELECT `+columnasVersion+` FROM padron_version
		WHERE proceso_id = $1 AND estado IN ('ESPERANDO_SEGUNDA_CARGA', 'PENDIENTE_APROBACION') FOR UPDATE`, procesoID))
	if err != nil || v == nil {
		return nil, "", err
	}
	var autorA string
	err = r.DB.QueryRow(ctx, `SELECT subido_por FROM carga WHERE id = $1`, v.CargaAID).Scan(&autorA)
	return v, autorA, err
}

// InsertarPostulantes copia los registros de una carga con COPY.
func (r Padron) InsertarPostulantes(ctx context.Context, cargaID string, ps []padron.Postulante) error {
	return insertarPostulantes(ctx, r.DB, cargaID, ps)
}

func insertarPostulantes(ctx context.Context, tx pgx.Tx, cargaID string, ps []padron.Postulante) error {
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

// Postulantes lee los registros de una carga.
func (r Padron) Postulantes(ctx context.Context, cargaID string) ([]padron.Postulante, error) {
	return postulantesDe(ctx, r.DB, cargaID)
}

func postulantesDe(ctx context.Context, q plataforma.Consultor, cargaID string) ([]padron.Postulante, error) {
	filas, err := q.Query(ctx, `SELECT fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno,
		nombres, profesion_codigo, nota::text, nacio_en_extranjero FROM postulante_habilitado WHERE carga_id = $1`, cargaID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (padron.Postulante, error) {
		var p padron.Postulante
		err := f.Scan(&p.FilaOrigen, &p.TipoDocumento, &p.NumeroDocumento, &p.ApellidoPaterno, &p.ApellidoMaterno,
			&p.Nombres, &p.Profesion, &p.Nota, &p.NacioEnExtranjero)
		return p, err
	})
}

// CrearVersion crea la versión con la carga A, esperando la segunda carga.
func (r Padron) CrearVersion(ctx context.Context, procesoID, origen, cargaA string, reapertura *string) (*padron.Version, error) {
	return escanearVersion(r.DB.QueryRow(ctx, `INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id, reapertura_id)
		VALUES ($1, (SELECT coalesce(max(numero), 0) + 1 FROM padron_version WHERE proceso_id = $1), $2, $3, $4, $5)
		RETURNING `+columnasVersion, procesoID, padron.EsperandoSegundaCarga, origen, cargaA, reapertura))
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

// GuardarDiferencias guarda cada registro distinto entre las cargas A y B.
func (r Padron) GuardarDiferencias(ctx context.Context, versionID, cargaA, cargaB string) error {
	_, err := r.DB.Exec(ctx, sqlDiferencias, versionID, cargaA, cargaB)
	return err
}

// CompletarConB añade la carga B y deja la versión PENDIENTE_APROBACION.
func (r Padron) CompletarConB(ctx context.Context, versionID, cargaB string, coinciden bool) (*padron.Version, error) {
	return escanearVersion(r.DB.QueryRow(ctx, `UPDATE padron_version SET carga_b_id = $2, coinciden = $3, estado = $4
		WHERE id = $1 RETURNING `+columnasVersion, versionID, cargaB, coinciden, padron.PendienteAprobacion))
}

// Version devuelve la versión del proceso, o nil si no existe.
func (r Padron) Version(ctx context.Context, procesoID, versionID string, bloquear bool) (*padron.Version, error) {
	sql := `SELECT ` + columnasVersion + ` FROM padron_version WHERE id = $1 AND proceso_id = $2`
	if bloquear {
		sql += ` FOR UPDATE`
	}
	return versionONil(r.DB.QueryRow(ctx, sql, versionID, procesoID))
}

// Vigente devuelve el padrón aprobado más reciente, o nil.
func (r Padron) Vigente(ctx context.Context, procesoID string) (*padron.Version, error) {
	return versionONil(r.DB.QueryRow(ctx, `SELECT `+columnasVersion+` FROM padron_version
		WHERE proceso_id = $1 AND estado = 'APROBADO' ORDER BY numero DESC LIMIT 1`, procesoID))
}

// Versiones devuelve el historial, la más reciente primero.
func (r Padron) Versiones(ctx context.Context, procesoID string) ([]*padron.Version, error) {
	filas, err := r.DB.Query(ctx, `SELECT `+columnasVersion+` FROM padron_version WHERE proceso_id = $1 ORDER BY numero DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (*padron.Version, error) { return escanearVersion(f) })
}

// Completar llena los totales y el número de diferencias de la versión.
func (r Padron) Completar(ctx context.Context, v *padron.Version) error {
	v.Totales = padron.Totales{PorProfesion: map[string]int{}}
	filas, err := r.DB.Query(ctx, `SELECT profesion_codigo, count(*)::int FROM postulante_habilitado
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
	return r.DB.QueryRow(ctx, `SELECT count(*) FROM comparacion_diferencia WHERE padron_version_id = $1`, v.ID).Scan(&v.Diferencias)
}

// ReemplazarAprobado deja REEMPLAZADO el padrón aprobado del proceso.
func (r Padron) ReemplazarAprobado(ctx context.Context, procesoID string) error {
	_, err := r.DB.Exec(ctx, `UPDATE padron_version SET estado = 'REEMPLAZADO' WHERE proceso_id = $1 AND estado = 'APROBADO'`, procesoID)
	return err
}

// Decidir guarda la decisión del Aprobador.
func (r Padron) Decidir(ctx context.Context, versionID, estado, usuario string, motivo *string) (*padron.Version, error) {
	return escanearVersion(r.DB.QueryRow(ctx, `UPDATE padron_version SET estado = $2, decidido_por = $3, decidido_en = now(),
		motivo_rechazo = coalesce($4, motivo_rechazo) WHERE id = $1 RETURNING `+columnasVersion, versionID, estado, usuario, motivo))
}

// columnasComparables son los campos que puede listar una diferencia, en el orden de la consulta.
var columnasComparables = []string{"tipo_documento", "apellido_paterno", "apellido_materno", "nombres", "nota", "nacio_en_extranjero"}

// Diferencias devuelve una página de las diferencias de la versión, con el valor de cada campo
// distinto en cada carga (FR-040), y su total.
func (r Padron) Diferencias(ctx context.Context, v *padron.Version, pagina, tamano int) ([]padron.Diferencia, int, error) {
	var total int
	if err := r.DB.QueryRow(ctx, `SELECT count(*) FROM comparacion_diferencia WHERE padron_version_id = $1`, v.ID).Scan(&total); err != nil {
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
	filas, err := r.DB.Query(ctx, `SELECT d.numero_documento, d.profesion_codigo, d.tipo, d.campos, `+valores("a")+`, `+valores("b")+`
		FROM comparacion_diferencia d
		LEFT JOIN postulante_habilitado a ON a.carga_id = $2 AND a.numero_documento = d.numero_documento AND a.profesion_codigo = d.profesion_codigo
		LEFT JOIN postulante_habilitado b ON b.carga_id::text = $3 AND b.numero_documento = d.numero_documento AND b.profesion_codigo = d.profesion_codigo
		WHERE d.padron_version_id = $1 ORDER BY d.numero_documento, d.profesion_codigo LIMIT $4 OFFSET $5`,
		v.ID, v.CargaAID, cargaB, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, 0, err
	}
	ds, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (padron.Diferencia, error) {
		var d padron.Diferencia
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
		return d, nil
	})
	return ds, total, err
}

// Profesiones devuelve código → nombre de todas las profesiones del catálogo.
func (r Padron) Profesiones(ctx context.Context) (map[string]string, error) {
	return profesiones(ctx, r.DB)
}

func profesiones(ctx context.Context, q plataforma.Consultor) (map[string]string, error) {
	filas, err := q.Query(ctx, `SELECT codigo, nombre FROM profesion`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	out := map[string]string{}
	for filas.Next() {
		var c, n string
		if err := filas.Scan(&c, &n); err != nil {
			return nil, err
		}
		out[c] = n
	}
	return out, filas.Err()
}

// catalogoDe arma el catálogo de validación con las profesiones del sistema y las admitidas.
func catalogoDe(ctx context.Context, q plataforma.Consultor, admitidas []string, notaMin, notaMax string) (*padron.Catalogo, error) {
	cat := padron.NuevoCatalogo(notaMin, notaMax)
	ps, err := profesiones(ctx, q)
	if err != nil {
		return nil, err
	}
	for c, n := range ps {
		cat.AgregarProfesion(c, n)
	}
	cat.Admitir(admitidas...)
	return cat, nil
}

func init() {
	// La preparación del proceso pregunta si hay un padrón aprobado (RN-016).
	procesopg.PadronAprobado = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) {
		var ok bool
		err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM padron_version WHERE proceso_id = $1 AND estado = 'APROBADO')`,
			procesoID).Scan(&ok)
		return ok, err
	}
}
