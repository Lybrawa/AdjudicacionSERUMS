// Package casosdeuso contiene los casos de uso del proceso (anillo de casos de uso, ADR 0001):
// crearlo, guardar su configuración, decir qué le falta y marcarlo listo para convocar. Solo habla
// con la base de datos por los puertos de este archivo; proceso/postgres los implementa.
package casosdeuso

import (
	"context"
	"errors"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
)

// ErrDuplicado lo devuelve RepositorioProcesos.Insertar si ya hay un proceso con ese año y periodo.
var ErrDuplicado = errors.New("proceso duplicado")

// UnidadDeTrabajo ejecuta fn en una transacción con los repositorios ligados a ella.
type UnidadDeTrabajo interface {
	Ejecutar(ctx context.Context, fn func(Repositorios) error) error
}

// Repositorios son los puertos disponibles dentro de una unidad de trabajo.
type Repositorios struct {
	Procesos  RepositorioProcesos
	Elementos Elementos
	Cierre    Cierre
	Auditoria Auditor
}

// RepositorioProcesos guarda y lee el proceso y su configuración.
type RepositorioProcesos interface {
	Insertar(ctx context.Context, anio int, periodo, usuario string) (*proceso.Proceso, error)
	Obtener(ctx context.Context, id string) (*proceso.Proceso, error)
	// Listar devuelve los procesos, el más reciente primero.
	Listar(ctx context.Context) ([]*proceso.Proceso, error)
	ClavesRegla(ctx context.Context) ([]proceso.ClaveRegla, error)
	Hitos(ctx context.Context) ([]proceso.HitoCatalogo, error)
	// Huellas devuelve las huellas de todos los cierres, el último primero.
	Huellas(ctx context.Context, id string) ([]proceso.HuellaGuardada, error)
	// Bloquear toma el proceso hasta el fin de la transacción (R-09).
	Bloquear(ctx context.Context, id string) (*proceso.Proceso, error)
	// ExigirModificable rechaza si el elemento no puede cambiar en el estado del proceso.
	ExigirModificable(ctx context.Context, p *proceso.Proceso, e proceso.Elemento) error
	ReaperturaActiva(ctx context.Context, id string) (*string, error)
	Catalogo(ctx context.Context) (proceso.Catalogo, error)
	NumeroVigente(ctx context.Context, id string) (int, error)
	// InsertarVersion guarda la versión c (reglas y cronograma) y llena su id y fecha.
	InsertarVersion(ctx context.Context, procesoID string, c *proceso.Configuracion, reapertura *string) error
	IncrementarVersion(ctx context.Context, p *proceso.Proceso) error
	// Vigente devuelve la configuración vigente, o nil si aún no hay.
	Vigente(ctx context.Context, id string) (*proceso.Configuracion, error)
	Versiones(ctx context.Context, id string) ([]*proceso.Configuracion, error)
	// SiguienteCierre devuelve el número del próximo cierre del proceso.
	SiguienteCierre(ctx context.Context, id string) (int, error)
	// GuardarHuella guarda h con el snapshot cifrado de canonico y llena su fecha.
	GuardarHuella(ctx context.Context, procesoID string, h *proceso.HuellaGuardada, canonico string) error
	// MarcarListo deja el proceso LISTO_PARA_CONVOCAR y sube su versión.
	MarcarListo(ctx context.Context, p *proceso.Proceso) error
}

// Elementos da acceso a la oferta y al padrón sin depender de sus módulos.
type Elementos interface {
	// Aprobado dice si el elemento tiene una versión aprobada.
	Aprobado(ctx context.Context, e proceso.Elemento, procesoID string) (bool, error)
	// Incoherencias reúne lo que de los elementos aprobados no cumple la configuración (RN-016).
	Incoherencias(ctx context.Context, procesoID string) ([]string, error)
	// Vigente devuelve el id de la versión del elemento que se congela ("" si no hay).
	Vigente(ctx context.Context, e proceso.Elemento, procesoID string) (string, error)
	// Canonico devuelve la forma canónica de una versión del elemento (R-12).
	Canonico(ctx context.Context, e proceso.Elemento, versionID string) (string, error)
}

// Cierre son los pasos del cierre que proveen otros módulos.
type Cierre interface {
	// Recerrar, con el proceso EN_CORRECCION, valida la corrección y cierra la reapertura;
	// devuelve la reapertura y la resolución (historia 7).
	Recerrar(ctx context.Context, p *proceso.Proceso) (reaperturaID, resolucion string, err error)
	// Publicar encola la publicación del cierre (historia 8).
	Publicar(ctx context.Context, p *proceso.Proceso, info proceso.CierreInfo, huellas []proceso.HuellaGuardada) error
}

// Auditor registra una acción en la cadena de auditoría.
type Auditor interface {
	Registrar(ctx context.Context, e auditoria.Entrada) error
}
