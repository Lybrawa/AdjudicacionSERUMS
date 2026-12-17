// Package acceso maneja la sesión BFF, los roles, la solo lectura del auditor y el alcance por
// institución (R-02, R-11).
package acceso

// Roles del reino (data-model.md, "Roles y permisos").
const (
	RolAdministrador = "administrador_funcional"
	RolAprobador     = "aprobador_digep"
	RolInstitucion   = "institucion_ofertante"
	RolAuditor       = "auditor"
	RolPostulante    = "postulante"
	RolRevisor       = "revisor"
	RolComiteCentral       = "comite_central"
	RolVeedor              = "veedor"
	RolConductorSala       = "conductor_sala"
	RolRegistrador         = "registrador"
	RolCoordinadorRegional = "coordinador_regional"
)

// RolesConocidos son los únicos roles que se aceptan del proveedor de identidad.
var RolesConocidos = []string{
	RolAdministrador, RolAprobador, RolInstitucion, RolAuditor,
	RolPostulante, RolRevisor, RolComiteCentral, RolVeedor, RolConductorSala,
	RolRegistrador, RolCoordinadorRegional,
}

// Accion es el permiso que declara cada ruta.
type Accion string

const (
	AccionBandejaInscripcion   Accion = "BANDEJA_INSCRIPCION"
	AccionRevisarInscripcion   Accion = "REVISAR_INSCRIPCION"
	AccionReasignarInscripcion Accion = "REASIGNAR_INSCRIPCION"
	AccionLeerPDFInscripcion   Accion = "LEER_PDF_INSCRIPCION"
	AccionMeritoCalcular       Accion = "MERITO_CALCULAR"
	AccionMeritoConsultar      Accion = "MERITO_CONSULTAR"
	AccionMeritoSortear        Accion = "MERITO_SORTEAR"
	AccionMeritoAprobar        Accion = "MERITO_APROBAR"
	AccionMeritoPublicar       Accion = "MERITO_PUBLICAR"
	AccionSalasProgramar       Accion = "SALAS_PROGRAMAR"
	AccionSalasConsultar       Accion = "SALAS_CONSULTAR"
	AccionSalasAprobar         Accion = "SALAS_APROBAR"
	AccionSalasPublicar        Accion = "SALAS_PUBLICAR"
	AccionMiMeritoConsultar    Accion = "MI_MERITO_CONSULTAR"
	AccionSalaEstado           Accion = "SALA_ESTADO"
	AccionSalaConducir         Accion = "SALA_CONDUCIR"
	AccionSalaAdjudicar        Accion = "SALA_ADJUDICAR"
	AccionSalaActa             Accion = "SALA_ACTA"
	AccionAdjudicacionAnular   Accion = "ADJUDICACION_ANULAR"
	AccionAdjudicacionIncid    Accion = "ADJUDICACION_INCIDENCIA"
)

// Acciones de la funcionalidad 001.
const (
	AccionSesion               Accion = "SESION"
	AccionBorradorInscripcion  Accion = "BORRADOR_INSCRIPCION"
	AccionProcesoConsultar     Accion = "PROCESO_CONSULTAR"
	AccionProcesoCrear         Accion = "PROCESO_CREAR"
	AccionConfiguracionGuardar Accion = "CONFIGURACION_GUARDAR"
	AccionOfertaConsultar      Accion = "OFERTA_CONSULTAR"
	AccionOfertaCargar         Accion = "OFERTA_CARGAR"
	AccionOfertaAvance         Accion = "OFERTA_AVANCE"
	AccionOfertaDecidir        Accion = "OFERTA_DECIDIR"
	AccionOfertaConsolidar     Accion = "OFERTA_CONSOLIDAR"
	AccionPadronConsultar      Accion = "PADRON_CONSULTAR"
	AccionPadronCargar         Accion = "PADRON_CARGAR"
	AccionPadronDecidir        Accion = "PADRON_DECIDIR"
	AccionCargasConsultar      Accion = "CARGAS_CONSULTAR"
	AccionReporteConsultar     Accion = "REPORTE_CONSULTAR"
	AccionArchivoDescargar     Accion = "ARCHIVO_DESCARGAR"
	AccionMarcarListo          Accion = "MARCAR_LISTO"
	AccionHuellasConsultar     Accion = "HUELLAS_CONSULTAR"
	AccionHuellasVerificar     Accion = "HUELLAS_VERIFICAR"
	AccionResolucionRegistrar  Accion = "RESOLUCION_REGISTRAR"
	AccionResolucionConsultar  Accion = "RESOLUCION_CONSULTAR"
	AccionReaperturaSolicitar  Accion = "REAPERTURA_SOLICITAR"
	AccionReaperturaDecidir    Accion = "REAPERTURA_DECIDIR"
	AccionReaperturaConsultar  Accion = "REAPERTURA_CONSULTAR"
	AccionIncidenteConsultar   Accion = "INCIDENTE_CONSULTAR"
	AccionIncidenteRestaurar   Accion = "INCIDENTE_RESTAURAR"
	AccionIncidenteResolver    Accion = "INCIDENTE_RESOLVER"
	AccionAvisosConsultar      Accion = "AVISOS_CONSULTAR"
	AccionAuditoriaConsultar   Accion = "AUDITORIA_CONSULTAR"
	AccionAvisosLeer           Accion = "AVISOS_LEER"
)

var (
	todos       = []string{RolAdministrador, RolAprobador, RolInstitucion, RolAuditor}
	internos    = []string{RolAdministrador, RolAprobador, RolAuditor}
	soloAdmin   = []string{RolAdministrador}
	soloAprob   = []string{RolAprobador}
	supervision = []string{RolAprobador, RolAuditor}
)

// Permisos es la matriz "Roles y permisos" de data-model.md: acción → roles que pueden ejecutarla.
// Las reglas que dependen del dato (autor ≠ aprobador, institución propia, tipo de archivo) las
// comprueba cada servicio.
var Permisos = map[Accion][]string{
	AccionBandejaInscripcion:   {RolRevisor, RolAdministrador},
	AccionRevisarInscripcion:   {RolRevisor},
	AccionReasignarInscripcion: soloAdmin,
	AccionLeerPDFInscripcion:   {RolRevisor, RolPostulante},
	AccionMeritoCalcular:       soloAdmin,
	AccionMeritoConsultar:      {RolAdministrador, RolAprobador, RolComiteCentral, RolAuditor, RolVeedor},
	AccionMeritoSortear:        soloAdmin,
	AccionMeritoAprobar:        soloAprob,
	AccionMeritoPublicar:       {RolComiteCentral},
	AccionSalasProgramar:       soloAdmin,
	AccionSalasConsultar:       {RolAdministrador, RolAprobador, RolComiteCentral, RolAuditor, RolVeedor, RolConductorSala},
	AccionSalasAprobar:         soloAprob,
	AccionSalasPublicar:        {RolComiteCentral},
	AccionMiMeritoConsultar:    {RolPostulante},
	AccionSalaEstado:           {RolAdministrador, RolAprobador, RolComiteCentral, RolAuditor, RolVeedor, RolConductorSala, RolRegistrador, RolPostulante, RolCoordinadorRegional},
	AccionSalaConducir:         {RolConductorSala},
	AccionSalaAdjudicar:        {RolPostulante, RolRegistrador},
	AccionSalaActa:             {RolAdministrador, RolAprobador, RolComiteCentral, RolAuditor, RolVeedor, RolConductorSala, RolRegistrador, RolCoordinadorRegional},
	AccionAdjudicacionAnular:   {RolComiteCentral},
	AccionAdjudicacionIncid:    {RolCoordinadorRegional},
	AccionSesion:               RolesConocidos,
	AccionBorradorInscripcion:  {RolPostulante},
	AccionProcesoConsultar:     {RolAdministrador, RolAprobador, RolInstitucion, RolAuditor, RolComiteCentral, RolVeedor},
	AccionProcesoCrear:         soloAdmin,
	AccionConfiguracionGuardar: soloAdmin,
	AccionOfertaConsultar:      todos,
	AccionOfertaCargar:         {RolAdministrador, RolInstitucion}, // la institución, solo sus plazas (historia 6)
	AccionOfertaAvance:         soloAdmin,
	AccionOfertaDecidir:        soloAprob,
	AccionOfertaConsolidar:     soloAdmin,
	AccionPadronConsultar:      internos,
	AccionPadronCargar:         soloAdmin,
	AccionPadronDecidir:        soloAprob,
	AccionCargasConsultar:      todos, // la institución ve solo sus cargas, filtradas en el SQL (R-11)
	AccionReporteConsultar:     todos,
	AccionArchivoDescargar:     todos,
	AccionMarcarListo:          soloAdmin,
	AccionHuellasConsultar:     internos,
	AccionHuellasVerificar:     internos,
	AccionResolucionRegistrar:  soloAdmin,
	AccionResolucionConsultar:  internos,
	AccionReaperturaSolicitar:  soloAdmin,
	AccionReaperturaDecidir:    soloAprob,
	AccionReaperturaConsultar:  internos,
	AccionIncidenteConsultar:   internos,
	AccionIncidenteRestaurar:   soloAprob,
	AccionIncidenteResolver:    soloAprob,
	AccionAvisosConsultar:      internos, // 002: el administrador lee los avisos del auditor
	AccionAvisosLeer:           internos,
	AccionAuditoriaConsultar:   internos,
}

// Permite indica si alguno de los roles puede ejecutar la acción.
func Permite(accion Accion, roles []string) bool {
	permitidos, ok := Permisos[accion]
	if !ok {
		return false
	}
	for _, r := range roles {
		for _, p := range permitidos {
			if r == p {
				return true
			}
		}
	}
	return false
}

// AcotadoAInstitucion indica si la persona actúa solo como institución ofertante: tiene ese rol y
// ninguno interno. Sus consultas se filtran por su institución (R-11, FR-033).
func AcotadoAInstitucion(roles []string) bool {
	return TieneRol(roles, RolInstitucion) && !TieneRol(roles, RolAdministrador) &&
		!TieneRol(roles, RolAprobador) && !TieneRol(roles, RolAuditor)
}

// TieneRol indica si la lista contiene el rol.
func TieneRol(roles []string, rol string) bool {
	for _, r := range roles {
		if r == rol {
			return true
		}
	}
	return false
}
