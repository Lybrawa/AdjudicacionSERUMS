// Package casosdeuso contiene los casos de uso del padrón (anillo de casos de uso, ADR 0001):
// cargarlo con doble carga, aprobarlo, rechazarlo y consultarlo. Solo habla con la base de datos
// por los puertos de este archivo; padron/postgres los implementa.
package casosdeuso

import (
	"context"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	cargacu "serums/backend/internal/carga/casosdeuso"
	"serums/backend/internal/padron"
	"serums/backend/internal/proceso"
)

// UnidadDeTrabajo ejecuta fn en una transacción con los repositorios ligados a ella.
type UnidadDeTrabajo interface {
	Ejecutar(ctx context.Context, fn func(Repositorios) error) error
}

// Repositorios son los puertos disponibles dentro de una unidad de trabajo.
type Repositorios struct {
	Padron    RepositorioPadron
	Procesos  Procesos
	Cargas    Cargas
	Auditoria Auditor
}

// RepositorioPadron guarda y lee las versiones del padrón y sus registros.
type RepositorioPadron interface {
	// EnCurso devuelve, bloqueada, la versión ESPERANDO_SEGUNDA_CARGA o PENDIENTE_APROBACION y el
	// autor de su carga A; nil si no hay.
	EnCurso(ctx context.Context, procesoID string) (*padron.Version, string, error)
	InsertarPostulantes(ctx context.Context, cargaID string, ps []padron.Postulante) error
	Postulantes(ctx context.Context, cargaID string) ([]padron.Postulante, error)
	// CrearVersion crea la versión con la carga A, esperando la segunda carga.
	CrearVersion(ctx context.Context, procesoID, origen, cargaA string, reapertura *string) (*padron.Version, error)
	// GuardarDiferencias guarda cada registro distinto entre las cargas A y B (RN-026).
	GuardarDiferencias(ctx context.Context, versionID, cargaA, cargaB string) error
	// CompletarConB añade la carga B y deja la versión PENDIENTE_APROBACION.
	CompletarConB(ctx context.Context, versionID, cargaB string, coinciden bool) (*padron.Version, error)
	// Version devuelve la versión del proceso, o nil si no existe.
	Version(ctx context.Context, procesoID, versionID string, bloquear bool) (*padron.Version, error)
	// Vigente devuelve el padrón aprobado más reciente, o nil.
	Vigente(ctx context.Context, procesoID string) (*padron.Version, error)
	Versiones(ctx context.Context, procesoID string) ([]*padron.Version, error)
	// Completar llena los totales y el número de diferencias de la versión.
	Completar(ctx context.Context, v *padron.Version) error
	// ReemplazarAprobado deja REEMPLAZADO el padrón aprobado del proceso.
	ReemplazarAprobado(ctx context.Context, procesoID string) error
	// Decidir guarda la decisión del Aprobador (APROBADO o NO_APROBADO).
	Decidir(ctx context.Context, versionID, estado, usuario string, motivo *string) (*padron.Version, error)
	Diferencias(ctx context.Context, v *padron.Version, pagina, tamano int) ([]padron.Diferencia, int, error)
	// Profesiones devuelve código → nombre de todas las profesiones del catálogo.
	Profesiones(ctx context.Context) (map[string]string, error)
}

// Procesos son las operaciones sobre el proceso que necesita el padrón.
type Procesos interface {
	Bloquear(ctx context.Context, procesoID string) (*proceso.Proceso, error)
	// ExigirModificable rechaza si el padrón no puede cambiar en el estado del proceso.
	ExigirModificable(ctx context.Context, p *proceso.Proceso) error
	ReaperturaActiva(ctx context.Context, procesoID string) (*string, error)
	IncrementarVersion(ctx context.Context, p *proceso.Proceso) error
	ProfesionesAdmitidas(ctx context.Context, procesoID string) ([]string, error)
	RangoNotas(ctx context.Context, procesoID string) (string, string, error)
}

// Cargas registra y actualiza las cargas de archivo del padrón.
type Cargas interface {
	Registrar(ctx context.Context, k *carga.Carga, errores []carga.ErrorFila) error
	// CuantasDe cuenta cuántas de las cargas subió el usuario.
	CuantasDe(ctx context.Context, ids []string, usuario string) (int, error)
	FijarEstado(ctx context.Context, ids []string, estado, motivo string) error
	Ficha(ctx context.Context, id string, q carga.Quien) (*cargacu.CargaJSON, error)
}

// Auditor registra una entrada en el registro encadenado (RN-041).
type Auditor interface {
	Registrar(ctx context.Context, e auditoria.Entrada) error
}

// VersionJSON es una versión con las fichas de sus cargas (esquema PadronVersion).
type VersionJSON struct {
	*padron.Version
	CargaA *cargacu.CargaJSON `json:"carga_a"`
	CargaB *cargacu.CargaJSON `json:"carga_b"`
}

// Entrada es una copia del padrón recibida.
type Entrada struct {
	ProcesoID       string
	VersionVista    int // versión del proceso (If-Match, R-09)
	NombreArchivo   string
	Contenido       []byte // nil si superó los 20 MB
	Tamano          int64
	SHA256Declarado string // opcional (FR-022)
	Auditoria       auditoria.Entrada
	Quien           carga.Quien
}
