// Package casosdeuso coordina los flujos de aplicación de la Spec 004 (orden de mérito,
// sorteo verificable, aprobación/publicación y programación de salas y turnos).
package casosdeuso

import (
	"context"
	"strings"
	"time"

	"serums/backend/internal/merito"
	"serums/backend/internal/proceso"
)

// CalculoResumen es la vista resumida de un cálculo de orden de mérito.
type CalculoResumen struct {
	ID                   string     `json:"id"`
	ProcesoID            string     `json:"procesoId"`
	Fase                 merito.Fase `json:"fase"`
	Estado               string     `json:"estado"`
	TotalAptos           int        `json:"totalAptos"`
	TotalNoAptos         int        `json:"totalNoAptos"`
	EmpatesPendientes    int        `json:"empatesPendientes"`
	HuellaCalculo        string     `json:"huellaCalculo"`
	HuellaPublicacion    string     `json:"huellaPublicacion,omitempty"`
	ResolucionAprobacion string     `json:"resolucionAprobacion,omitempty"`
	CalculadoPor         string     `json:"calculadoPor"`
	CalculadoEn          time.Time  `json:"calculadoEn"`
	AprobadoPor          string     `json:"aprobadoPor,omitempty"`
	PublicadoPor         string     `json:"publicadoPor,omitempty"`
}

// PosicionVista representa una fila del orden de mérito (siempre enmascarada).
type PosicionVista struct {
	Puesto               int       `json:"puesto"`
	Profesion            string    `json:"profesion"`
	DocumentoEnmascarado string    `json:"documentoEnmascarado"`
	NombreCompleto       string    `json:"nombreCompleto"`
	NotaEvaluacion       string    `json:"notaEvaluacion"`
	PPPVerificado        string    `json:"pppVerificado"`
	BonificacionAplicada string    `json:"bonificacionAplicada"`
	PuntajeFinal         string    `json:"puntajeFinal"`
	InscritoEn           time.Time `json:"inscritoEn"`
	EmpatePendiente      bool      `json:"empatePendiente"`
	GrupoEmpate          string    `json:"grupoEmpate,omitempty"`
	SorteoActaID         string    `json:"sorteoActaId,omitempty"`
}

// DetalleCalculo agrupa el resumen, las posiciones y las actas de sorteo del cálculo.
type DetalleCalculo struct {
	Calculo     CalculoResumen      `json:"calculo"`
	Posiciones  []PosicionVista     `json:"posiciones"`
	ActasSorteo []merito.ActaSorteo `json:"actasSorteo"`
}

// ProgramaVista representa el programa de salas y turnos de una fase.
type ProgramaVista struct {
	ID                   string               `json:"id"`
	ProcesoID            string               `json:"procesoId"`
	Fase                 merito.Fase          `json:"fase"`
	Estado               string               `json:"estado"`
	ProgramadoPor        string               `json:"programadoPor"`
	AprobadoPor          string               `json:"aprobadoPor,omitempty"`
	ResolucionAprobacion string               `json:"resolucionAprobacion,omitempty"`
	PublicadoPor         string               `json:"publicadoPor,omitempty"`
	HuellaEntrega        string               `json:"huellaEntrega,omitempty"`
	Salas                []merito.SalaEntrada `json:"salas"`
}

// TurnoPostulante muestra la asignación de sala y turno al postulante autenticado.
type TurnoPostulante struct {
	SalaID      string    `json:"salaId,omitempty"`
	SalaNombre  string    `json:"salaNombre"`
	Inicio      time.Time `json:"inicio"`
	Fin         time.Time `json:"fin"`
	NumeroTurno int       `json:"numeroTurno"`
}

// MiMerito es la respuesta personalizada del postulante autenticado (FR-012).
type MiMerito struct {
	Condicion       string           `json:"condicion"` // APTO, NO_APTO, PENDIENTE
	Profesion       string           `json:"profesion,omitempty"`
	NotaEvaluacion  string           `json:"notaEvaluacion,omitempty"`
	PPPVerificado   string           `json:"pppVerificado,omitempty"`
	FormulaAplicada string           `json:"formulaAplicada,omitempty"`
	PuntajeFinal    string           `json:"puntajeFinal,omitempty"`
	Puesto          int              `json:"puesto,omitempty"`
	InscritoEn      *time.Time       `json:"inscritoEn,omitempty"`
	SorteoActaID    string           `json:"sorteoActaId,omitempty"`
	CausalNoApto    string           `json:"causalNoApto,omitempty"`
	Turno           *TurnoPostulante `json:"turno,omitempty"`
}

// NoAptoPublico representa una fila enmascarada del listado oficial de no aptos.
type NoAptoPublico struct {
	Profesion            string `json:"profesion"`
	DocumentoEnmascarado string `json:"documentoEnmascarado"`
	NombreCompleto       string `json:"nombreCompleto"`
	Causal               string `json:"causal"`
}

// PublicacionPublica es la instantánea pública y de Veedor (DNI enmascarado, cero contactos).
type PublicacionPublica struct {
	ProcesoCodigo  string               `json:"procesoCodigo"`
	Fase           merito.Fase          `json:"fase"`
	HuellaMerito   string               `json:"huellaMerito"`
	HuellaPrograma string               `json:"huellaPrograma,omitempty"`
	Aptos          []PosicionVista      `json:"aptos"`
	NoAptos        []NoAptoPublico      `json:"noAptos"`
	ActasSorteo    []merito.ActaSorteo  `json:"actasSorteo"`
	Salas          []merito.SalaEntrada `json:"salas"`
}

// ConductorHabilitado representa un conductor disponible para programar salas.
type ConductorHabilitado struct {
	Usuario string `json:"usuario"`
	Nombre  string `json:"nombre"`
}

// Almacen define el puerto de persistencia para la Spec 004.
type Almacen interface {
	Calcular(ctx context.Context, procesoID string, fase merito.Fase, actor string) (CalculoResumen, error)
	ObtenerCalculo(ctx context.Context, procesoID string, fase merito.Fase, profesion string, soloPublicado bool) (DetalleCalculo, error)
	Sortear(ctx context.Context, procesoID string, fase merito.Fase, profesion, grupoClave, semilla, actor string) (merito.ActaSorteo, error)
	VerificarActa(ctx context.Context, actaID string, permitirBorrador bool) (merito.VerificacionSorteo, error)
	AprobarMerito(ctx context.Context, procesoID string, fase merito.Fase, resolucion, actor string) (CalculoResumen, error)
	PublicarMerito(ctx context.Context, procesoID string, fase merito.Fase, actor string) (CalculoResumen, error)
	ObtenerPrograma(ctx context.Context, procesoID string, fase merito.Fase, soloPublicado bool) (ProgramaVista, error)
	GuardarSalas(ctx context.Context, procesoID string, fase merito.Fase, salas []merito.SalaEntrada, actor string) (ProgramaVista, error)
	AprobarSalas(ctx context.Context, procesoID string, fase merito.Fase, resolucion, actor string) (ProgramaVista, error)
	PublicarSalas(ctx context.Context, procesoID string, fase merito.Fase, actor string) (ProgramaVista, error)
	ListarConductores(ctx context.Context) ([]ConductorHabilitado, error)
	ObtenerMiMerito(ctx context.Context, procesoID string, fase merito.Fase, usuario string) (MiMerito, error)
	ObtenerPublicacionPublica(ctx context.Context, procesoID string, fase merito.Fase, profesion string) (PublicacionPublica, error)
}

// Servicio valida precondiciones de dominio antes de delegar en Almacen.
type Servicio struct {
	Almacen Almacen
}

func normalizarFase(f merito.Fase) (merito.Fase, error) {
	if strings.TrimSpace(string(f)) == "" {
		return merito.FaseRemunerada, nil
	}
	fase := merito.Fase(strings.ToUpper(strings.TrimSpace(string(f))))
	if !merito.FaseValida(fase) {
		return "", proceso.Invalido("FASE_INVALIDA", "la fase debe ser REMUNERADA o EQUIVALENTE")
	}
	return fase, nil
}

func validarProceso(procesoID string) error {
	if !proceso.EsUUID(procesoID) {
		return proceso.Invalido("PROCESO_INVALIDO", "identificador de proceso inválido")
	}
	return nil
}

func (s Servicio) Calcular(ctx context.Context, procesoID string, fase merito.Fase, actor string) (CalculoResumen, error) {
	if err := validarProceso(procesoID); err != nil {
		return CalculoResumen{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return CalculoResumen{}, err
	}
	return s.Almacen.Calcular(ctx, procesoID, f, actor)
}

func (s Servicio) ObtenerCalculo(ctx context.Context, procesoID string, fase merito.Fase, profesion string, soloPublicado bool) (DetalleCalculo, error) {
	if err := validarProceso(procesoID); err != nil {
		return DetalleCalculo{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return DetalleCalculo{}, err
	}
	return s.Almacen.ObtenerCalculo(ctx, procesoID, f, strings.ToUpper(strings.TrimSpace(profesion)), soloPublicado)
}

func (s Servicio) Sortear(ctx context.Context, procesoID string, fase merito.Fase, profesion, grupoClave, semilla, actor string) (merito.ActaSorteo, error) {
	if err := validarProceso(procesoID); err != nil {
		return merito.ActaSorteo{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return merito.ActaSorteo{}, err
	}
	if strings.TrimSpace(profesion) == "" || strings.TrimSpace(grupoClave) == "" {
		return merito.ActaSorteo{}, proceso.Invalido("SORTEO_INVALIDO", "profesión y grupo son obligatorios")
	}
	if len(strings.TrimSpace(semilla)) < 4 {
		return merito.ActaSorteo{}, proceso.Invalido("SEMILLA_INVALIDA", "la semilla pública debe tener al menos 4 caracteres")
	}
	return s.Almacen.Sortear(ctx, procesoID, f, strings.ToUpper(strings.TrimSpace(profesion)), strings.TrimSpace(grupoClave), strings.TrimSpace(semilla), actor)
}

func (s Servicio) VerificarActa(ctx context.Context, actaID string, permitirBorrador bool) (merito.VerificacionSorteo, error) {
	if !proceso.EsUUID(actaID) {
		return merito.VerificacionSorteo{}, proceso.Invalido("ACTA_INVALIDA", "identificador de acta inválido")
	}
	return s.Almacen.VerificarActa(ctx, actaID, permitirBorrador)
}

func (s Servicio) AprobarMerito(ctx context.Context, procesoID string, fase merito.Fase, resolucion, actor string) (CalculoResumen, error) {
	if err := validarProceso(procesoID); err != nil {
		return CalculoResumen{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return CalculoResumen{}, err
	}
	res := strings.TrimSpace(resolucion)
	if len(res) < 3 {
		return CalculoResumen{}, proceso.Invalido("RESOLUCION_REQUERIDA", "debe indicar un número de resolución válido")
	}
	return s.Almacen.AprobarMerito(ctx, procesoID, f, res, actor)
}

func (s Servicio) PublicarMerito(ctx context.Context, procesoID string, fase merito.Fase, actor string) (CalculoResumen, error) {
	if err := validarProceso(procesoID); err != nil {
		return CalculoResumen{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return CalculoResumen{}, err
	}
	return s.Almacen.PublicarMerito(ctx, procesoID, f, actor)
}

func (s Servicio) ObtenerPrograma(ctx context.Context, procesoID string, fase merito.Fase, soloPublicado bool) (ProgramaVista, error) {
	if err := validarProceso(procesoID); err != nil {
		return ProgramaVista{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return ProgramaVista{}, err
	}
	return s.Almacen.ObtenerPrograma(ctx, procesoID, f, soloPublicado)
}

func (s Servicio) GuardarSalas(ctx context.Context, procesoID string, fase merito.Fase, salas []merito.SalaEntrada, actor string) (ProgramaVista, error) {
	if err := validarProceso(procesoID); err != nil {
		return ProgramaVista{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return ProgramaVista{}, err
	}
	return s.Almacen.GuardarSalas(ctx, procesoID, f, salas, actor)
}

func (s Servicio) AprobarSalas(ctx context.Context, procesoID string, fase merito.Fase, resolucion, actor string) (ProgramaVista, error) {
	if err := validarProceso(procesoID); err != nil {
		return ProgramaVista{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return ProgramaVista{}, err
	}
	res := strings.TrimSpace(resolucion)
	if len(res) < 3 {
		return ProgramaVista{}, proceso.Invalido("RESOLUCION_REQUERIDA", "debe indicar un número de resolución válido")
	}
	return s.Almacen.AprobarSalas(ctx, procesoID, f, res, actor)
}

func (s Servicio) PublicarSalas(ctx context.Context, procesoID string, fase merito.Fase, actor string) (ProgramaVista, error) {
	if err := validarProceso(procesoID); err != nil {
		return ProgramaVista{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return ProgramaVista{}, err
	}
	return s.Almacen.PublicarSalas(ctx, procesoID, f, actor)
}

func (s Servicio) ListarConductores(ctx context.Context) ([]ConductorHabilitado, error) {
	return s.Almacen.ListarConductores(ctx)
}

func (s Servicio) ObtenerMiMerito(ctx context.Context, procesoID string, fase merito.Fase, usuario string) (MiMerito, error) {
	if err := validarProceso(procesoID); err != nil {
		return MiMerito{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return MiMerito{}, err
	}
	return s.Almacen.ObtenerMiMerito(ctx, procesoID, f, usuario)
}

func (s Servicio) ObtenerPublicacionPublica(ctx context.Context, procesoID string, fase merito.Fase, profesion string) (PublicacionPublica, error) {
	if err := validarProceso(procesoID); err != nil {
		return PublicacionPublica{}, err
	}
	f, err := normalizarFase(fase)
	if err != nil {
		return PublicacionPublica{}, err
	}
	return s.Almacen.ObtenerPublicacionPublica(ctx, procesoID, f, strings.ToUpper(strings.TrimSpace(profesion)))
}
