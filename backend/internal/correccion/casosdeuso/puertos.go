// Package casosdeuso contiene los casos de uso de la corrección (anillo de casos de uso, ADR 0001):
// registrar resoluciones, solicitar, decidir y cancelar reaperturas, y cotejar lo corregido con el
// alcance al volver a cerrar. Solo habla con la base de datos por los puertos de este archivo;
// correccion/postgres los implementa.
package casosdeuso

import (
	"context"
	"errors"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/correccion"
	"serums/backend/internal/proceso"
)

// ErrDuplicada la devuelven Insertar y Actualizar si el número de resolución ya existe.
var ErrDuplicada = errors.New("resolución duplicada")

// UnidadDeTrabajo ejecuta fn en una transacción con los repositorios ligados a ella.
type UnidadDeTrabajo interface {
	Ejecutar(ctx context.Context, fn func(Repositorios) error) error
}

// Repositorios son los puertos disponibles dentro de una unidad de trabajo.
type Repositorios struct {
	Resoluciones Resoluciones
	Reaperturas  Reaperturas
	Procesos     Procesos
	Elementos    Elementos
	Auditoria    Auditor
}

// DocumentoGuardado es el documento de una resolución tal como se entrega.
type DocumentoGuardado struct {
	ProcesoID string
	Nombre    string
	Analisis  string
	Contenido []byte
}

// Resoluciones guarda y lee las resoluciones con su alcance y su documento cifrado.
type Resoluciones interface {
	// Obtener devuelve la resolución con su alcance, o nil si no existe.
	Obtener(ctx context.Context, id string) (*correccion.Resolucion, error)
	Listar(ctx context.Context, procesoID string) ([]*correccion.Resolucion, error)
	Alcance(ctx context.Context, id string) ([]proceso.Cambio, error)
	Insertar(ctx context.Context, procesoID string, in correccion.EntradaResolucion, doc *correccion.Documento, analisis, usuario string) (string, error)
	// Bloquear toma la resolución y dice si ya sustentó una reapertura confirmada (RN-038).
	Bloquear(ctx context.Context, id string) (usada bool, err error)
	Actualizar(ctx context.Context, id string, in correccion.EntradaResolucion) error
	CambiarDocumento(ctx context.Context, id string, doc *correccion.Documento, analisis string) error
	ReemplazarAlcance(ctx context.Context, id string, alcance []proceso.Cambio) error
	// Documento devuelve el documento descifrado, o nil si la resolución no existe.
	Documento(ctx context.Context, id string) (*DocumentoGuardado, error)
}

// Reaperturas guarda y lee las reaperturas y su informe de cambios.
type Reaperturas interface {
	// Obtener devuelve la reapertura (bloqueada si se pide), o nil si no existe.
	Obtener(ctx context.Context, id string, bloquear bool) (*correccion.Reapertura, error)
	Listar(ctx context.Context, procesoID string) ([]*correccion.Reapertura, error)
	// Ocupacion dice si la resolución ya sustentó una reapertura no rechazada y si el proceso tiene
	// una solicitada o confirmada.
	Ocupacion(ctx context.Context, resolucionID, procesoID string) (usada, pendiente bool, err error)
	Insertar(ctx context.Context, procesoID, resolucionID, usuario string) (string, error)
	Confirmar(ctx context.Context, id, usuario string) error
	Rechazar(ctx context.Context, id, usuario, motivo string) error
	Cancelar(ctx context.Context, id, usuario, motivo string, doc *correccion.Documento) error
	// Confirmada devuelve, bloqueada, la reapertura CONFIRMADA del proceso, o nil.
	Confirmada(ctx context.Context, procesoID string) (*correccion.Reapertura, error)
	GuardarInforme(ctx context.Context, id string, cambios []correccion.CambioDetallado) error
	Cerrar(ctx context.Context, id string) error
	InformeGuardado(ctx context.Context, id string) ([]correccion.CambioDetallado, error)
	// DescartarCorreccion deja NO_APROBADO el padrón en curso y NO_APROBADA las cargas aceptadas de
	// la reapertura.
	DescartarCorreccion(ctx context.Context, procesoID, reaperturaID, usuario string) error
}

// Procesos son las operaciones sobre el proceso que necesita la corrección.
type Procesos interface {
	// Bloquear toma el proceso; si versionVista > 0 debe coincidir con la actual (R-09).
	Bloquear(ctx context.Context, id string, versionVista int) (*proceso.Proceso, error)
	Obtener(ctx context.Context, id string) (*proceso.Proceso, error)
	// CambiarEstado fija el estado del proceso y sube su versión.
	CambiarEstado(ctx context.Context, id, estado string) error
	// Huellas devuelve las huellas de todos los cierres, el último primero.
	Huellas(ctx context.Context, id string) ([]proceso.HuellaGuardada, error)
	// Snapshot devuelve la forma canónica guardada con la huella (descifrada).
	Snapshot(ctx context.Context, procesoID string, h proceso.HuellaGuardada) (string, error)
}

// Elementos da acceso a la configuración, la oferta y el padrón sin depender de sus módulos.
type Elementos interface {
	Vigente(ctx context.Context, e proceso.Elemento, procesoID string) (string, error)
	Canonico(ctx context.Context, e proceso.Elemento, versionID string) (string, error)
	// Restaurar crea una versión nueva del elemento con la forma canónica congelada.
	Restaurar(ctx context.Context, e proceso.Elemento, p *proceso.Proceso, versionCongelada, canonico, usuario string) error
}

// Auditor registra una acción en la cadena de auditoría.
type Auditor interface {
	Registrar(ctx context.Context, e auditoria.Entrada) error
}
