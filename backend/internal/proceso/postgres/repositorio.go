package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	"serums/backend/internal/proceso/casosdeuso"
)

// ElementoAprobado indica si la oferta o el padrón del proceso están aprobados. Los proveen los
// adaptadores de oferta y padrón; mientras no existan, no lo están.
var (
	OfertaAprobada = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) { return false, nil }
	PadronAprobado = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) { return false, nil }
)

// NuevoServicio arma los casos de uso del proceso sobre PostgreSQL.
func NuevoServicio(pool *pgxpool.Pool, cif *plataforma.Cifrador) *casosdeuso.Servicio {
	return &casosdeuso.Servicio{UT: UnidadDeTrabajo{Pool: pool, Cifrador: cif}}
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
			Procesos:  Procesos{Tx: tx, Cifrador: u.Cifrador},
			Elementos: Elementos{Tx: tx},
			Cierre:    Cierre{Tx: tx},
			Auditoria: auditor{tx},
		})
	})
}

type auditor struct{ tx pgx.Tx }

func (a auditor) Registrar(ctx context.Context, e auditoria.Entrada) error {
	return auditoriapg.Registrar(ctx, a.tx, e)
}

// Procesos implementa casosdeuso.RepositorioProcesos.
type Procesos struct {
	Tx       pgx.Tx
	Cifrador *plataforma.Cifrador
}

// Insertar crea el proceso en EN_PREPARACION.
func (r Procesos) Insertar(ctx context.Context, anio int, periodo, usuario string) (*proceso.Proceso, error) {
	p, err := escanear(r.Tx.QueryRow(ctx, sqlInsertarProceso, anio, periodo, usuario))
	if plataforma.EsViolacionUnica(err, "proceso_unico") {
		return nil, casosdeuso.ErrDuplicado
	}
	return p, err
}

// Obtener devuelve el proceso o NO_ENCONTRADO.
func (r Procesos) Obtener(ctx context.Context, id string) (*proceso.Proceso, error) {
	return Obtener(ctx, r.Tx, id)
}

// Listar devuelve los procesos.
func (r Procesos) Listar(ctx context.Context) ([]*proceso.Proceso, error) { return Listar(ctx, r.Tx) }

// ClavesRegla devuelve el catálogo de claves de regla.
func (r Procesos) ClavesRegla(ctx context.Context) ([]proceso.ClaveRegla, error) { return ClavesRegla(ctx, r.Tx) }

// Hitos devuelve el catálogo de hitos.
func (r Procesos) Hitos(ctx context.Context) ([]proceso.HitoCatalogo, error) { return HitosCatalogo(ctx, r.Tx) }

// Huellas devuelve las huellas del proceso.
func (r Procesos) Huellas(ctx context.Context, id string) ([]proceso.HuellaGuardada, error) {
	return Huellas(ctx, r.Tx, id)
}

// Bloquear toma el proceso con SELECT … FOR UPDATE.
func (r Procesos) Bloquear(ctx context.Context, id string) (*proceso.Proceso, error) {
	return BloquearProceso(ctx, r.Tx, id, 0)
}

// ExigirModificable rechaza si el elemento no puede cambiar en el estado del proceso.
func (r Procesos) ExigirModificable(ctx context.Context, p *proceso.Proceso, e proceso.Elemento) error {
	return ExigirModificable(ctx, r.Tx, p, e)
}

// ReaperturaActiva devuelve la reapertura CONFIRMADA del proceso, si la hay.
func (r Procesos) ReaperturaActiva(ctx context.Context, id string) (*string, error) {
	return ReaperturaActiva(ctx, r.Tx, id)
}

// Catalogo lee las claves de regla, las profesiones y los hitos.
func (r Procesos) Catalogo(ctx context.Context) (proceso.Catalogo, error) {
	return CargarCatalogo(ctx, r.Tx)
}

// NumeroVigente devuelve el número de la configuración vigente (0 si no hay).
func (r Procesos) NumeroVigente(ctx context.Context, id string) (int, error) {
	return NumeroVigente(ctx, r.Tx, id)
}

// InsertarVersion guarda la versión con sus reglas y su cronograma en un solo lote.
func (r Procesos) InsertarVersion(ctx context.Context, procesoID string, c *proceso.Configuracion, reapertura *string) error {
	if err := r.Tx.QueryRow(ctx, sqlInsertarVersion, procesoID, c.Numero, c.Motivo, c.Origen, reapertura, c.CreadoPor).
		Scan(&c.ID, &c.CreadoEn); err != nil {
		return err
	}
	lote := &pgx.Batch{}
	for _, x := range c.Reglas {
		lote.Queue(sqlInsertarRegla, c.ID, x.Clave, string(x.Valor), x.Norma)
	}
	for _, h := range c.Cronograma {
		lote.Queue(sqlInsertarHito, c.ID, h.Hito, h.Inicio, h.Fin)
	}
	return r.Tx.SendBatch(ctx, lote).Close()
}

// IncrementarVersion sube la versión del proceso (R-09).
func (r Procesos) IncrementarVersion(ctx context.Context, p *proceso.Proceso) error {
	return IncrementarVersion(ctx, r.Tx, p)
}

// Vigente devuelve la configuración vigente, o nil.
func (r Procesos) Vigente(ctx context.Context, id string) (*proceso.Configuracion, error) {
	vs, err := Versiones(ctx, r.Tx, id, true)
	if err != nil || len(vs) == 0 {
		return nil, err
	}
	return vs[0], nil
}

// Versiones devuelve todas las versiones de la configuración.
func (r Procesos) Versiones(ctx context.Context, id string) ([]*proceso.Configuracion, error) {
	return Versiones(ctx, r.Tx, id, false)
}

// SiguienteCierre devuelve el número del próximo cierre.
func (r Procesos) SiguienteCierre(ctx context.Context, id string) (int, error) {
	var n int
	err := r.Tx.QueryRow(ctx, `SELECT coalesce(max(cierre), 0) + 1 FROM huella WHERE proceso_id = $1`, id).Scan(&n)
	return n, err
}

// GuardarHuella guarda la huella con su snapshot comprimido y cifrado (R-12, R-24).
func (r Procesos) GuardarHuella(ctx context.Context, procesoID string, h *proceso.HuellaGuardada, canonico string) error {
	snap, err := Snapshot(r.Cifrador, canonico)
	if err != nil {
		return err
	}
	var en time.Time
	if err := r.Tx.QueryRow(ctx, `INSERT INTO huella (proceso_id, cierre, elemento, version_id, valor, snapshot, calculada_por, reapertura_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING calculada_en`,
		procesoID, h.Cierre, string(h.Elemento), h.VersionID, h.Valor, snap, h.CalculadaPor, h.ReaperturaID).Scan(&en); err != nil {
		return err
	}
	h.CalculadaEn = en.UTC()
	return nil
}

// MarcarListo deja el proceso LISTO_PARA_CONVOCAR.
func (r Procesos) MarcarListo(ctx context.Context, p *proceso.Proceso) error {
	return r.Tx.QueryRow(ctx, `UPDATE proceso SET estado = 'LISTO_PARA_CONVOCAR', version = version + 1
		WHERE id = $1 RETURNING `+columnas, p.ID).Scan(&p.ID, &p.Anio, &p.Periodo, &p.Estado, &p.EstadoPrevio,
		&p.Version, &p.CreadoPor, &p.CreadoEn)
}

// Elementos implementa casosdeuso.Elementos con las fuentes que registran oferta y padrón.
type Elementos struct{ Tx pgx.Tx }

// Aprobado dice si la oferta o el padrón tienen versión aprobada.
func (r Elementos) Aprobado(ctx context.Context, e proceso.Elemento, procesoID string) (bool, error) {
	if e == proceso.ElementoOferta {
		return OfertaAprobada(ctx, r.Tx, procesoID)
	}
	return PadronAprobado(ctx, r.Tx, procesoID)
}

// Incoherencias reúne lo que los elementos aprobados no cumplen de la configuración.
func (r Elementos) Incoherencias(ctx context.Context, procesoID string) ([]string, error) {
	return Incoherencias(ctx, r.Tx, procesoID)
}

// Vigente devuelve la versión del elemento que se congela.
func (r Elementos) Vigente(ctx context.Context, e proceso.Elemento, procesoID string) (string, error) {
	return Fuentes[e].Vigente(ctx, r.Tx, procesoID)
}

// Canonico devuelve la forma canónica de una versión del elemento.
func (r Elementos) Canonico(ctx context.Context, e proceso.Elemento, versionID string) (string, error) {
	return Fuentes[e].Canonico(ctx, r.Tx, versionID)
}

// Cierre implementa casosdeuso.Cierre con los ganchos de corrección y publicación.
type Cierre struct{ Tx pgx.Tx }

// Recerrar delega en AntesDeRecerrar (corrección).
func (r Cierre) Recerrar(ctx context.Context, p *proceso.Proceso) (string, string, error) {
	if AntesDeRecerrar == nil {
		return "", "", proceso.Conflicto("ESTADO_NO_PERMITIDO", "La corrección no está disponible")
	}
	return AntesDeRecerrar(ctx, r.Tx, p)
}

// Publicar delega en DespuesDeCerrar (publicación), si está.
func (r Cierre) Publicar(ctx context.Context, p *proceso.Proceso, info proceso.CierreInfo, hs []proceso.HuellaGuardada) error {
	if DespuesDeCerrar == nil {
		return nil
	}
	return DespuesDeCerrar(ctx, r.Tx, p, info, hs)
}
