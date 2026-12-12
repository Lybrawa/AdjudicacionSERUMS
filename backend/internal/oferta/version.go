// Package oferta contiene las entidades y reglas puras de la oferta de plazas (anillo de
// entidades, ADR 0001): la validación de las filas, la versión con sus totales y las reglas para
// aprobarla, devolverla y consolidarla. Los casos de uso están en oferta/casosdeuso y el SQL en
// oferta/postgres.
package oferta

import (
	"strings"
	"time"

	"serums/backend/internal/proceso"
)

// Acciones de auditoría de la oferta.
const (
	AccionCargar     = "OFERTA_CARGAR"
	AccionAprobar    = "OFERTA_APROBAR"
	AccionDevolver   = "OFERTA_DEVOLVER"
	AccionConsolidar = "OFERTA_CONSOLIDAR" // FR-034
)

// AmbitoNacional es el ámbito de la oferta nacional; las cargas parciales usan el id de la
// institución (historia 6).
const AmbitoNacional = "NACIONAL"

// Estados de una versión de la oferta.
const (
	EstadoBorrador    = "BORRADOR"
	EstadoAprobada    = "APROBADA"
	EstadoDevuelta    = "DEVUELTA"
	EstadoReemplazada = "REEMPLAZADA"
)

// Version es una versión de la oferta con sus totales (esquema OfertaVersion del contrato).
type Version struct {
	ID            string     `json:"id"`
	ProcesoID     string     `json:"-"`
	Numero        int        `json:"numero"`
	Ambito        string     `json:"ambito"`
	Estado        string     `json:"estado"`
	CargaID       *string    `json:"-"`
	CreadoPor     string     `json:"creado_por"`
	CreadoEn      time.Time  `json:"creado_en"`
	AprobadoPor   *string    `json:"aprobado_por"`
	AprobadoEn    *time.Time `json:"aprobado_en"`
	Resolucion    *string    `json:"resolucion"`
	Observaciones *string    `json:"observaciones"`
	Totales       Totales    `json:"totales"`
}

// AmbitoDe es el ámbito de la versión que crea una carga: la institución que carga o NACIONAL.
func AmbitoDe(institucion string) string {
	if institucion != "" {
		return institucion
	}
	return AmbitoNacional
}

// ExigirAdmitidas exige las profesiones admitidas antes de cargar la oferta.
func ExigirAdmitidas(admitidas []string) error {
	if len(admitidas) == 0 {
		return proceso.Conflicto("CONFIGURACION_INCOMPLETA",
			"Registre las profesiones admitidas en la configuración antes de cargar la oferta")
	}
	return nil
}

// ExigirDecidible exige que la versión sea la nacional vigente en borrador.
func ExigirDecidible(v *Version) error {
	switch {
	case v.Ambito != AmbitoNacional:
		return proceso.Conflicto("VERSION_NO_NACIONAL",
			"Solo se decide sobre la oferta nacional; consolide primero las cargas de las instituciones")
	case v.Estado == EstadoReemplazada:
		return proceso.Conflicto("VERSION_REEMPLAZADA",
			"Esta versión fue reemplazada por una carga nueva; revise la versión vigente")
	case v.Estado != EstadoBorrador:
		return proceso.Conflicto("VERSION_NO_BORRADOR",
			"Solo se decide sobre una oferta en borrador; una oferta devuelta se corrige con una carga nueva (RN-058)")
	}
	return nil
}

// ExigirAprobador exige que quien aprueba no haya cargado la oferta (RN-010, RN-056).
func ExigirAprobador(v *Version, usuario string) error {
	if v.CreadoPor == usuario {
		return proceso.Prohibido("AUTOR_NO_PUEDE_APROBAR", "Quien cargó la oferta no puede aprobarla")
	}
	return nil
}

// Resolucion limpia el número de resolución y exige de 3 a 80 caracteres (RN-009).
func Resolucion(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := len([]rune(s)); n < 3 || n > 80 {
		return "", proceso.Invalido("DATOS_INVALIDOS", "El número de la resolución es obligatorio (de 3 a 80 caracteres)")
	}
	return s, nil
}

// Observaciones limpia las observaciones de la devolución y exige de 5 a 4000 caracteres (FR-015).
func Observaciones(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := len([]rune(s)); n < 5 || n > 4000 {
		return "", proceso.Invalido("DATOS_INVALIDOS", "Las observaciones son obligatorias (de 5 a 4000 caracteres)")
	}
	return s, nil
}

// ExigirVisible oculta a una institución las versiones de otro ámbito: no sabe siquiera que
// existen (FR-033). institucion vacía: rol interno, ve todas.
func ExigirVisible(v *Version, institucion string) error {
	if institucion != "" && v.Ambito != institucion {
		return proceso.NoEncontrado("NO_ENCONTRADO", "La versión no existe")
	}
	return nil
}

// Consolidacion numera las plazas de las cargas parciales, ordenadas por institución, y devuelve
// las instituciones incluidas; sin plazas no hay nada que consolidar (FR-034).
func Consolidacion(plazas []Plaza) ([]string, error) {
	if len(plazas) == 0 {
		return nil, proceso.Conflicto("SIN_CARGAS_INSTITUCION",
			"Ninguna institución ha cargado plazas en este proceso; no hay nada que consolidar")
	}
	incluidas := []string{}
	for i := range plazas {
		plazas[i].FilaOrigen = i + 1
		if i == 0 || plazas[i].InstitucionID != plazas[i-1].InstitucionID {
			incluidas = append(incluidas, plazas[i].InstitucionID)
		}
	}
	return incluidas, nil
}

// PlazaDetalle es una plaza con los nombres de su establecimiento y ubicación (esquema Plaza).
type PlazaDetalle struct {
	InstitucionID   string `json:"institucion_id"`
	CodigoRenipress string `json:"codigo_renipress"`
	Establecimiento string `json:"establecimiento"`
	Ubigeo          string `json:"ubigeo"`
	Departamento    string `json:"departamento"`
	Provincia       string `json:"provincia"`
	Distrito        string `json:"distrito"`
	Profesion       string `json:"profesion"`
	Modalidad       string `json:"modalidad"`
	Grado           string `json:"grado_dificultad"`
	Cantidad        int    `json:"cantidad"`
}

// AvanceInstitucion es una fila del avance de carga por institución.
type AvanceInstitucion struct {
	InstitucionID string  `json:"institucion_id"`
	Nombre        string  `json:"nombre"`
	Cargo         bool    `json:"cargo"`
	VersionID     *string `json:"version_id"`
	TotalPlazas   int     `json:"total_plazas"`
}

// Consolidada es la respuesta de la consolidación: la versión nacional nueva y las instituciones
// del catálogo que aún no cargaron plazas.
type Consolidada struct {
	*Version
	InstitucionesSinCarga []string `json:"instituciones_sin_carga"`
}
