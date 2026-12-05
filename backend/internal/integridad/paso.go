package integridad

import (
	"context"
	"net/http"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
)

// Pasos de no retorno que deben verificar antes de abrirse (RN-044, FR-072).
const (
	PasoAbrirInscripcion    = "ABRIR_INSCRIPCION"     // funcionalidad 003
	PasoPublicarOrdenMerito = "PUBLICAR_ORDEN_MERITO" // funcionalidad 004
	PasoAbrirAdjudicacion   = "ABRIR_ADJUDICACION"    // funcionalidad 005, antes de cada sesión
	PasoConfirmarReapertura = "CONFIRMAR_REAPERTURA"  // historia 7
	PasoRecerrar            = "RECERRAR"              // historia 7
)

// VerificarAntesDe es el contrato que cumplen las funcionalidades 003 a 005 antes de cada paso de
// no retorno: recalcula las huellas del último cierre y las compara con las guardadas y las
// publicadas. Si alguna no coincide, abre el incidente (que bloquea el proceso) y devuelve
// 409 INTEGRIDAD_COMPROMETIDA: el paso NO debe abrirse. También lo devuelve si el proceso ya
// estaba comprometido. Solo un error nil autoriza continuar.
func (s *Servicio) VerificarAntesDe(ctx context.Context, procesoID, paso string) error {
	p, err := proceso.Obtener(ctx, s.Pool, procesoID)
	if err != nil {
		return err
	}
	if p.Estado == proceso.IntegridadComprometida {
		return proceso.NuevoRechazo(http.StatusConflict, "INTEGRIDAD_COMPROMETIDA",
			"El proceso está bloqueado por un incidente de integridad; el paso "+paso+" no puede abrirse")
	}
	_, incidente, err := s.Verificar(ctx, procesoID, "PASO:"+paso, auditoria.Entrada{Usuario: auditoria.UsuarioSistema})
	if err != nil {
		return err
	}
	if incidente != nil {
		r := proceso.NuevoRechazo(http.StatusConflict, "INTEGRIDAD_COMPROMETIDA",
			"Las huellas no coinciden con las publicadas; el paso "+paso+" no se abrió y el proceso quedó bloqueado")
		r.Extra = map[string]any{"incidente_id": *incidente}
		return r
	}
	return nil
}
