// Package postgres implementa con PostgreSQL los puertos de la integridad (adaptador, ADR 0001).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/integridad"
	"serums/backend/internal/integridad/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/internal/publicacion"
	publicacionpg "serums/backend/internal/publicacion/postgres"
)

// NuevoServicio arma los casos de uso de la integridad sobre PostgreSQL. publico es la copia
// pública (nil: solo se compara con lo guardado); firmante, nil para no encolar filas públicas;
// adj, nil para SinAdjudicaciones.
func NuevoServicio(pool *pgxpool.Pool, cif *plataforma.Cifrador, firmante *publicacion.Firmante,
	publico casosdeuso.CopiaPublica, adj casosdeuso.Adjudicaciones) *casosdeuso.Servicio {
	return &casosdeuso.Servicio{
		UT:      UnidadDeTrabajo{Pool: pool, Cifrador: cif},
		Lectura: Lectura{Pool: pool}, Turno: Turno{Pool: pool},
		Publico: publico, Firmante: firmante, Adjudicaciones: adj,
	}
}

// UnidadDeTrabajo implementa casosdeuso.UnidadDeTrabajo con una transacción de PostgreSQL.
type UnidadDeTrabajo struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
}

// Ejecutar corre fn con los repositorios ligados a una transacción.
func (u UnidadDeTrabajo) Ejecutar(ctx context.Context, fn func(casosdeuso.Repositorios) error) error {
	return plataforma.EnTransaccion(ctx, u.Pool, func(tx pgx.Tx) error {
		return fn(casosdeuso.Repositorios{
			Incidentes: Incidentes{Tx: tx}, Procesos: Procesos{Tx: tx}, Elementos: Elementos{Tx: tx, Cifrador: u.Cifrador},
			Cola: publicacionpg.Cola{Tx: tx}, Auditoria: auditor{tx},
		})
	})
}

type auditor struct{ tx pgx.Tx }

func (a auditor) Registrar(ctx context.Context, e auditoria.Entrada) error {
	return auditoriapg.Registrar(ctx, a.tx, e)
}

// Lectura implementa casosdeuso.Lectura.
type Lectura struct{ Pool *pgxpool.Pool }

// Proceso devuelve el proceso o NO_ENCONTRADO.
func (l Lectura) Proceso(ctx context.Context, id string) (*proceso.Proceso, error) {
	return procesopg.Obtener(ctx, l.Pool, id)
}

// Recalcular recalcula las huellas del último cierre.
func (l Lectura) Recalcular(ctx context.Context, procesoID string) ([]proceso.Comparacion, error) {
	return procesopg.Recalcular(ctx, l.Pool, procesoID)
}

// UltimaSecuenciaPublicada es la última fila con huellas vigentes, o 0.
func (l Lectura) UltimaSecuenciaPublicada(ctx context.Context, procesoID string) (int, error) {
	return publicacionpg.UltimaSecuenciaHuellas(ctx, l.Pool, procesoID)
}

// Desbloqueado dice si el elemento está en el alcance de la corrección en curso.
func (l Lectura) Desbloqueado(ctx context.Context, p *proceso.Proceso, e proceso.Elemento) (bool, error) {
	var ok bool
	err := plataforma.EnTransaccion(ctx, l.Pool, func(tx pgx.Tx) error {
		var err error
		ok, err = procesopg.PermisoCorreccion(ctx, tx, p, e)
		return err
	})
	return ok, err
}

// Incidente devuelve el incidente o NO_ENCONTRADO.
func (l Lectura) Incidente(ctx context.Context, id string) (*integridad.Incidente, error) {
	return Obtener(ctx, l.Pool, id)
}

// Incidentes devuelve los incidentes del proceso.
func (l Lectura) Incidentes(ctx context.Context, procesoID string) ([]*integridad.Incidente, error) {
	return Listar(ctx, l.Pool, procesoID)
}

// Avisos devuelve los avisos de los roles del usuario.
func (l Lectura) Avisos(ctx context.Context, usuario string, roles []string, soloNoLeidos bool) ([]integridad.Aviso, error) {
	return Avisos(ctx, l.Pool, usuario, roles, soloNoLeidos)
}

// MarcarLeido registra la lectura del aviso.
func (l Lectura) MarcarLeido(ctx context.Context, avisoID, usuario string, roles []string) error {
	return MarcarLeido(ctx, l.Pool, avisoID, usuario, roles)
}

// claveVerificador es la clave del bloqueo consultivo que elige a la única instancia que verifica.
const claveVerificador int64 = 0x5345_5255_4d53_0002

// Turno implementa casosdeuso.Turno con un bloqueo consultivo de PostgreSQL (R-22).
type Turno struct{ Pool *pgxpool.Pool }

// Ejecutar toma el bloqueo, lista los procesos congelados y llama a fn.
func (t Turno) Ejecutar(ctx context.Context, fn func(ids []string) error) (obtenido bool, err error) {
	conn, err := t.Pool.Acquire(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Release()
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, claveVerificador).Scan(&obtenido); err != nil {
		return false, err
	}
	if !obtenido {
		return false, nil
	}
	defer func() {
		sinCancelar := context.WithoutCancel(ctx)
		if _, errLiberar := conn.Exec(sinCancelar, `SELECT pg_advisory_unlock($1)`, claveVerificador); errLiberar != nil {
			// La conexión volvería al pool con el bloqueo tomado y nadie más verificaría: se cierra
			// para que PostgreSQL lo libere.
			_ = conn.Conn().Close(sinCancelar)
			err = errors.Join(err, fmt.Errorf("liberar el bloqueo del verificador: %w", errLiberar))
		}
	}()
	filas, err := conn.Query(ctx, `SELECT p.id FROM proceso p
		WHERE p.estado IN ('LISTO_PARA_CONVOCAR', 'EN_CORRECCION') AND EXISTS (SELECT 1 FROM huella h WHERE h.proceso_id = p.id)
		ORDER BY p.creado_en`)
	if err != nil {
		return true, err
	}
	ids, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return true, err
	}
	return true, fn(ids)
}

const columnasIncidente = `id, proceso_id, detectado_en, origen, elementos, estado, estado_proceso_previo::text,
	hay_adjudicaciones, informe_impacto, fuente_restauracion, restaurado_por, restaurado_en, resolucion_numero,
	resuelto_por, resuelto_en`

func escanear(f pgx.Row) (*integridad.Incidente, error) {
	var i integridad.Incidente
	var informe []byte
	err := f.Scan(&i.ID, &i.ProcesoID, &i.DetectadoEn, &i.Origen, &i.Elementos, &i.Estado, &i.EstadoProcesoPrevio,
		&i.HayAdjudicaciones, &informe, &i.FuenteRestauracion, &i.RestauradoPor, &i.RestauradoEn, &i.ResolucionNumero,
		&i.ResueltoPor, &i.ResueltoEn)
	if err != nil {
		return nil, err
	}
	i.DetectadoEn = i.DetectadoEn.UTC()
	if err := json.Unmarshal(informe, &i.InformeImpacto); err != nil {
		return nil, err
	}
	i.InformeImpacto.Completar()
	return &i, nil
}

// Obtener devuelve un incidente o NO_ENCONTRADO.
func Obtener(ctx context.Context, q plataforma.Consultor, id string) (*integridad.Incidente, error) {
	if !proceso.EsUUID(id) {
		return nil, integridad.NoEncontrado()
	}
	i, err := escanear(q.QueryRow(ctx, `SELECT `+columnasIncidente+` FROM incidente WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, integridad.NoEncontrado()
	}
	return i, err
}

// Listar devuelve los incidentes del proceso, el más reciente primero.
func Listar(ctx context.Context, q plataforma.Consultor, procesoID string) ([]*integridad.Incidente, error) {
	filas, err := q.Query(ctx, `SELECT `+columnasIncidente+` FROM incidente WHERE proceso_id = $1 ORDER BY detectado_en DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (*integridad.Incidente, error) { return escanear(f) })
}

// Avisos devuelve los avisos de los roles del usuario, el más reciente primero (FR-074).
func Avisos(ctx context.Context, q plataforma.Consultor, usuario string, roles []string, soloNoLeidos bool) ([]integridad.Aviso, error) {
	filas, err := q.Query(ctx, `SELECT a.id, a.proceso_id, a.incidente_id, a.texto, a.creado_en, l.aviso_id IS NOT NULL
		FROM aviso a LEFT JOIN aviso_lectura l ON l.aviso_id = a.id AND l.usuario = $1
		WHERE a.rol_destino = ANY($2) AND (NOT $3 OR l.aviso_id IS NULL)
		ORDER BY a.creado_en DESC LIMIT 200`, usuario, roles, soloNoLeidos)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (integridad.Aviso, error) {
		var a integridad.Aviso
		err := f.Scan(&a.ID, &a.ProcesoID, &a.IncidenteID, &a.Texto, &a.CreadoEn, &a.Leido)
		a.CreadoEn = a.CreadoEn.UTC()
		return a, err
	})
}

// MarcarLeido registra que el usuario leyó un aviso dirigido a alguno de sus roles.
func MarcarLeido(ctx context.Context, q plataforma.Consultor, avisoID, usuario string, roles []string) error {
	if !proceso.EsUUID(avisoID) {
		return integridad.AvisoNoEncontrado()
	}
	tag, err := q.Exec(ctx, `INSERT INTO aviso_lectura (aviso_id, usuario)
		SELECT id, $2 FROM aviso WHERE id = $1 AND rol_destino = ANY($3) ON CONFLICT DO NOTHING`, avisoID, usuario, roles)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var existe bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM aviso WHERE id = $1 AND rol_destino = ANY($2))`, avisoID, roles).Scan(&existe); err != nil {
			return err
		}
		if !existe {
			return integridad.AvisoNoEncontrado()
		}
	}
	return nil
}

// Incidentes implementa casosdeuso.Incidentes.
type Incidentes struct{ Tx pgx.Tx }

// Obtener devuelve el incidente, o nil.
func (r Incidentes) Obtener(ctx context.Context, id string) (*integridad.Incidente, error) {
	i, err := Obtener(ctx, r.Tx, id)
	var rechazo *proceso.Rechazo
	if errors.As(err, &rechazo) && rechazo.Tipo == proceso.TipoNoEncontrado {
		return nil, nil
	}
	return i, err
}

// Bloquear toma el incidente, o devuelve nil.
func (r Incidentes) Bloquear(ctx context.Context, id string) (*integridad.Bloqueado, error) {
	if !proceso.EsUUID(id) {
		return nil, nil
	}
	var b integridad.Bloqueado
	err := r.Tx.QueryRow(ctx, `SELECT id, proceso_id, estado, estado_proceso_previo, elementos FROM incidente WHERE id = $1 FOR UPDATE`,
		id).Scan(&b.ID, &b.ProcesoID, &b.Estado, &b.EstadoPrevio, &b.Elementos)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// UltimoDe devuelve el incidente más reciente del proceso.
func (r Incidentes) UltimoDe(ctx context.Context, procesoID string) (string, error) {
	var id string
	err := r.Tx.QueryRow(ctx, `SELECT id FROM incidente WHERE proceso_id = $1 ORDER BY detectado_en DESC LIMIT 1`, procesoID).Scan(&id)
	return id, err
}

// Insertar crea el incidente.
func (r Incidentes) Insertar(ctx context.Context, procesoID, origen string, elementos []string, estadoPrevio string, hay bool,
	evidencia []byte, informe integridad.InformeImpacto) (string, error) {
	var id string
	err := r.Tx.QueryRow(ctx, `INSERT INTO incidente (proceso_id, origen, elementos, estado_proceso_previo, hay_adjudicaciones,
		evidencia, informe_impacto) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		procesoID, origen, elementos, estadoPrevio, hay, evidencia, informe).Scan(&id)
	return id, err
}

// Avisar crea un aviso para un rol.
func (r Incidentes) Avisar(ctx context.Context, rol, procesoID, incidenteID, texto string) error {
	_, err := r.Tx.Exec(ctx, `INSERT INTO aviso (rol_destino, proceso_id, incidente_id, texto) VALUES ($1, $2, $3, $4)`,
		rol, procesoID, incidenteID, texto)
	return err
}

// Esperar deja el incidente esperando una resolución.
func (r Incidentes) Esperar(ctx context.Context, id string, hay bool) error {
	_, err := r.Tx.Exec(ctx, `UPDATE incidente SET estado = 'ESPERANDO_RESOLUCION', hay_adjudicaciones = hay_adjudicaciones OR $2
		WHERE id = $1`, id, hay)
	return err
}

// MarcarRestaurado registra la restauración.
func (r Incidentes) MarcarRestaurado(ctx context.Context, id, fuente, usuario string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE incidente SET estado = 'RESTAURADO', fuente_restauracion = $2, restaurado_por = $3,
		restaurado_en = now() WHERE id = $1`, id, fuente, usuario)
	return err
}

// Resolver registra la resolución.
func (r Incidentes) Resolver(ctx context.Context, id, numero, descripcion, usuario string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE incidente SET estado = 'RESUELTO', resolucion_numero = $2, resolucion_descripcion = $3,
		resuelto_por = $4, resuelto_en = now() WHERE id = $1`, id, numero, descripcion, usuario)
	return err
}

// Procesos implementa casosdeuso.Procesos.
type Procesos struct{ Tx pgx.Tx }

// Bloquear toma el proceso.
func (r Procesos) Bloquear(ctx context.Context, id string) (*proceso.Proceso, error) {
	return procesopg.BloquearProceso(ctx, r.Tx, id, 0)
}

// Comprometer pasa el proceso a INTEGRIDAD_COMPROMETIDA guardando el estado previo.
func (r Procesos) Comprometer(ctx context.Context, id string) error {
	_, err := r.Tx.Exec(ctx, `UPDATE proceso SET estado_previo = estado, estado = 'INTEGRIDAD_COMPROMETIDA',
		version = version + 1 WHERE id = $1`, id)
	return err
}

// VolverAlEstadoPrevio devuelve el proceso al estado previo.
func (r Procesos) VolverAlEstadoPrevio(ctx context.Context, id string) (string, error) {
	var estado string
	err := r.Tx.QueryRow(ctx, `UPDATE proceso SET estado = estado_previo, estado_previo = NULL, version = version + 1
		WHERE id = $1 RETURNING estado`, id).Scan(&estado)
	return estado, err
}

// UltimoCierre devuelve el número del último cierre y sus huellas con su snapshot.
func (r Procesos) UltimoCierre(ctx context.Context, procesoID string) (int, map[proceso.Elemento]integridad.HuellaCierre, error) {
	filas, err := r.Tx.Query(ctx, `SELECT cierre, elemento, version_id, valor, snapshot FROM huella
		WHERE proceso_id = $1 AND cierre = (SELECT max(cierre) FROM huella WHERE proceso_id = $1)`, procesoID)
	if err != nil {
		return 0, nil, err
	}
	defer filas.Close()
	cierre := 0
	out := map[proceso.Elemento]integridad.HuellaCierre{}
	for filas.Next() {
		var h integridad.HuellaCierre
		var e string
		if err := filas.Scan(&cierre, &e, &h.VersionID, &h.Valor, &h.Snapshot); err != nil {
			return 0, nil, err
		}
		out[proceso.Elemento(e)] = h
	}
	return cierre, out, filas.Err()
}

// InsertarHuella guarda una huella de un cierre nuevo tras la restauración.
func (r Procesos) InsertarHuella(ctx context.Context, procesoID string, cierre int, e proceso.Elemento, h integridad.HuellaCierre,
	incidenteID, usuario string) error {
	_, err := r.Tx.Exec(ctx, `INSERT INTO huella (proceso_id, cierre, elemento, version_id, valor, snapshot, incidente_id, calculada_por)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, procesoID, cierre, string(e), h.VersionID, h.Valor, h.Snapshot, incidenteID, usuario)
	return err
}

// Elementos implementa casosdeuso.Elementos con las fuentes que registran proceso, oferta y padrón.
type Elementos struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

// Canonico devuelve la forma canónica de una versión.
func (r Elementos) Canonico(ctx context.Context, e proceso.Elemento, versionID string) (string, error) {
	return procesopg.Fuentes[e].Canonico(ctx, r.Tx, versionID)
}

// CanonicoArchivo vuelve a procesar el archivo original de la versión.
func (r Elementos) CanonicoArchivo(ctx context.Context, e proceso.Elemento, versionID string) (string, error) {
	f := procesopg.Fuentes[e]
	if f.CanonicoArchivo == nil {
		return "", fmt.Errorf("%s no viene de un archivo: %w", e, proceso.ErrFuenteNoValida)
	}
	return f.CanonicoArchivo(ctx, r.Tx, r.Cifrador, versionID)
}

// Restaurar crea una versión nueva desde la forma canónica verificada.
func (r Elementos) Restaurar(ctx context.Context, e proceso.Elemento, p *proceso.Proceso, versionCongelada, canonico, incidenteID,
	ordenadaPor string) (string, error) {
	return procesopg.Fuentes[e].Restaurar(ctx, r.Tx, procesopg.Restauracion{Proceso: p, VersionCongelada: versionCongelada,
		Canonico: canonico, IncidenteID: incidenteID, OrdenadaPor: ordenadaPor, Cifrador: r.Cifrador})
}

// Snapshot comprime y cifra una forma canónica.
func (r Elementos) Snapshot(canonico string) ([]byte, error) {
	return procesopg.Snapshot(r.Cifrador, canonico)
}

// LeerSnapshot descifra y descomprime un snapshot.
func (r Elementos) LeerSnapshot(b []byte) (string, error) {
	return procesopg.LeerSnapshot(r.Cifrador, b)
}
