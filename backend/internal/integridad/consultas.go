package integridad

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Incidente es el esquema Incidente del contrato.
type Incidente struct {
	ID                  string         `json:"id"`
	ProcesoID           string         `json:"proceso_id"`
	DetectadoEn         time.Time      `json:"detectado_en"`
	Origen              string         `json:"origen"`
	Elementos           []string       `json:"elementos"`
	Estado              string         `json:"estado"`
	EstadoProcesoPrevio string         `json:"estado_proceso_previo"`
	HayAdjudicaciones   bool           `json:"hay_adjudicaciones"`
	InformeImpacto      InformeImpacto `json:"informe_impacto"`
	FuenteRestauracion  *string        `json:"fuente_restauracion"`
	RestauradoPor       *string        `json:"restaurado_por"`
	RestauradoEn        *time.Time     `json:"restaurado_en"`
	ResolucionNumero    *string        `json:"resolucion_numero"`
	ResueltoPor         *string        `json:"resuelto_por"`
	ResueltoEn          *time.Time     `json:"resuelto_en"`
}

const columnasIncidente = `id, proceso_id, detectado_en, origen, elementos, estado, estado_proceso_previo::text,
	hay_adjudicaciones, informe_impacto, fuente_restauracion, restaurado_por, restaurado_en, resolucion_numero,
	resuelto_por, resuelto_en`

func escanear(f pgx.Row) (*Incidente, error) {
	var i Incidente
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
	if i.InformeImpacto.RegistrosAlterados == nil {
		i.InformeImpacto.RegistrosAlterados = []proceso.Cambio{}
	}
	if i.InformeImpacto.AdjudicacionesAfectadas == nil {
		i.InformeImpacto.AdjudicacionesAfectadas = []string{}
	}
	return &i, nil
}

// Obtener devuelve un incidente o NO_ENCONTRADO.
func Obtener(ctx context.Context, q plataforma.Consultor, id string) (*Incidente, error) {
	if !proceso.EsUUID(id) {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El incidente no existe")
	}
	i, err := escanear(q.QueryRow(ctx, `SELECT `+columnasIncidente+` FROM incidente WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El incidente no existe")
	}
	return i, err
}

// Listar devuelve los incidentes del proceso, el más reciente primero.
func Listar(ctx context.Context, q plataforma.Consultor, procesoID string) ([]*Incidente, error) {
	filas, err := q.Query(ctx, `SELECT `+columnasIncidente+` FROM incidente WHERE proceso_id = $1 ORDER BY detectado_en DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (*Incidente, error) { return escanear(f) })
}

// Aviso es el esquema Aviso del contrato.
type Aviso struct {
	ID          string    `json:"id"`
	ProcesoID   string    `json:"proceso_id"`
	IncidenteID *string   `json:"incidente_id"`
	Texto       string    `json:"texto"`
	CreadoEn    time.Time `json:"creado_en"`
	Leido       bool      `json:"leido"`
}

// Avisos devuelve los avisos de los roles del usuario, el más reciente primero (FR-074).
func Avisos(ctx context.Context, q plataforma.Consultor, usuario string, roles []string, soloNoLeidos bool) ([]Aviso, error) {
	filas, err := q.Query(ctx, `SELECT a.id, a.proceso_id, a.incidente_id, a.texto, a.creado_en, l.aviso_id IS NOT NULL
		FROM aviso a LEFT JOIN aviso_lectura l ON l.aviso_id = a.id AND l.usuario = $1
		WHERE a.rol_destino = ANY($2) AND (NOT $3 OR l.aviso_id IS NULL)
		ORDER BY a.creado_en DESC LIMIT 200`, usuario, roles, soloNoLeidos)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (Aviso, error) {
		var a Aviso
		err := f.Scan(&a.ID, &a.ProcesoID, &a.IncidenteID, &a.Texto, &a.CreadoEn, &a.Leido)
		a.CreadoEn = a.CreadoEn.UTC()
		return a, err
	})
}

// MarcarLeido registra que el usuario leyó un aviso dirigido a alguno de sus roles.
func MarcarLeido(ctx context.Context, q plataforma.Consultor, avisoID, usuario string, roles []string) error {
	if !proceso.EsUUID(avisoID) {
		return proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El aviso no existe")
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
			return proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El aviso no existe")
		}
	}
	return nil
}
