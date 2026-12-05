package oferta

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// AccionConsolidar es la acción de auditoría de la consolidación (FR-034).
const AccionConsolidar = "OFERTA_CONSOLIDAR"

// Consolidada es la respuesta de la consolidación: la versión nacional nueva y las instituciones
// del catálogo que aún no cargaron plazas.
type Consolidada struct {
	*Version
	InstitucionesSinCarga []string `json:"instituciones_sin_carga"`
}

// Consolidar crea, en una sola transacción, la versión NACIONAL en BORRADOR con las plazas de la
// carga parcial vigente de cada institución; reemplaza la nacional anterior, deja las cargas
// parciales como están, sube la versión del proceso y audita OFERTA_CONSOLIDAR (FR-034, T156).
// La versión consolidada no tiene carga de origen y la aprueba un Aprobador como cualquier otra.
func Consolidar(ctx context.Context, pool *pgxpool.Pool, procesoID string, visto int, e auditoria.Entrada) (*Consolidada, error) {
	var out *Consolidada
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		p, err := controlPrevio(ctx, tx, Entrada{ProcesoID: procesoID, VersionVista: visto})
		if err != nil {
			return err
		}
		filas, err := tx.Query(ctx, `SELECT p.institucion_id, p.codigo_renipress, p.ubigeo, p.profesion_codigo,
			p.modalidad, p.grado_dificultad, p.cantidad
			FROM oferta_version v JOIN plaza p ON p.oferta_version_id = v.id AND p.institucion_id = v.ambito
			WHERE v.proceso_id = $1 AND v.ambito <> 'NACIONAL' AND v.estado <> 'REEMPLAZADA'
			ORDER BY v.ambito, p.fila_origen`, procesoID)
		if err != nil {
			return err
		}
		plazas, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (Plaza, error) {
			var x Plaza
			err := f.Scan(&x.InstitucionID, &x.CodigoRenipress, &x.Ubigeo, &x.Profesion, &x.Modalidad, &x.Grado, &x.Cantidad)
			return x, err
		})
		if err != nil {
			return err
		}
		if len(plazas) == 0 {
			return proceso.NuevoRechazo(http.StatusConflict, "SIN_CARGAS_INSTITUCION",
				"Ninguna institución ha cargado plazas en este proceso; no hay nada que consolidar")
		}
		incluidas := []string{}
		for i := range plazas {
			plazas[i].FilaOrigen = i + 1
			if i == 0 || plazas[i].InstitucionID != plazas[i-1].InstitucionID {
				incluidas = append(incluidas, plazas[i].InstitucionID)
			}
		}
		origen := "NORMAL"
		var reapertura *string
		if p.Estado == proceso.EnCorreccion {
			origen = "CORRECCION"
			if reapertura, err = proceso.ReaperturaActiva(ctx, tx, procesoID); err != nil {
				return err
			}
		}
		v, err := insertarVersion(ctx, tx, procesoID, AmbitoNacional, origen, "", e.Usuario, reapertura, plazas)
		if err != nil {
			return err
		}
		filasSin, err := tx.Query(ctx, `SELECT id FROM institucion WHERE id <> ALL($1) ORDER BY id`, incluidas)
		if err != nil {
			return err
		}
		sin, err := pgx.CollectRows(filasSin, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado = AccionConsolidar, "proceso", procesoID, auditoria.Permitido
		e.Detalle = map[string]any{"version_id": v.ID, "version": v.Numero, "instituciones": incluidas,
			"instituciones_sin_carga": len(sin), "total": v.Totales.Total}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return fmt.Errorf("auditar la consolidación: %w", err)
		}
		out = &Consolidada{Version: v, InstitucionesSinCarga: sin}
		return nil
	})
	return out, err
}
