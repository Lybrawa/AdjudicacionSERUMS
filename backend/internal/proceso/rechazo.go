package proceso

import "errors"

// Tipo clasifica un rechazo de negocio sin depender de HTTP (ADR 0001); httpapi lo traduce al
// código de estado de la respuesta.
type Tipo int

// Tipos de rechazo.
const (
	TipoConflicto    Tipo = iota // el estado del elemento no permite la operación
	TipoNoEncontrado             // el elemento no existe o no es visible para quien pide
	TipoProhibido                // quien pide no puede hacerlo
	TipoInvalido                 // los datos no cumplen las reglas
	TipoPeticion                 // la petición está mal formada
	TipoPrecondicion             // falta o no coincide la versión vista (If-Match)
	TipoMuyGrande                // el archivo supera el tamaño máximo
)

// Rechazo es un error de negocio con su código del contrato y su tipo.
type Rechazo struct {
	Codigo    string
	Detalle   string
	Tipo      Tipo
	Faltantes []string
	Extra     map[string]any
}

func (r *Rechazo) Error() string { return r.Codigo + ": " + r.Detalle }

// EsNoEncontrado indica si el rechazo es por un elemento que no existe.
func (r *Rechazo) EsNoEncontrado() bool { return r.Tipo == TipoNoEncontrado }

// ComoRechazo devuelve el Rechazo contenido en err, si lo hay.
func ComoRechazo(err error) (*Rechazo, bool) {
	var r *Rechazo
	if errors.As(err, &r) {
		return r, true
	}
	return nil, false
}

func nuevo(t Tipo, codigo, detalle string) *Rechazo {
	return &Rechazo{Codigo: codigo, Detalle: detalle, Tipo: t}
}

// Conflicto crea un rechazo por el estado del elemento.
func Conflicto(codigo, detalle string) *Rechazo { return nuevo(TipoConflicto, codigo, detalle) }

// NoEncontrado crea un rechazo por un elemento que no existe.
func NoEncontrado(codigo, detalle string) *Rechazo { return nuevo(TipoNoEncontrado, codigo, detalle) }

// Prohibido crea un rechazo por falta de permiso.
func Prohibido(codigo, detalle string) *Rechazo { return nuevo(TipoProhibido, codigo, detalle) }

// Invalido crea un rechazo por datos que no cumplen las reglas.
func Invalido(codigo, detalle string) *Rechazo { return nuevo(TipoInvalido, codigo, detalle) }

// PeticionInvalida crea un rechazo por una petición mal formada.
func PeticionInvalida(codigo, detalle string) *Rechazo { return nuevo(TipoPeticion, codigo, detalle) }

// Precondicion crea un rechazo por una versión vista ausente o desactualizada.
func Precondicion(codigo, detalle string) *Rechazo { return nuevo(TipoPrecondicion, codigo, detalle) }

// MuyGrande crea un rechazo por un archivo que supera el tamaño máximo.
func MuyGrande(codigo, detalle string) *Rechazo { return nuevo(TipoMuyGrande, codigo, detalle) }
