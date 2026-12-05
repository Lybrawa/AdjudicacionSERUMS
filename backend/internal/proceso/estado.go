// Package proceso maneja el proceso SERUMS, sus estados, su configuración versionada, su cierre y
// su huella de integridad.
package proceso

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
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

// Rechazo es un error de negocio con su código del contrato y el estado HTTP.
type Rechazo struct {
	Codigo    string
	Detalle   string
	Status    int
	Faltantes []string
	Extra     map[string]any
}

func (r *Rechazo) Error() string { return r.Codigo + ": " + r.Detalle }

// NuevoRechazo crea un rechazo.
func NuevoRechazo(status int, codigo, detalle string) *Rechazo {
	return &Rechazo{Codigo: codigo, Detalle: detalle, Status: status}
}

// ComoRechazo devuelve el Rechazo contenido en err, si lo hay.
func ComoRechazo(err error) (*Rechazo, bool) {
	var r *Rechazo
	if errors.As(err, &r) {
		return r, true
	}
	return nil, false
}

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

const columnas = "id, anio, periodo, estado, estado_previo, version, creado_por, creado_en"

func escanear(f pgx.Row) (*Proceso, error) {
	var p Proceso
	err := f.Scan(&p.ID, &p.Anio, &p.Periodo, &p.Estado, &p.EstadoPrevio, &p.Version, &p.CreadoPor, &p.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El proceso no existe")
	}
	return &p, err
}

// BloquearProceso toma el proceso con SELECT … FOR UPDATE. Si versionEsperada > 0 y no coincide con
// la actual, devuelve VERSION_DESACTUALIZADA (R-09).
func BloquearProceso(ctx context.Context, tx pgx.Tx, id string, versionEsperada int) (*Proceso, error) {
	if !esUUID(id) {
		return nil, NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El proceso no existe")
	}
	p, err := escanear(tx.QueryRow(ctx, "SELECT "+columnas+" FROM proceso WHERE id = $1 FOR UPDATE", id))
	if err != nil {
		return nil, err
	}
	if versionEsperada > 0 && versionEsperada != p.Version {
		return nil, &Rechazo{
			Codigo: "VERSION_DESACTUALIZADA", Status: http.StatusConflict,
			Detalle: fmt.Sprintf("El proceso cambió (versión %d); vuelva a cargar los datos", p.Version),
		}
	}
	return p, nil
}

// IncrementarVersion aumenta la versión del proceso tras un cambio.
func IncrementarVersion(ctx context.Context, tx pgx.Tx, p *Proceso) error {
	return tx.QueryRow(ctx, "UPDATE proceso SET version = version + 1 WHERE id = $1 RETURNING version", p.ID).Scan(&p.Version)
}

// PermisoCorreccion decide si un elemento puede cambiar durante una corrección. Lo provee el
// paquete de corrección (US7); mientras no exista, nada se desbloquea.
var PermisoCorreccion = func(ctx context.Context, tx pgx.Tx, p *Proceso, e Elemento) (bool, error) {
	return false, nil
}

// ExigirModificable comprueba que el elemento del proceso pueda cambiar. No audita: el manejador
// revierte la transacción y registra el rechazo en una propia.
func ExigirModificable(ctx context.Context, tx pgx.Tx, p *Proceso, e Elemento) error {
	switch p.Estado {
	case EnPreparacion:
		return nil
	case EnCorreccion:
		permitido, err := PermisoCorreccion(ctx, tx, p, e)
		if err != nil {
			return err
		}
		if permitido {
			return nil
		}
		return NuevoRechazo(http.StatusConflict, "ELEMENTO_NO_AUTORIZADO",
			fmt.Sprintf("La resolución de la corrección no autoriza cambios en %s", e))
	case IntegridadComprometida:
		return NuevoRechazo(http.StatusConflict, "INTEGRIDAD_COMPROMETIDA",
			"El proceso está bloqueado por un incidente de integridad")
	default:
		return NuevoRechazo(http.StatusConflict, "PROCESO_CONGELADO",
			"El proceso está listo para convocar; solo se corrige mediante una resolución de la DIGEP")
	}
}

func esUUID(s string) bool {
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
func EsUUID(s string) bool { return esUUID(s) }
