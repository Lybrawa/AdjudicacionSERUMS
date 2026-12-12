// Package casosdeuso contiene los casos de uso de la oferta (anillo de casos de uso, ADR 0001):
// cargarla, aprobarla, devolverla, consolidar las cargas de las instituciones y consultarla. Solo
// habla con la base de datos por los puertos de este archivo; oferta/postgres los implementa.
package casosdeuso

import (
	"context"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/oferta"
	"serums/backend/internal/proceso"
)

// UnidadDeTrabajo ejecuta fn en una transacción con los repositorios ligados a ella.
type UnidadDeTrabajo interface {
	Ejecutar(ctx context.Context, fn func(Repositorios) error) error
}

// Repositorios son los puertos disponibles dentro de una unidad de trabajo.
type Repositorios struct {
	Oferta    RepositorioOferta
	Procesos  Procesos
	Cargas    Cargas
	Auditoria Auditor
}

// NuevaVersion son los datos de una versión BORRADOR que reemplaza a la vigente de su ámbito.
type NuevaVersion struct {
	ProcesoID  string
	Ambito     string
	Origen     string
	CargaID    string // vacía en una consolidación
	Usuario    string
	Reapertura *string
}

// RepositorioOferta guarda y lee las versiones de la oferta y sus plazas.
type RepositorioOferta interface {
	// Version devuelve la versión del proceso, bloqueada si se pide; nil si no existe.
	Version(ctx context.Context, procesoID, versionID string, bloquear bool) (*oferta.Version, error)
	// Vigente devuelve la versión no reemplazada del ámbito, o nil.
	Vigente(ctx context.Context, procesoID, ambito string) (*oferta.Version, error)
	Versiones(ctx context.Context, procesoID, ambito string) ([]*oferta.Version, error)
	// Totales llena los totales de cada versión.
	Totales(ctx context.Context, vs []*oferta.Version) error
	// Insertar reemplaza la versión vigente del ámbito (su carga aceptada queda NO_APROBADA) y crea
	// la nueva con sus plazas.
	Insertar(ctx context.Context, nv NuevaVersion, plazas []oferta.Plaza) (*oferta.Version, error)
	Aprobar(ctx context.Context, versionID, usuario, resolucion string) (*oferta.Version, error)
	Devolver(ctx context.Context, versionID, observaciones string) (*oferta.Version, error)
	Plazas(ctx context.Context, versionID, profesion, institucion string, pagina, tamano int) ([]oferta.PlazaDetalle, int, error)
	Avance(ctx context.Context, procesoID string) ([]oferta.AvanceInstitucion, error)
	// PlazasParciales devuelve las plazas de la carga parcial vigente de cada institución,
	// ordenadas por institución y fila.
	PlazasParciales(ctx context.Context, procesoID string) ([]oferta.Plaza, error)
	// InstitucionesFuera devuelve las instituciones del catálogo que no están en la lista.
	InstitucionesFuera(ctx context.Context, incluidas []string) ([]string, error)
	// Catalogo devuelve instituciones, ubigeos, establecimientos y profesiones, sin admitir ninguna.
	Catalogo(ctx context.Context) (*oferta.Catalogo, error)
}

// Procesos son las operaciones sobre el proceso que necesita la oferta.
type Procesos interface {
	Bloquear(ctx context.Context, procesoID string) (*proceso.Proceso, error)
	ExigirModificable(ctx context.Context, p *proceso.Proceso) error
	ReaperturaActiva(ctx context.Context, procesoID string) (*string, error)
	IncrementarVersion(ctx context.Context, p *proceso.Proceso) error
	ProfesionesAdmitidas(ctx context.Context, procesoID string) ([]string, error)
}

// Cargas registra y aprueba las cargas de archivo de la oferta.
type Cargas interface {
	Registrar(ctx context.Context, k *carga.Carga, errores []carga.ErrorFila) error
	// Aprobar deja APROBADA la carga si estaba ACEPTADA.
	Aprobar(ctx context.Context, id string) error
}

// Auditor registra una entrada en el registro encadenado (RN-041).
type Auditor interface {
	Registrar(ctx context.Context, e auditoria.Entrada) error
}

// Entrada es una carga de oferta recibida.
type Entrada struct {
	ProcesoID     string
	VersionVista  int // versión del proceso que el usuario estaba viendo (If-Match, R-09)
	NombreArchivo string
	Contenido     []byte // nil si el archivo superó los 20 MB
	Tamano        int64
	Auditoria     auditoria.Entrada // usuario, rol e IP de quien carga
	// Institucion es la institución ofertante que carga sus propias plazas (historia 6); vacía para
	// la oferta nacional del Administrador funcional.
	Institucion string
}
