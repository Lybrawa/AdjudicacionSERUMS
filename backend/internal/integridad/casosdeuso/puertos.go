// Package casosdeuso contiene los casos de uso de la integridad (anillo de casos de uso, ADR 0001):
// verificar las huellas contra lo guardado y lo publicado, abrir el incidente, restaurar y registrar
// la resolución (R-22). Solo habla con la base por los puertos de este archivo; integridad/postgres
// los implementa.
package casosdeuso

import (
	"context"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
)

// Adjudicaciones informa si el proceso ya tiene adjudicaciones y cuáles dependen de los registros
// alterados (RN-047). La implementa la funcionalidad 005; la 001 usa SinAdjudicaciones.
type Adjudicaciones interface {
	HayAdjudicaciones(ctx context.Context, procesoID string) (bool, error)
	DependientesDe(ctx context.Context, procesoID string, registros []proceso.Cambio) ([]string, error)
}

// SinAdjudicaciones responde siempre que no hay adjudicaciones.
type SinAdjudicaciones struct{}

// HayAdjudicaciones devuelve false.
func (SinAdjudicaciones) HayAdjudicaciones(context.Context, string) (bool, error) { return false, nil }

// DependientesDe devuelve una lista vacía.
func (SinAdjudicaciones) DependientesDe(context.Context, string, []proceso.Cambio) ([]string, error) {
	return nil, nil
}

// CopiaPublica lee un archivo del sitio público.
type CopiaPublica interface {
	Leer(ctx context.Context, ruta string) ([]byte, error)
}

// Lectura son las consultas fuera de una transacción que necesita la verificación.
type Lectura interface {
	// Proceso devuelve el proceso o el rechazo NO_ENCONTRADO.
	Proceso(ctx context.Context, id string) (*proceso.Proceso, error)
	// Recalcular recalcula las huellas del último cierre y las compara con las guardadas.
	Recalcular(ctx context.Context, procesoID string) ([]proceso.Comparacion, error)
	// UltimaSecuenciaPublicada es la última fila del proceso con huellas vigentes (no INCIDENTE), o 0.
	UltimaSecuenciaPublicada(ctx context.Context, procesoID string) (int, error)
	// Desbloqueado dice si el elemento está en el alcance de la corrección en curso (RN-052).
	Desbloqueado(ctx context.Context, p *proceso.Proceso, e proceso.Elemento) (bool, error)
	// Incidente devuelve el incidente o NO_ENCONTRADO.
	Incidente(ctx context.Context, id string) (*integridad.Incidente, error)
	// Incidentes devuelve los incidentes del proceso, el más reciente primero.
	Incidentes(ctx context.Context, procesoID string) ([]*integridad.Incidente, error)
	// Avisos devuelve los avisos dirigidos a los roles del usuario (FR-074).
	Avisos(ctx context.Context, usuario string, roles []string, soloNoLeidos bool) ([]integridad.Aviso, error)
	// MarcarLeido registra la lectura, o NO_ENCONTRADO si el aviso no es para esos roles.
	MarcarLeido(ctx context.Context, avisoID, usuario string, roles []string) error
}

// Turno elige a la única instancia que hace la verificación periódica.
type Turno interface {
	// Ejecutar toma el turno y llama a fn con los procesos congelados; obtenido es false (y fn no
	// se llama) si otra instancia lo tiene.
	Ejecutar(ctx context.Context, fn func(ids []string) error) (obtenido bool, err error)
}

// UnidadDeTrabajo ejecuta fn en una transacción con los repositorios ligados a ella.
type UnidadDeTrabajo interface {
	Ejecutar(ctx context.Context, fn func(Repositorios) error) error
}

// Repositorios son los puertos disponibles dentro de una unidad de trabajo.
type Repositorios struct {
	Incidentes Incidentes
	Procesos   Procesos
	Elementos  Elementos
	Cola       publicacioncu.Cola
	Auditoria  Auditor
}

// Incidentes guarda los incidentes y sus avisos.
type Incidentes interface {
	// Obtener devuelve el incidente, o nil si no existe.
	Obtener(ctx context.Context, id string) (*integridad.Incidente, error)
	// Bloquear toma el incidente, o devuelve nil si no existe.
	Bloquear(ctx context.Context, id string) (*integridad.Bloqueado, error)
	// UltimoDe devuelve el id del incidente más reciente del proceso.
	UltimoDe(ctx context.Context, procesoID string) (string, error)
	Insertar(ctx context.Context, procesoID, origen string, elementos []string, estadoPrevio string, hay bool,
		evidencia []byte, informe integridad.InformeImpacto) (string, error)
	Avisar(ctx context.Context, rol, procesoID, incidenteID, texto string) error
	// Esperar deja el incidente ESPERANDO_RESOLUCION.
	Esperar(ctx context.Context, id string, hay bool) error
	MarcarRestaurado(ctx context.Context, id, fuente, usuario string) error
	Resolver(ctx context.Context, id, numero, descripcion, usuario string) error
}

// Procesos son las operaciones sobre el proceso y sus cierres.
type Procesos interface {
	Bloquear(ctx context.Context, id string) (*proceso.Proceso, error)
	// Comprometer guarda el estado previo y pasa el proceso a INTEGRIDAD_COMPROMETIDA.
	Comprometer(ctx context.Context, id string) error
	// VolverAlEstadoPrevio devuelve el proceso al estado que tenía antes del incidente.
	VolverAlEstadoPrevio(ctx context.Context, id string) (string, error)
	// UltimoCierre devuelve el número del último cierre y sus huellas.
	UltimoCierre(ctx context.Context, procesoID string) (int, map[proceso.Elemento]integridad.HuellaCierre, error)
	InsertarHuella(ctx context.Context, procesoID string, cierre int, e proceso.Elemento, h integridad.HuellaCierre,
		incidenteID, usuario string) error
}

// Elementos leen y restauran la configuración, la oferta y el padrón.
type Elementos interface {
	Canonico(ctx context.Context, e proceso.Elemento, versionID string) (string, error)
	// CanonicoArchivo vuelve a procesar el archivo original; el error envuelve
	// proceso.ErrFuenteNoValida si el elemento no viene de un archivo o el archivo no sirve.
	CanonicoArchivo(ctx context.Context, e proceso.Elemento, versionID string) (string, error)
	// Restaurar crea una versión nueva desde una forma canónica verificada y devuelve su id.
	Restaurar(ctx context.Context, e proceso.Elemento, p *proceso.Proceso, versionCongelada, canonico, incidenteID,
		ordenadaPor string) (string, error)
	Snapshot(canonico string) ([]byte, error)
	LeerSnapshot(snapshot []byte) (string, error)
}

// Auditor registra una entrada de auditoría en la unidad de trabajo.
type Auditor interface {
	Registrar(ctx context.Context, e auditoria.Entrada) error
}
