// Package postgres implementa con PostgreSQL los puertos de la corrección (adaptador, ADR 0001).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/carga"
	"serums/backend/internal/correccion"
	"serums/backend/internal/correccion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

func init() {
	// RN-032: en corrección solo cambian los elementos del alcance de la reapertura confirmada.
	procesopg.PermisoCorreccion = func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, e proceso.Elemento) (bool, error) {
		var ok bool
		err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reapertura x JOIN resolucion_cambio c ON c.resolucion_id = x.resolucion_id
			WHERE x.proceso_id = $1 AND x.estado = 'CONFIRMADA' AND c.elemento = $2)`, p.ID, string(e)).Scan(&ok)
		return ok, err
	}
	// El cierre de una corrección (historia 7) corre dentro de la transacción del cierre.
	procesopg.AntesDeRecerrar = func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso) (string, string, error) {
		return casosdeuso.Recerrar(ctx, repositorios(tx, nil), p)
	}
}

// NuevoServicio arma los casos de uso de la corrección sobre PostgreSQL.
func NuevoServicio(pool *pgxpool.Pool, cif *plataforma.Cifrador, esc antivirus.Escaner) *casosdeuso.Servicio {
	return &casosdeuso.Servicio{UT: UnidadDeTrabajo{Pool: pool, Cifrador: cif}, Antivirus: esc}
}

// UnidadDeTrabajo implementa casosdeuso.UnidadDeTrabajo con una transacción de PostgreSQL.
type UnidadDeTrabajo struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
}

// Ejecutar corre fn con los repositorios ligados a una transacción.
func (u UnidadDeTrabajo) Ejecutar(ctx context.Context, fn func(casosdeuso.Repositorios) error) error {
	return plataforma.EnTransaccion(ctx, u.Pool, func(tx pgx.Tx) error { return fn(repositorios(tx, u.Cifrador)) })
}

func repositorios(tx pgx.Tx, cif *plataforma.Cifrador) casosdeuso.Repositorios {
	return casosdeuso.Repositorios{
		Resoluciones: Resoluciones{Tx: tx, Cifrador: cif},
		Reaperturas:  Reaperturas{Tx: tx, Cifrador: cif},
		Procesos:     Procesos{Tx: tx, Cifrador: cif},
		Elementos:    Elementos{Tx: tx, Cifrador: cif},
		Auditoria:    auditor{tx},
	}
}

type auditor struct{ tx pgx.Tx }

func (a auditor) Registrar(ctx context.Context, e auditoria.Entrada) error {
	return auditoriapg.Registrar(ctx, a.tx, e)
}

// Resoluciones implementa casosdeuso.Resoluciones.
type Resoluciones struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

const columnasResolucion = `r.id, r.proceso_id, r.numero, r.fecha, r.tipo, r.motivo, r.documento_nombre, r.documento_sha256,
	r.documento_analisis, r.registrada_por, r.registrada_en,
	EXISTS (SELECT 1 FROM reapertura x WHERE x.resolucion_id = r.id AND x.estado IN ('CONFIRMADA', 'CERRADA', 'CANCELADA'))`

func escanearResolucion(f pgx.Row) (*correccion.Resolucion, error) {
	var r correccion.Resolucion
	var fecha time.Time
	err := f.Scan(&r.ID, &r.ProcesoID, &r.Numero, &fecha, &r.Tipo, &r.Motivo, &r.DocumentoNombre, &r.DocumentoSHA256,
		&r.DocumentoAnalisis, &r.RegistradaPor, &r.RegistradaEn, &r.Inmutable)
	r.Fecha, r.RegistradaEn = fecha.Format(time.DateOnly), r.RegistradaEn.UTC()
	return &r, err
}

// Obtener devuelve la resolución con su alcance, o nil.
func (r Resoluciones) Obtener(ctx context.Context, id string) (*correccion.Resolucion, error) {
	if !proceso.EsUUID(id) {
		return nil, nil
	}
	res, err := escanearResolucion(r.Tx.QueryRow(ctx, `SELECT `+columnasResolucion+` FROM resolucion r WHERE r.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	res.Alcance, err = r.Alcance(ctx, id)
	return res, err
}

// Listar devuelve las resoluciones del proceso, la más reciente primero.
func (r Resoluciones) Listar(ctx context.Context, procesoID string) ([]*correccion.Resolucion, error) {
	filas, err := r.Tx.Query(ctx, `SELECT `+columnasResolucion+` FROM resolucion r WHERE r.proceso_id = $1 ORDER BY r.registrada_en DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	rs, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (*correccion.Resolucion, error) { return escanearResolucion(f) })
	if err != nil {
		return nil, err
	}
	for _, x := range rs {
		if x.Alcance, err = r.Alcance(ctx, x.ID); err != nil {
			return nil, err
		}
	}
	return rs, nil
}

// Alcance devuelve los cambios que autoriza la resolución.
func (r Resoluciones) Alcance(ctx context.Context, id string) ([]proceso.Cambio, error) {
	filas, err := r.Tx.Query(ctx, `SELECT elemento, clave, accion FROM resolucion_cambio WHERE resolucion_id = $1
		ORDER BY array_position(ARRAY['CONFIGURACION','OFERTA','PADRON'], elemento), clave`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (proceso.Cambio, error) {
		var c proceso.Cambio
		err := f.Scan(&c.Elemento, &c.Clave, &c.Accion)
		return c, err
	})
}

func duplicada(err error) error {
	if plataforma.EsViolacionUnica(err, "resolucion_numero_key") {
		return casosdeuso.ErrDuplicada
	}
	return err
}

// Insertar guarda la resolución con su documento cifrado y su alcance.
func (r Resoluciones) Insertar(ctx context.Context, procesoID string, in correccion.EntradaResolucion, doc *correccion.Documento, analisis, usuario string) (string, error) {
	var id string
	err := r.Tx.QueryRow(ctx, `INSERT INTO resolucion (proceso_id, numero, fecha, tipo, motivo, documento, documento_nombre,
		documento_sha256, documento_analisis, registrada_por) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		procesoID, in.Numero, in.Fecha, in.Tipo, in.Motivo, r.Cifrador.Cifrar(doc.Contenido), correccion.NombreDocumento(doc),
		carga.SHA256(doc.Contenido), analisis, usuario).Scan(&id)
	if err != nil {
		return "", duplicada(err)
	}
	return id, r.insertarAlcance(ctx, id, in.Alcance)
}

func (r Resoluciones) insertarAlcance(ctx context.Context, id string, alcance []proceso.Cambio) error {
	filas := make([][]any, len(alcance))
	for i, c := range alcance {
		filas[i] = []any{id, string(c.Elemento), c.Clave, c.Accion}
	}
	_, err := r.Tx.CopyFrom(ctx, pgx.Identifier{"resolucion_cambio"}, []string{"resolucion_id", "elemento", "clave", "accion"},
		pgx.CopyFromRows(filas))
	return err
}

// Bloquear toma la resolución y dice si ya sustentó una reapertura confirmada.
func (r Resoluciones) Bloquear(ctx context.Context, id string) (bool, error) {
	if _, err := r.Tx.Exec(ctx, `SELECT 1 FROM resolucion WHERE id = $1 FOR UPDATE`, id); err != nil {
		return false, err
	}
	var usada bool
	err := r.Tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reapertura WHERE resolucion_id = $1
		AND estado IN ('CONFIRMADA', 'CERRADA', 'CANCELADA'))`, id).Scan(&usada)
	return usada, err
}

// Actualizar cambia número, fecha, tipo y motivo.
func (r Resoluciones) Actualizar(ctx context.Context, id string, in correccion.EntradaResolucion) error {
	_, err := r.Tx.Exec(ctx, `UPDATE resolucion SET numero = $2, fecha = $3, tipo = $4, motivo = $5 WHERE id = $1`,
		id, in.Numero, in.Fecha, in.Tipo, in.Motivo)
	return duplicada(err)
}

// CambiarDocumento reemplaza el documento cifrado.
func (r Resoluciones) CambiarDocumento(ctx context.Context, id string, doc *correccion.Documento, analisis string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE resolucion SET documento = $2, documento_nombre = $3, documento_sha256 = $4,
		documento_analisis = $5 WHERE id = $1`, id, r.Cifrador.Cifrar(doc.Contenido), correccion.NombreDocumento(doc),
		carga.SHA256(doc.Contenido), analisis)
	return err
}

// ReemplazarAlcance borra el alcance y guarda el nuevo.
func (r Resoluciones) ReemplazarAlcance(ctx context.Context, id string, alcance []proceso.Cambio) error {
	if _, err := r.Tx.Exec(ctx, `DELETE FROM resolucion_cambio WHERE resolucion_id = $1`, id); err != nil {
		return err
	}
	return r.insertarAlcance(ctx, id, alcance)
}

// Documento devuelve el documento descifrado, o nil.
func (r Resoluciones) Documento(ctx context.Context, id string) (*casosdeuso.DocumentoGuardado, error) {
	if !proceso.EsUUID(id) {
		return nil, nil
	}
	var d casosdeuso.DocumentoGuardado
	var cifrado []byte
	err := r.Tx.QueryRow(ctx, `SELECT proceso_id, documento_nombre, documento_analisis, documento FROM resolucion WHERE id = $1`,
		id).Scan(&d.ProcesoID, &d.Nombre, &d.Analisis, &cifrado)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Contenido, err = r.Cifrador.Descifrar(cifrado)
	return &d, err
}

// Reaperturas implementa casosdeuso.Reaperturas.
type Reaperturas struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

const columnasReapertura = `x.id, x.proceso_id, x.resolucion_id, r.numero, x.estado, x.solicitada_por, x.solicitada_en,
	x.decidida_por, x.decidida_en, x.motivo_rechazo, x.cerrada_en, x.cancelada_por, x.cancelada_en, x.motivo_cancelacion
	FROM reapertura x JOIN resolucion r ON r.id = x.resolucion_id`

func escanearReapertura(f pgx.Row) (*correccion.Reapertura, error) {
	var x correccion.Reapertura
	err := f.Scan(&x.ID, &x.ProcesoID, &x.ResolucionID, &x.ResolucionNumero, &x.Estado, &x.SolicitadaPor, &x.SolicitadaEn,
		&x.DecididaPor, &x.DecididaEn, &x.MotivoRechazo, &x.CerradaEn, &x.CanceladaPor, &x.CanceladaEn, &x.MotivoCancelacion)
	x.SolicitadaEn = x.SolicitadaEn.UTC()
	for _, t := range []*time.Time{x.DecididaEn, x.CerradaEn, x.CanceladaEn} {
		if t != nil {
			*t = t.UTC()
		}
	}
	return &x, err
}

func ninguna(x *correccion.Reapertura, err error) (*correccion.Reapertura, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return x, err
}

// Obtener devuelve la reapertura, o nil.
func (r Reaperturas) Obtener(ctx context.Context, id string, bloquear bool) (*correccion.Reapertura, error) {
	if !proceso.EsUUID(id) {
		return nil, nil
	}
	sql := `SELECT ` + columnasReapertura + ` WHERE x.id = $1`
	if bloquear {
		sql += ` FOR UPDATE OF x`
	}
	return ninguna(escanearReapertura(r.Tx.QueryRow(ctx, sql, id)))
}

// Listar devuelve las reaperturas del proceso, la más reciente primero.
func (r Reaperturas) Listar(ctx context.Context, procesoID string) ([]*correccion.Reapertura, error) {
	filas, err := r.Tx.Query(ctx, `SELECT `+columnasReapertura+` WHERE x.proceso_id = $1 ORDER BY x.solicitada_en DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (*correccion.Reapertura, error) { return escanearReapertura(f) })
}

// Ocupacion dice si la resolución ya se usó y si el proceso tiene una reapertura en curso.
func (r Reaperturas) Ocupacion(ctx context.Context, resolucionID, procesoID string) (usada, pendiente bool, err error) {
	err = r.Tx.QueryRow(ctx, `SELECT
		EXISTS (SELECT 1 FROM reapertura WHERE resolucion_id = $1 AND estado <> 'RECHAZADA'),
		EXISTS (SELECT 1 FROM reapertura WHERE proceso_id = $2 AND estado IN ('SOLICITADA', 'CONFIRMADA'))`,
		resolucionID, procesoID).Scan(&usada, &pendiente)
	return usada, pendiente, err
}

// Insertar crea la reapertura SOLICITADA.
func (r Reaperturas) Insertar(ctx context.Context, procesoID, resolucionID, usuario string) (string, error) {
	var id string
	err := r.Tx.QueryRow(ctx, `INSERT INTO reapertura (proceso_id, resolucion_id, solicitada_por) VALUES ($1, $2, $3)
		RETURNING id`, procesoID, resolucionID, usuario).Scan(&id)
	return id, errorReapertura(err)
}

// Confirmar deja la reapertura CONFIRMADA.
func (r Reaperturas) Confirmar(ctx context.Context, id, usuario string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE reapertura SET estado = 'CONFIRMADA', decidida_por = $2, decidida_en = now() WHERE id = $1`,
		id, usuario)
	return errorReapertura(err)
}

func errorReapertura(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "reapertura_inscripcion_abierta" {
		return proceso.Conflicto("INSCRIPCION_YA_ABIERTA", "El proceso no puede reabrirse después de abrir la inscripción")
	}
	return err
}

// Rechazar deja la reapertura RECHAZADA con su motivo.
func (r Reaperturas) Rechazar(ctx context.Context, id, usuario, motivo string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE reapertura SET estado = 'RECHAZADA', decidida_por = $2, decidida_en = now(),
		motivo_rechazo = $3 WHERE id = $1`, id, usuario, motivo)
	return err
}

// Cancelar deja la reapertura CANCELADA con su motivo y su documento cifrado.
func (r Reaperturas) Cancelar(ctx context.Context, id, usuario, motivo string, doc *correccion.Documento) error {
	_, err := r.Tx.Exec(ctx, `UPDATE reapertura SET estado = 'CANCELADA', cancelada_por = $2, cancelada_en = now(),
		motivo_cancelacion = $3, documento_cancelacion = $4, documento_cancelacion_sha256 = $5 WHERE id = $1`,
		id, usuario, motivo, r.Cifrador.Cifrar(doc.Contenido), carga.SHA256(doc.Contenido))
	return err
}

// Confirmada devuelve, bloqueada, la reapertura CONFIRMADA del proceso, o nil.
func (r Reaperturas) Confirmada(ctx context.Context, procesoID string) (*correccion.Reapertura, error) {
	return ninguna(escanearReapertura(r.Tx.QueryRow(ctx, `SELECT `+columnasReapertura+`
		WHERE x.proceso_id = $1 AND x.estado = 'CONFIRMADA' FOR UPDATE OF x`, procesoID)))
}

func nulo(m map[string]string) any {
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	return json.RawMessage(b)
}

// GuardarInforme guarda los cambios del informe de la reapertura.
func (r Reaperturas) GuardarInforme(ctx context.Context, id string, cambios []correccion.CambioDetallado) error {
	for _, c := range cambios {
		if _, err := r.Tx.Exec(ctx, `INSERT INTO informe_cambio (reapertura_id, elemento, clave, accion, campos, valor_anterior,
			valor_nuevo, en_alcance) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, id, string(c.Elemento), c.Clave, c.Accion,
			c.Campos, nulo(c.ValorAnterior), nulo(c.ValorNuevo), c.EnAlcance); err != nil {
			return err
		}
	}
	return nil
}

// Cerrar deja la reapertura CERRADA.
func (r Reaperturas) Cerrar(ctx context.Context, id string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE reapertura SET estado = 'CERRADA', cerrada_en = now() WHERE id = $1`, id)
	return err
}

// InformeGuardado lee el informe de cambios guardado al cerrar.
func (r Reaperturas) InformeGuardado(ctx context.Context, id string) ([]correccion.CambioDetallado, error) {
	filas, err := r.Tx.Query(ctx, `SELECT elemento, clave, accion, campos, valor_anterior, valor_nuevo, en_alcance FROM informe_cambio
		WHERE reapertura_id = $1 ORDER BY array_position(ARRAY['CONFIGURACION','OFERTA','PADRON'], elemento), clave`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (correccion.CambioDetallado, error) {
		var c correccion.CambioDetallado
		err := f.Scan(&c.Elemento, &c.Clave, &c.Accion, &c.Campos, &c.ValorAnterior, &c.ValorNuevo, &c.EnAlcance)
		return c, err
	})
}

// DescartarCorreccion descarta el padrón en curso y las cargas aceptadas de la reapertura.
func (r Reaperturas) DescartarCorreccion(ctx context.Context, procesoID, reaperturaID, usuario string) error {
	if _, err := r.Tx.Exec(ctx, `UPDATE padron_version SET estado = 'NO_APROBADO', motivo_rechazo = $2, decidido_por = $3,
		decidido_en = now() WHERE proceso_id = $1 AND estado IN ('ESPERANDO_SEGUNDA_CARGA', 'PENDIENTE_APROBACION')`,
		procesoID, correccion.MotivoDescarte, usuario); err != nil {
		return err
	}
	_, err := r.Tx.Exec(ctx, `UPDATE carga SET estado = 'NO_APROBADA', motivo_estado = $2
		WHERE reapertura_id = $1 AND estado = 'ACEPTADA'`, reaperturaID, correccion.MotivoDescarte)
	return err
}

// Procesos implementa casosdeuso.Procesos.
type Procesos struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

// Bloquear toma el proceso.
func (r Procesos) Bloquear(ctx context.Context, id string, versionVista int) (*proceso.Proceso, error) {
	return procesopg.BloquearProceso(ctx, r.Tx, id, versionVista)
}

// Obtener devuelve el proceso o NO_ENCONTRADO.
func (r Procesos) Obtener(ctx context.Context, id string) (*proceso.Proceso, error) {
	return procesopg.Obtener(ctx, r.Tx, id)
}

// CambiarEstado fija el estado del proceso y sube su versión.
func (r Procesos) CambiarEstado(ctx context.Context, id, estado string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE proceso SET estado = $2, version = version + 1 WHERE id = $1`, id, estado)
	return err
}

// Huellas devuelve las huellas de todos los cierres, el último primero.
func (r Procesos) Huellas(ctx context.Context, id string) ([]proceso.HuellaGuardada, error) {
	return procesopg.Huellas(ctx, r.Tx, id)
}

// Snapshot devuelve la forma canónica guardada con la huella.
func (r Procesos) Snapshot(ctx context.Context, procesoID string, h proceso.HuellaGuardada) (string, error) {
	var snap []byte
	if err := r.Tx.QueryRow(ctx, `SELECT snapshot FROM huella WHERE proceso_id = $1 AND cierre = $2 AND elemento = $3`,
		procesoID, h.Cierre, string(h.Elemento)).Scan(&snap); err != nil {
		return "", err
	}
	return procesopg.LeerSnapshot(r.Cifrador, snap)
}

// Elementos implementa casosdeuso.Elementos con las fuentes de cada elemento.
type Elementos struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

// Vigente devuelve la versión vigente del elemento.
func (r Elementos) Vigente(ctx context.Context, e proceso.Elemento, procesoID string) (string, error) {
	return procesopg.Fuentes[e].Vigente(ctx, r.Tx, procesoID)
}

// Canonico devuelve la forma canónica de una versión del elemento.
func (r Elementos) Canonico(ctx context.Context, e proceso.Elemento, versionID string) (string, error) {
	return procesopg.Fuentes[e].Canonico(ctx, r.Tx, versionID)
}

// Restaurar crea una versión nueva del elemento con la forma canónica congelada (RN-051).
func (r Elementos) Restaurar(ctx context.Context, e proceso.Elemento, p *proceso.Proceso, versionCongelada, canonico, usuario string) error {
	_, err := procesopg.Fuentes[e].Restaurar(ctx, r.Tx, procesopg.Restauracion{Proceso: p, VersionCongelada: versionCongelada,
		Canonico: canonico, OrdenadaPor: usuario, Cifrador: r.Cifrador})
	return err
}
