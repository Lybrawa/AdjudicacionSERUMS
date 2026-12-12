// Package integridad describe los incidentes de integridad (entidades, ADR 0001): qué se verificó,
// qué se alteró, cómo se avisa y cuándo se puede restaurar o resolver (R-22, RN-044 a RN-047).
// Los casos de uso están en integridad/casosdeuso y el SQL en integridad/postgres.
package integridad

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

// Acciones de auditoría.
const (
	AccionDetectar  = "INCIDENTE_DETECTAR"
	AccionRestaurar = "INCIDENTE_RESTAURAR"
	AccionResolver  = "INCIDENTE_RESOLVER"
)

// Fuentes de restauración (RN-046).
const (
	FuenteSnapshot        = "SNAPSHOT"
	FuenteArchivoOriginal = "ARCHIVO_ORIGINAL"
)

// Orígenes de una verificación.
const (
	OrigenPeriodica = "PERIODICA"
	OrigenManual    = "MANUAL"
)

// Pasos de no retorno que deben verificar antes de abrirse (RN-044, FR-072).
const (
	PasoAbrirInscripcion    = "ABRIR_INSCRIPCION"     // funcionalidad 003
	PasoPublicarOrdenMerito = "PUBLICAR_ORDEN_MERITO" // funcionalidad 004
	PasoAbrirAdjudicacion   = "ABRIR_ADJUDICACION"    // funcionalidad 005, antes de cada sesión
	PasoConfirmarReapertura = "CONFIRMAR_REAPERTURA"  // historia 7
	PasoRecerrar            = "RECERRAR"              // historia 7
)

// Estados de un incidente.
const (
	Abierto             = "ABIERTO"
	Restaurado          = "RESTAURADO"
	EsperandoResolucion = "ESPERANDO_RESOLUCION"
	Resuelto            = "RESUELTO"
)

// RolesAvisados reciben el aviso de un incidente (FR-074).
var RolesAvisados = []string{"aprobador_digep", "auditor"}

// InformeImpacto son los registros alterados y las adjudicaciones que dependen de ellos (RN-047).
type InformeImpacto struct {
	RegistrosAlterados      []proceso.Cambio `json:"registros_alterados"`
	AdjudicacionesAfectadas []string         `json:"adjudicaciones_afectadas"`
}

// Completar deja listas vacías en lugar de nil, como pide el contrato.
func (i *InformeImpacto) Completar() {
	if i.RegistrosAlterados == nil {
		i.RegistrosAlterados = []proceso.Cambio{}
	}
	if i.AdjudicacionesAfectadas == nil {
		i.AdjudicacionesAfectadas = []string{}
	}
}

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

// Bloqueado es lo que se lee de un incidente al tomarlo para restaurarlo o resolverlo.
type Bloqueado struct {
	ID, ProcesoID, Estado, EstadoPrevio string
	Elementos                           []string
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

// Resultado es la verificación de un elemento (resultados[] del contrato).
type Resultado struct {
	Elemento    proceso.Elemento `json:"elemento"`
	Guardada    string           `json:"guardada"`
	Publicada   *string          `json:"publicada"`
	Recalculada string           `json:"recalculada"`
	Coincide    bool             `json:"coincide"`
}

// HuellaCierre es la huella de un elemento en el último cierre, con su snapshot cifrado.
type HuellaCierre struct {
	VersionID, Valor string
	Snapshot         []byte
}

// NoEncontrado es el rechazo de un incidente que no existe.
func NoEncontrado() error { return proceso.NoEncontrado("NO_ENCONTRADO", "El incidente no existe") }

// AvisoNoEncontrado es el rechazo de un aviso que no existe o no es para el usuario.
func AvisoNoEncontrado() error { return proceso.NoEncontrado("NO_ENCONTRADO", "El aviso no existe") }

// ExigirAbierto: solo se restaura un incidente abierto.
func ExigirAbierto(estado string) error {
	if estado != Abierto {
		return proceso.Conflicto("INCIDENTE_NO_ABIERTO", "Solo se restaura un incidente abierto")
	}
	return nil
}

// ExigirResoluble: se resuelve un incidente restaurado o que espera una resolución.
func ExigirResoluble(estado string) error {
	if estado != Restaurado && estado != EsperandoResolucion {
		return proceso.Conflicto("INCIDENTE_NO_RESOLUBLE", "Primero hay que restaurar o dejar el incidente esperando una resolución")
	}
	return nil
}

// ValidarResolucion recorta y valida el número y la descripción de la resolución (FR-078).
func ValidarResolucion(numero, descripcion string) (string, string, error) {
	numero, descripcion = strings.TrimSpace(numero), strings.TrimSpace(descripcion)
	if n := len([]rune(numero)); n < 3 || n > 80 {
		return "", "", proceso.Invalido("DATOS_INVALIDOS", "El número de la resolución es obligatorio (de 3 a 80 caracteres)")
	}
	if n := len([]rune(descripcion)); n < 5 || n > 4000 {
		return "", "", proceso.Invalido("DATOS_INVALIDOS", "La descripción es obligatoria (de 5 a 4000 caracteres)")
	}
	return numero, descripcion, nil
}

// SolicitadoPor describe quién pidió la verificación, para la auditoría.
func SolicitadoPor(e auditoria.Entrada) string {
	if e.Usuario == "" {
		return auditoria.UsuarioSistema
	}
	return strings.TrimSpace(e.Usuario + " (" + e.Rol + ")")
}

// TextoAviso es el aviso al Aprobador y al Auditor (FR-074).
func TextoAviso(p *proceso.Proceso, nombres []string) string {
	return fmt.Sprintf("Incidente de integridad en el proceso %s: no coincide la huella de %s. El proceso quedó bloqueado.",
		p.Nombre(), strings.Join(nombres, ", "))
}

// DescripcionIncidente es la descripción de la fila pública INCIDENTE.
func DescripcionIncidente(nombres []string) string {
	return "Se detectó una alteración en: " + strings.Join(nombres, ", ") + ". El proceso está bloqueado."
}

// ComparacionPublica compara una huella recalculada también con la publicada, si la hay.
func ComparacionPublica(c proceso.Comparacion, publicadas map[string]string) Resultado {
	r := Resultado{Elemento: c.Elemento, Guardada: c.Guardada, Recalculada: c.Recalculada, Coincide: c.Coincide}
	if v, ok := publicadas[publicacion.ClaveElemento[c.Elemento]]; ok {
		r.Publicada = &v
		r.Coincide = r.Coincide && v == c.Recalculada
	}
	return r
}

// ErrCopiaAtrasada indica que la copia pública aún no tiene la última fila guardada.
var ErrCopiaAtrasada = errors.New("la copia pública aún no tiene la última fila")

// HuellasPublicadas lee del archivo público del proceso las huellas de la última fila que no es un
// INCIDENTE. Si esa fila no es la última guardada (ultima), la copia va atrasada: devuelve
// ErrCopiaAtrasada y no se compara con ella (R-22).
func HuellasPublicadas(archivo []byte, ultima int) (map[string]string, error) {
	var filas []struct {
		Secuencia int               `json:"secuencia"`
		Tipo      string            `json:"tipo"`
		Huellas   map[string]string `json:"huellas"`
	}
	if err := json.Unmarshal(archivo, &filas); err != nil {
		return nil, err
	}
	for i := len(filas) - 1; i >= 0; i-- {
		if filas[i].Tipo == publicacion.TipoIncidente {
			continue
		}
		if filas[i].Secuencia != ultima {
			return nil, fmt.Errorf("%w (publicada %d, guardada %d)", ErrCopiaAtrasada, filas[i].Secuencia, ultima)
		}
		return filas[i].Huellas, nil
	}
	return nil, nil
}
