package carga

import "serums/backend/internal/acceso"

// AccionDescargar es la acción de auditoría de una descarga (RN-041).
const AccionDescargar = "ARCHIVO_DESCARGAR"

// Quien es la identidad de quien consulta o descarga.
type Quien struct {
	Usuario       string
	Roles         []string
	InstitucionID string
}

// PuedeDescargar aplica la matriz de RN-039: el padrón lo descargan el Aprobador y el Auditor; la
// oferta, además, el Administrador, y cada institución, los archivos de sus propias cargas.
func PuedeDescargar(tipo string, institucionCarga *string, q Quien) bool {
	if acceso.TieneRol(q.Roles, acceso.RolAprobador) || acceso.TieneRol(q.Roles, acceso.RolAuditor) {
		return true
	}
	if tipo != "OFERTA" {
		return false
	}
	if acceso.TieneRol(q.Roles, acceso.RolAdministrador) {
		return true
	}
	return acceso.TieneRol(q.Roles, acceso.RolInstitucion) && institucionCarga != nil && *institucionCarga == q.InstitucionID
}

// PuedeVerReporte indica si q puede ver el reporte de errores de una carga: una institución
// ofertante solo los de sus propias cargas (R-11); los demás roles con permiso, todos.
func PuedeVerReporte(institucionCarga *string, q Quien) bool {
	if !acceso.TieneRol(q.Roles, acceso.RolInstitucion) || acceso.TieneRol(q.Roles, acceso.RolAdministrador) {
		return true
	}
	return institucionCarga != nil && *institucionCarga == q.InstitucionID
}

// Archivo es un archivo original descifrado.
type Archivo struct {
	Nombre    string
	Contenido []byte
}

// Almacenado es lo que se guarda de una carga para entregar su archivo.
type Almacenado struct {
	Tipo          string
	ProcesoID     string
	InstitucionID *string
	Nombre        string
	Cifrado       []byte // nil si superó el tamaño máximo
	Analisis      string
}

// MotivoNoEntregable explica por qué el archivo no se puede entregar todavía (FR-083): el antivirus
// lo encontró infectado, aún no lo analizó o no se conservó. Devuelve "" si se puede entregar.
func (a Almacenado) MotivoNoEntregable() string {
	switch {
	case a.Analisis == AnalisisInfectado:
		return "ARCHIVO_INFECTADO"
	case a.Cifrado == nil:
		return "ARCHIVO_NO_CONSERVADO"
	case a.Analisis == AnalisisPendiente:
		return "ARCHIVO_SIN_ANALIZAR"
	}
	return ""
}
