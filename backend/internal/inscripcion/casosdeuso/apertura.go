package casosdeuso

import (
	"context"
	"time"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
)

const AccionAbrir = "ABRIR_INSCRIPCION"

type Apertura struct {
	ProcesoID   string              `json:"procesoId"`
	AbiertaEn   string              `json:"abiertaEn"`
	Inscripcion inscripcion.Periodo `json:"inscripcion"`
	Subsanacion inscripcion.Periodo `json:"subsanacion"`
	Version     int                 `json:"-"`
}

type Procesos interface {
	Obtener(context.Context, string) (*proceso.Proceso, error)
}

type Verificador interface {
	Verificar(context.Context, string, string, auditoria.Entrada) ([]integridad.Resultado, *string, error)
}

type RepositorioApertura interface {
	FechaApertura(context.Context, string) (*time.Time, error)
	Abrir(context.Context, string, int, auditoria.Entrada) (Apertura, error)
}

type Aperturas struct {
	Procesos    Procesos
	Verificador Verificador
	Repo        RepositorioApertura
}

func (s Aperturas) FechaApertura(ctx context.Context, id string) (*time.Time, error) {
	if _, err := s.Procesos.Obtener(ctx, id); err != nil {
		return nil, err
	}
	return s.Repo.FechaApertura(ctx, id)
}

func (s Aperturas) Abrir(ctx context.Context, id string, version int, entrada auditoria.Entrada) (Apertura, error) {
	p, err := s.Procesos.Obtener(ctx, id)
	if err != nil {
		return Apertura{}, err
	}
	if err := proceso.ExigirVersionVista(version, p.Version); err != nil {
		return Apertura{}, err
	}
	if p.Estado != proceso.ListoParaConvocar {
		return Apertura{}, proceso.Conflicto("PROCESO_NO_DISPONIBLE", "El proceso debe estar listo para convocar y sin incidentes")
	}
	resultados, incidente, err := s.Verificador.Verificar(ctx, id, "PASO:INSCRIPCION", entrada)
	if err != nil {
		return Apertura{}, err
	}
	if err := exigirHuellasPublicadas(resultados, incidente); err != nil {
		return Apertura{}, err
	}
	return s.Repo.Abrir(ctx, id, version, entrada)
}

func exigirHuellasPublicadas(resultados []integridad.Resultado, incidente *string) error {
	if incidente != nil {
		return proceso.Conflicto("INTEGRIDAD_COMPROMETIDA", "La verificación de huellas abrió un incidente")
	}
	verificadas := make(map[proceso.Elemento]bool, len(resultados))
	for _, r := range resultados {
		if !r.Coincide {
			return proceso.Conflicto("INTEGRIDAD_COMPROMETIDA", "Una huella no coincide con el cierre")
		}
		verificadas[r.Elemento] = r.Publicada != nil
	}
	for _, e := range []proceso.Elemento{proceso.ElementoConfiguracion, proceso.ElementoOferta, proceso.ElementoPadron} {
		if !verificadas[e] {
			return proceso.Conflicto("HUELLAS_NO_PUBLICADAS", "Faltan huellas publicadas del último cierre")
		}
	}
	return nil
}
