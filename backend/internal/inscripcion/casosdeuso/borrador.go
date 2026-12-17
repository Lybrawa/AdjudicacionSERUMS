package casosdeuso

import (
	"context"
	"net/mail"
	"regexp"
	"strings"

	"serums/backend/internal/inscripcion"
	"serums/backend/internal/proceso"
)

const MaximoPDFDemo = 1_000_000
const avisoPrivacidadDemo = "Prototipo académico. Use únicamente datos y documentos sintéticos."

type Perfil struct {
	Nombre              string              `json:"nombre"`
	Documento           string              `json:"documentoEnmascarado"`
	Profesiones         []string            `json:"profesiones"`
	MaxBytesPPP         int                 `json:"maxBytesPPP"`
	MaxBytesColegiatura int                 `json:"maxBytesColegiatura"`
	AvisoPrivacidad     string              `json:"avisoPrivacidad"`
	Inscripcion         inscripcion.Periodo `json:"inscripcion"`
	Subsanacion         inscripcion.Periodo `json:"subsanacion"`
}

type Datos struct {
	Profesion string `json:"profesion"`
	Correo    string `json:"correo,omitempty"`
	Celular   string `json:"celular,omitempty"`
	Paso      int    `json:"paso"`
}

type Borrador struct {
	Reemplazos         []Archivo
	Constancia         *Recepcion
	PuedeSubsanar      bool
	ID                 string
	Datos              Datos
	Version            int
	Archivos           []Archivo
	Dictamen           Decision
	Pendientes         []string
	Recepcion          *Recepcion
	Observaciones      []Revision
	VentanaSubsanacion *inscripcion.Periodo
}

type RepositorioPostulante interface {
	MisProcesos(context.Context, string) ([]ProcesoParaRevision, error)
	Perfil(context.Context, string, string) (Perfil, error)
	Borrador(context.Context, string, string) (Borrador, error)
	Guardar(context.Context, string, string, Datos, int, string) (Borrador, error)
}

type Postulantes struct{ Repo RepositorioPostulante }

func (s Postulantes) Perfil(ctx context.Context, id, usuario string) (Perfil, error) {
	if !proceso.EsUUID(id) {
		return Perfil{}, ProcesoNoDisponible()
	}
	perfil, err := s.Repo.Perfil(ctx, id, usuario)
	if err != nil {
		return Perfil{}, err
	}
	perfil.MaxBytesPPP, perfil.MaxBytesColegiatura = MaximoPDFDemo, MaximoPDFDemo
	perfil.AvisoPrivacidad = avisoPrivacidadDemo
	return perfil, nil
}

func (s Postulantes) Borrador(ctx context.Context, id, usuario string) (Borrador, error) {
	if !proceso.EsUUID(id) {
		return Borrador{}, ProcesoNoDisponible()
	}
	return s.Repo.Borrador(ctx, id, usuario)
}

func (s Postulantes) Guardar(ctx context.Context, id, usuario string, d Datos, version int, clave string) (Borrador, error) {
	if !proceso.EsUUID(id) {
		return Borrador{}, ProcesoNoDisponible()
	}
	if err := validarDatos(d); err != nil {
		return Borrador{}, err
	}
	if strings.TrimSpace(clave) == "" || len(clave) > 100 {
		return Borrador{}, proceso.PeticionInvalida("IDEMPOTENCIA_INVALIDA", "Indique una Idempotency-Key de hasta 100 caracteres")
	}
	return s.Repo.Guardar(ctx, id, usuario, d, version, clave)
}

var nueveDigitos = regexp.MustCompile(`^[0-9]{9}$`)

func validarDatos(d Datos) error {
	if strings.TrimSpace(d.Profesion) == "" || len(d.Profesion) > 80 || d.Paso < 1 || d.Paso > 3 {
		return proceso.Invalido("DATOS_INVALIDOS", "Indique una profesión y un paso entre 1 y 3")
	}
	if d.Correo != "" {
		a, err := mail.ParseAddress(d.Correo)
		if err != nil || a.Address != d.Correo || len(d.Correo) > 254 {
			return proceso.Invalido("CORREO_INVALIDO", "Indique un correo electrónico válido")
		}
	}
	if d.Celular != "" && !nueveDigitos.MatchString(d.Celular) {
		return proceso.Invalido("CELULAR_INVALIDO", "El celular debe contener nueve dígitos")
	}
	return nil
}

func ProcesoNoDisponible() error {
	return proceso.NoEncontrado("INSCRIPCION_NO_DISPONIBLE", "No hay una inscripción disponible para esta cuenta y proceso")
}

func SinBorrador() error {
	return proceso.NoEncontrado("BORRADOR_NO_ENCONTRADO", "Todavía no hay un borrador de inscripción")
}
