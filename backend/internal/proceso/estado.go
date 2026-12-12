// Package proceso maneja el proceso SERUMS, sus estados, su configuración versionada, su cierre y
// su huella de integridad.
package proceso

import (
	"fmt"
	"time"
)

// Estados del proceso en esta funcionalidad (R-23).
const (
	EnPreparacion          = "EN_PREPARACION"
	ListoParaConvocar      = "LISTO_PARA_CONVOCAR"
	EnCorreccion           = "EN_CORRECCION"
	IntegridadComprometida = "INTEGRIDAD_COMPROMETIDA"
)

// Elemento es una de las tres partes que se congelan y se corrigen.
type Elemento string

// Elementos del proceso.
const (
	ElementoConfiguracion Elemento = "CONFIGURACION"
	ElementoOferta        Elemento = "OFERTA"
	ElementoPadron        Elemento = "PADRON"
)

// Proceso es la fila de la tabla proceso.
type Proceso struct {
	ID           string
	Anio         int
	Periodo      string
	Estado       string
	EstadoPrevio *string
	Version      int
	CreadoPor    string
	CreadoEn     time.Time
}

// Nombre devuelve el nombre del proceso, p. ej. 2026-II.
func (p *Proceso) Nombre() string { return fmt.Sprintf("%d-%s", p.Anio, p.Periodo) }

func esUUIDInterno(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

// EsUUID indica si s tiene forma de uuid.
func EsUUID(s string) bool { return esUUIDInterno(s) }

// ExigirModificableSegun comprueba que el elemento pueda cambiar en el estado del proceso. En
// corrección, permitido dice si la resolución autoriza el elemento (RN-037). No audita.
func ExigirModificableSegun(p *Proceso, e Elemento, permitido func() (bool, error)) error {
	switch p.Estado {
	case EnPreparacion:
		return nil
	case EnCorreccion:
		ok, err := permitido()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		return Conflicto("ELEMENTO_NO_AUTORIZADO",
			fmt.Sprintf("La resolución de la corrección no autoriza cambios en %s", e))
	case IntegridadComprometida:
		return Conflicto("INTEGRIDAD_COMPROMETIDA",
			"El proceso está bloqueado por un incidente de integridad")
	default:
		return Conflicto("PROCESO_CONGELADO",
			"El proceso está listo para convocar; solo se corrige mediante una resolución de la DIGEP")
	}
}
