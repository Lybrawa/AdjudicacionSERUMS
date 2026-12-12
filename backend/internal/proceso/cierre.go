package proceso

// Acciones de auditoría del proceso.
const (
	AccionCrear                = "PROCESO_CREAR"
	AccionGuardarConfiguracion = "CONFIGURACION_GUARDAR"
)

// AccionMarcarListo es la acción de auditoría del cierre.
const AccionMarcarListo = "PROCESO_MARCAR_LISTO"

// CierreInfo describe un cierre: su número y, si cierra una corrección, su reapertura y resolución.
type CierreInfo struct {
	Numero       int
	ReaperturaID *string
	Resolucion   *string
}

// ExigirModificableCierre explica por qué un proceso que no está en preparación no se cierra en
// esta historia (el cierre desde EN_CORRECCION llega con la historia 7).
func ExigirModificableCierre(p *Proceso) error {
	switch p.Estado {
	case ListoParaConvocar:
		return Conflicto("PROCESO_CONGELADO", "El proceso ya está listo para convocar")
	case IntegridadComprometida:
		return Conflicto("INTEGRIDAD_COMPROMETIDA", "El proceso está bloqueado por un incidente de integridad")
	default:
		return Conflicto("ESTADO_NO_PERMITIDO", "El proceso no se puede cerrar en su estado actual")
	}
}
