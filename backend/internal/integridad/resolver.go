package integridad

import (
	"context"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

// Resolver registra la resolución de la DIGEP que cierra el incidente: lo pasa a RESUELTO,
// devuelve el proceso a su estado previo si seguía bloqueado y encola la fila INCIDENTE_RESUELTO
// (RN-047, FR-078).
func (s *Servicio) Resolver(ctx context.Context, incidenteID, numero, descripcion string, e auditoria.Entrada) (*Incidente, error) {
	numero, descripcion = strings.TrimSpace(numero), strings.TrimSpace(descripcion)
	if n := len([]rune(numero)); n < 3 || n > 80 {
		return nil, proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS", "El número de la resolución es obligatorio (de 3 a 80 caracteres)")
	}
	if n := len([]rune(descripcion)); n < 5 || n > 4000 {
		return nil, proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS", "La descripción es obligatoria (de 5 a 4000 caracteres)")
	}
	var leido *Incidente
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		inc, err := bloquearIncidente(ctx, tx, incidenteID)
		if err != nil {
			return err
		}
		if inc.estado != "RESTAURADO" && inc.estado != "ESPERANDO_RESOLUCION" {
			return proceso.NuevoRechazo(http.StatusConflict, "INCIDENTE_NO_RESOLUBLE",
				"Primero hay que restaurar o dejar el incidente esperando una resolución")
		}
		p, err := proceso.BloquearProceso(ctx, tx, inc.procesoID, 0)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE incidente SET estado = 'RESUELTO', resolucion_numero = $2, resolucion_descripcion = $3,
			resuelto_por = $4, resuelto_en = now() WHERE id = $1`, incidenteID, numero, descripcion, e.Usuario); err != nil {
			return err
		}
		if p.Estado == proceso.IntegridadComprometida {
			if err := tx.QueryRow(ctx, `UPDATE proceso SET estado = estado_previo, estado_previo = NULL, version = version + 1
				WHERE id = $1 RETURNING estado`, inc.procesoID).Scan(&p.Estado); err != nil {
				return err
			}
		}
		if s.Firmante != nil {
			_, huellas, err := ultimoCierre(ctx, tx, inc.procesoID)
			if err != nil {
				return err
			}
			valores := map[string]string{}
			for el, h := range huellas {
				valores[claveElemento[el]] = h.valor
			}
			if _, err := s.Firmante.Encolar(ctx, tx, p, publicacion.TipoIncidenteResuelto, valores, &numero, descripcion); err != nil {
				return err
			}
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionResolver, "incidente", incidenteID
		e.Detalle = map[string]any{"proceso_id": inc.procesoID, "resolucion": numero}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = Obtener(ctx, tx, incidenteID)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}
