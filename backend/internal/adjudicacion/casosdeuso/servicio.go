// Package casosdeuso coordina los casos de uso de la sala de adjudicación en tiempo real,
// actas verificables y control posterior (Spec 005).
package casosdeuso

import (
	"context"
	"strings"
	"time"

	"serums/backend/internal/adjudicacion"
	"serums/backend/internal/proceso"
)

// TurnoVista expone el estado enmascarado de un turno dentro de la sala.
type TurnoVista struct {
	TurnoID              string     `json:"turnoId"`
	NumeroTurno          int        `json:"numeroTurno"`
	PuestoMerito         int        `json:"puestoMerito"`
	DocumentoEnmascarado string     `json:"documentoEnmascarado"`
	NombreCompleto       string     `json:"nombreCompleto"`
	Estado               string     `json:"estado"`
	Llamados             int        `json:"llamados"`
	Intentos             int        `json:"intentos"`
	VenceEn              *time.Time `json:"venceEn,omitempty"`
	EsPropio             bool       `json:"esPropio,omitempty"`
}

// PlazaVista representa una plaza disponible o agotada dentro de la sala.
type PlazaVista struct {
	CupoID          string `json:"cupoId"`
	CodigoRenipress string `json:"codigoRenipress"`
	Establecimiento string `json:"establecimiento"`
	InstitucionID   string `json:"institucionId"`
	GradoDificultad string `json:"gradoDificultad"`
	EsFfaaPnp       bool   `json:"esFfaaPnp"`
	Total           int    `json:"total"`
	Disponibles     int    `json:"disponibles"`
}

// SnapshotSala es la vista consistente del estado de la sala y el reloj oficial del servidor.
type SnapshotSala struct {
	SalaID        string                        `json:"salaId"`
	Nombre        string                        `json:"nombre"`
	Profesion     string                        `json:"profesion"`
	Fase          string                        `json:"fase"`
	Estado        string                        `json:"estado"`
	AhoraServidor time.Time                     `json:"ahoraServidor"`
	TurnoActual   int                           `json:"turnoActual"`
	MotivoPausa   string                        `json:"motivoPausa,omitempty"`
	Turnos        []TurnoVista                  `json:"turnos"`
	Plazas        []PlazaVista                  `json:"plazas"`
	UltimosEventos []adjudicacion.EventoBitacora `json:"ultimosEventos"`
}

// ConstanciaAdjudicacion es la constancia inmutable entregada al confirmar una plaza.
type ConstanciaAdjudicacion struct {
	ID                 string    `json:"id"`
	SalaID             string    `json:"salaId"`
	TurnoID            string    `json:"turnoId"`
	CodigoRenipress    string    `json:"codigoRenipress"`
	Establecimiento    string    `json:"establecimiento"`
	Modo               string    `json:"modo"`
	RegistradorUsuario string    `json:"registradorUsuario,omitempty"`
	Estado             string    `json:"estado"`
	HuellaConstancia   string    `json:"huellaConstancia"`
	AdjudicadoEn       time.Time `json:"adjudicadoEn"`
	RotuloFirma        string    `json:"rotuloFirma"`
}

// ActaSalaVista incluye el acta inmutable y la verificación de la cadena de bitácora.
type ActaSalaVista struct {
	ID                string                        `json:"id"`
	SalaID            string                        `json:"salaId"`
	TotalTurnos       int                           `json:"totalTurnos"`
	Adjudicados       int                           `json:"adjudicados"`
	Desistidos        int                           `json:"desistidos"`
	Ausentes          int                           `json:"ausentes"`
	HashBitacoraFinal string                        `json:"hashBitacoraFinal"`
	HuellaActa        string                        `json:"huellaActa"`
	RotuloFirma       string                        `json:"rotuloFirma"`
	Firmantes         []string                      `json:"firmantes"`
	CerradaPor        string                        `json:"cerradaPor"`
	EmitidaEn         time.Time                     `json:"emitidaEn"`
	CadenaValida      bool                          `json:"cadenaValida"`
	Eventos           []adjudicacion.EventoBitacora `json:"eventos,omitempty"`
}

// ControlPosteriorResultado resume una nulidad o incidencia regional registrada.
type ControlPosteriorResultado struct {
	ControlID              string `json:"controlId"`
	AdjudicacionID         string `json:"adjudicacionId"`
	Tipo                   string `json:"tipo"`
	EstadoAdjudicacion     string `json:"estadoAdjudicacion"`
	ProcesosInhabilitacion int    `json:"procesosInhabilitacion"`
}

// Almacen define el puerto de persistencia transaccional de la Spec 005.
type Almacen interface {
	ObtenerEstado(ctx context.Context, salaID, usuario string) (SnapshotSala, error)
	EventosDesde(ctx context.Context, salaID string, ultimoID int64) ([]adjudicacion.EventoBitacora, error)
	Abrir(ctx context.Context, salaID, conductor string) (SnapshotSala, error)
	Pausar(ctx context.Context, salaID, motivo, conductor string) (SnapshotSala, error)
	Reanudar(ctx context.Context, salaID, conductor string) (SnapshotSala, error)
	Llamar(ctx context.Context, salaID, conductor string) (SnapshotSala, error)
	AmpliarTiempo(ctx context.Context, salaID string, segundos int, motivo, conductor string) (SnapshotSala, error)
	DeclararAusente(ctx context.Context, salaID, conductor string) (SnapshotSala, error)
	Adjudicar(ctx context.Context, salaID, cupoID, claveIdem, actor string, esRegistrador bool, motivoContingencia string) (ConstanciaAdjudicacion, error)
	Desistir(ctx context.Context, salaID, actor string, esRegistrador bool, motivoContingencia string) (SnapshotSala, error)
	Cerrar(ctx context.Context, salaID, conductor string) (ActaSalaVista, error)
	ObtenerActa(ctx context.Context, salaID string) (ActaSalaVista, error)
	AnularAdjudicacion(ctx context.Context, adjudicacionID, resolucion, motivo, actor string) (ControlPosteriorResultado, error)
	RegistrarIncidencia(ctx context.Context, adjudicacionID, tipo, resolucion, motivo, actor string) (ControlPosteriorResultado, error)
}

// Servicio valida entradas y delega en Almacen.
type Servicio struct {
	Almacen Almacen
	Hub     *adjudicacion.HubSSE
}

func validarUUID(id, campo string) error {
	if !proceso.EsUUID(id) {
		return proceso.Invalido("ID_INVALIDO", campo+" inválido")
	}
	return nil
}

func (s Servicio) ObtenerEstado(ctx context.Context, salaID, usuario string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	return s.Almacen.ObtenerEstado(ctx, salaID, usuario)
}

func (s Servicio) EventosDesde(ctx context.Context, salaID string, ultimoID int64) ([]adjudicacion.EventoBitacora, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return nil, err
	}
	return s.Almacen.EventosDesde(ctx, salaID, ultimoID)
}

func (s Servicio) Abrir(ctx context.Context, salaID, conductor string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	return s.Almacen.Abrir(ctx, salaID, conductor)
}

func (s Servicio) Pausar(ctx context.Context, salaID, motivo, conductor string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	m := strings.TrimSpace(motivo)
	if len(m) < 5 {
		return SnapshotSala{}, proceso.Invalido("MOTIVO_REQUERIDO", "Indique un motivo de pausa de al menos 5 caracteres")
	}
	return s.Almacen.Pausar(ctx, salaID, m, conductor)
}

func (s Servicio) Reanudar(ctx context.Context, salaID, conductor string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	return s.Almacen.Reanudar(ctx, salaID, conductor)
}

func (s Servicio) Llamar(ctx context.Context, salaID, conductor string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	return s.Almacen.Llamar(ctx, salaID, conductor)
}

func (s Servicio) AmpliarTiempo(ctx context.Context, salaID string, segundos int, motivo, conductor string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	if segundos < 10 || segundos > 300 {
		return SnapshotSala{}, proceso.Invalido("SEGUNDOS_INVALIDOS", "La ampliación debe estar entre 10 y 300 segundos")
	}
	m := strings.TrimSpace(motivo)
	if len(m) < 5 {
		return SnapshotSala{}, proceso.Invalido("MOTIVO_REQUERIDO", "Indique el motivo de la ampliación")
	}
	return s.Almacen.AmpliarTiempo(ctx, salaID, segundos, m, conductor)
}

func (s Servicio) DeclararAusente(ctx context.Context, salaID, conductor string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	return s.Almacen.DeclararAusente(ctx, salaID, conductor)
}

func (s Servicio) Adjudicar(ctx context.Context, salaID, cupoID, claveIdem, actor string, esRegistrador bool, motivoContingencia string) (ConstanciaAdjudicacion, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return ConstanciaAdjudicacion{}, err
	}
	if err := validarUUID(cupoID, "cupoId"); err != nil {
		return ConstanciaAdjudicacion{}, err
	}
	if strings.TrimSpace(claveIdem) == "" {
		return ConstanciaAdjudicacion{}, proceso.PeticionInvalida("IDEMPOTENCIA_REQUERIDA", "Indique Idempotency-Key al adjudicar")
	}
	if esRegistrador && len(strings.TrimSpace(motivoContingencia)) < 5 {
		return ConstanciaAdjudicacion{}, proceso.Invalido("MOTIVO_REQUERIDO", "El Registrador debe indicar el motivo de contingencia")
	}
	return s.Almacen.Adjudicar(ctx, salaID, cupoID, strings.TrimSpace(claveIdem), actor, esRegistrador, strings.TrimSpace(motivoContingencia))
}

func (s Servicio) Desistir(ctx context.Context, salaID, actor string, esRegistrador bool, motivoContingencia string) (SnapshotSala, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return SnapshotSala{}, err
	}
	if esRegistrador && len(strings.TrimSpace(motivoContingencia)) < 5 {
		return SnapshotSala{}, proceso.Invalido("MOTIVO_REQUERIDO", "El Registrador debe indicar el motivo de contingencia")
	}
	return s.Almacen.Desistir(ctx, salaID, actor, esRegistrador, strings.TrimSpace(motivoContingencia))
}

func (s Servicio) Cerrar(ctx context.Context, salaID, conductor string) (ActaSalaVista, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return ActaSalaVista{}, err
	}
	return s.Almacen.Cerrar(ctx, salaID, conductor)
}

func (s Servicio) ObtenerActa(ctx context.Context, salaID string) (ActaSalaVista, error) {
	if err := validarUUID(salaID, "salaId"); err != nil {
		return ActaSalaVista{}, err
	}
	return s.Almacen.ObtenerActa(ctx, salaID)
}

func (s Servicio) AnularAdjudicacion(ctx context.Context, adjID, resolucion, motivo, actor string) (ControlPosteriorResultado, error) {
	if err := validarUUID(adjID, "adjudicacionId"); err != nil {
		return ControlPosteriorResultado{}, err
	}
	if len(strings.TrimSpace(resolucion)) < 3 || len(strings.TrimSpace(motivo)) < 5 {
		return ControlPosteriorResultado{}, proceso.Invalido("DATOS_REQUERIDOS", "Indique resolución (mín. 3) y motivo (mín. 5)")
	}
	return s.Almacen.AnularAdjudicacion(ctx, adjID, strings.TrimSpace(resolucion), strings.TrimSpace(motivo), actor)
}

func (s Servicio) RegistrarIncidencia(ctx context.Context, adjID, tipo, resolucion, motivo, actor string) (ControlPosteriorResultado, error) {
	if err := validarUUID(adjID, "adjudicacionId"); err != nil {
		return ControlPosteriorResultado{}, err
	}
	if _, err := adjudicacion.ProcesosInhabilitacion(tipo); err != nil {
		return ControlPosteriorResultado{}, err
	}
	if len(strings.TrimSpace(resolucion)) < 3 || len(strings.TrimSpace(motivo)) < 5 {
		return ControlPosteriorResultado{}, proceso.Invalido("DATOS_REQUERIDOS", "Indique resolución (mín. 3) y motivo (mín. 5)")
	}
	return s.Almacen.RegistrarIncidencia(ctx, adjID, tipo, strings.TrimSpace(resolucion), strings.TrimSpace(motivo), actor)
}
