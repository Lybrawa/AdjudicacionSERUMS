package casosdeuso

import (
	"context"
	"strings"
	"time"

	"serums/backend/internal/inscripcion"
	"serums/backend/internal/proceso"
)

const (
	Conforme  = "CONFORME"
	Observado = "OBSERVADO"
)

var causasRevision = map[string]bool{
	"ILEGIBLE": true, "INCOMPLETO": true, "DATOS_NO_COINCIDEN": true, "DOCUMENTO_INCORRECTO": true,
}

type Revision struct {
	Documento   string `json:"documentoId"`
	Decision    string `json:"decision,omitempty"`
	Causal      string `json:"causal,omitempty"`
	Explicacion string `json:"explicacion,omitempty"`
}

type Reasignacion struct {
	Revisor string `json:"revisorId"`
	Motivo  string `json:"motivo"`
}

type EntradaBandeja struct {
	Expediente string    `json:"expedienteId"`
	Estado     string    `json:"estado"`
	Recibido   time.Time `json:"recibidoEn"`
	Version    string    `json:"version"`
	Revisor    string    `json:"revisorId,omitempty"`
}

type Bandeja struct {
	Items     []EntradaBandeja `json:"items"`
	Siguiente string           `json:"siguiente,omitempty"`
}

type DetalleRevision struct {
	ID                    string              `json:"expedienteId"`
	Profesion             string              `json:"profesion"`
	Estado                string              `json:"estado"`
	Archivos              []Archivo           `json:"archivos"`
	Revisiones            []Revision          `json:"revisiones"`
	Observaciones         []Revision          `json:"observaciones"`
	Pendientes            []string            `json:"pendientes"`
	Recepciones           []Recepcion         `json:"recepciones"`
	VentanaSubsanacion    inscripcion.Periodo `json:"ventanaSubsanacion"`
	Causal                string              `json:"causal,omitempty"`
	PPP                   string              `json:"ppp,omitempty"`
	ImpedimentoConfirmado bool                `json:"impedimentoConfirmado,omitempty"`
	Version               int                 `json:"-"`
}

type ProcesoParaRevision struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

type Cierre struct {
	ID        string `json:"entregaId"`
	Version   int    `json:"version"`
	Inscritos int    `json:"inscritos"`
	Aptos     int    `json:"aptos"`
	NoAptos   int    `json:"noAptos"`
	Huella    string `json:"huella"`
}

type ResumenRevision struct {
	Cierre
	InscripcionTerminada     bool `json:"inscripcionTerminada"`
	PlazoVencido             bool `json:"plazoVencido"`
	VerificacionesPendientes int  `json:"verificacionesPendientes"`
}

type ConsultasRevision interface {
	Resumen(context.Context, string) (ResumenRevision, error)
	Cerrar(context.Context, AccionExpediente) (Cierre, error)
	MisProcesos(context.Context, string) ([]ProcesoParaRevision, error)
	Bandeja(context.Context, string, string, bool, string, string) (Bandeja, error)
	Detalle(context.Context, AccionExpediente) (DetalleRevision, error)
	RegistrarRevision(context.Context, AccionExpediente, Revision) error
	Devolver(context.Context, AccionExpediente) error
	Dictaminar(context.Context, AccionExpediente, Decision) error
	Reasignar(context.Context, AccionExpediente, Reasignacion) (EntradaBandeja, error)
}

type Revisores struct{ Repo ConsultasRevision }

func (s Revisores) Registrar(ctx context.Context, a AccionExpediente, r Revision) error {
	if !proceso.EsUUID(r.Documento) {
		return proceso.Invalido("DOCUMENTO_INVALIDO", "Seleccione un documento de este expediente")
	}
	r.Explicacion = strings.TrimSpace(r.Explicacion)
	switch r.Decision {
	case Conforme:
		if r.Causal != "" || r.Explicacion != "" {
			return proceso.Invalido("REVISION_INVALIDA", "Una conformidad no lleva observación")
		}
	case Observado:
		if !causasRevision[r.Causal] || len(r.Explicacion) < 1 || len(r.Explicacion) > 1000 {
			return proceso.Invalido("OBSERVACION_INVALIDA", "Seleccione una causal y explique qué debe corregirse en hasta 1000 caracteres")
		}
	default:
		return proceso.Invalido("REVISION_INVALIDA", "Indique CONFORME u OBSERVADO")
	}
	return s.Repo.RegistrarRevision(ctx, a, r)
}

func (s Revisores) Reasignar(ctx context.Context, a AccionExpediente, r Reasignacion) (EntradaBandeja, error) {
	r.Revisor = strings.TrimSpace(r.Revisor)
	r.Motivo = strings.TrimSpace(r.Motivo)
	if r.Revisor == "" || len(r.Revisor) > 255 || r.Motivo == "" || len(r.Motivo) > 1000 {
		return EntradaBandeja{}, proceso.Invalido("REASIGNACION_INVALIDA", "Indique un revisor y un motivo de hasta 1000 caracteres")
	}
	return s.Repo.Reasignar(ctx, a, r)
}

func ExpedienteNoAsignado() error {
	return proceso.NoEncontrado("EXPEDIENTE_NO_ENCONTRADO", "No hay un expediente disponible con estos datos")
}
