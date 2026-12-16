// Package casosdeuso contiene los casos de uso de las cargas (anillo de casos de uso, ADR 0001) y
// los puertos que necesitan. No importa pgx, net/http ni internal/plataforma: la persistencia la
// pone carga/postgres y la raíz de composición (cmd/api) une ambos.
package casosdeuso

import (
	"context"
	"time"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
)

// UnidadDeTrabajo ejecuta fn en una transacción: confirma si fn no devuelve error y revierte en
// caso contrario. Los repositorios que recibe fn quedan ligados a esa transacción.
type UnidadDeTrabajo interface {
	Ejecutar(ctx context.Context, fn func(Repositorios) error) error
}

// Repositorios son los puertos de persistencia disponibles dentro de una unidad de trabajo.
type Repositorios struct {
	Cargas    RepositorioCargas
	Auditoria Auditor
}

// Filtro acota el listado del registro de archivos.
type Filtro struct {
	ProcesoID string
	Tipo      string // vacío: todos
	Estado    string // vacío: todos
	CargaID   string // vacío: todas; si no, solo esa carga (detalle de una carga, 002)
	// Acotada limita a las cargas de Institucion (R-11); con Institucion vacía no devuelve nada.
	Acotada        bool
	Institucion    string
	Pagina, Tamano int
}

// Pendiente es un archivo que el antivirus aún no analizó.
type Pendiente struct {
	ID      string
	Cifrado []byte
}

// RepositorioCargas guarda y lee cargas.
type RepositorioCargas interface {
	// Listar devuelve una página y el total; PuedeDescargar queda sin calcular.
	Listar(ctx context.Context, f Filtro) ([]CargaJSON, int, error)
	// Almacenado devuelve lo guardado de la carga, o nil si no existe.
	Almacenado(ctx context.Context, id string) (*carga.Almacenado, error)
	// Institucion devuelve la institución de la carga; existe es false si la carga no existe.
	Institucion(ctx context.Context, id string) (institucion *string, existe bool, err error)
	// Errores devuelve todos los errores de la carga, en orden de fila.
	Errores(ctx context.Context, id string) ([]carga.ErrorFila, error)
	// PendientesDeAnalisis devuelve hasta lote archivos con análisis PENDIENTE, los más antiguos primero.
	PendientesDeAnalisis(ctx context.Context, lote int) ([]Pendiente, error)
	// FijarAnalisis guarda el resultado del análisis si la carga sigue PENDIENTE.
	FijarAnalisis(ctx context.Context, id, estado string) error
}

// Auditor registra una entrada en el registro encadenado de auditoría (RN-041).
type Auditor interface {
	Registrar(ctx context.Context, e auditoria.Entrada) error
}

// Cifrador descifra los archivos guardados (R-24).
type Cifrador interface {
	Descifrar(cifrado []byte) ([]byte, error)
}

// CargaJSON es el esquema Carga del contrato (dato de salida de Listar).
type CargaJSON struct {
	ID             string    `json:"id"`
	Tipo           string    `json:"tipo"`
	InstitucionID  *string   `json:"institucion_id"`
	ReaperturaID   *string   `json:"reapertura_id"`
	NombreArchivo  string    `json:"nombre_archivo"`
	TamanoBytes    int64     `json:"tamano_bytes"`
	SHA256Archivo  *string   `json:"sha256_archivo"`
	Estado         string    `json:"estado"`
	MotivoEstado   *string   `json:"motivo_estado"`
	FilasTotales   int       `json:"filas_totales"`
	FilasConError  int       `json:"filas_con_error"`
	SubidoPor      string    `json:"subido_por"`
	SubidoEn       time.Time `json:"subido_en"`
	PuedeDescargar bool      `json:"puede_descargar"`
	// AnalisisAntivirus: solo LIMPIO se descarga (FR-083).
	AnalisisAntivirus string `json:"analisis_antivirus"`
}
