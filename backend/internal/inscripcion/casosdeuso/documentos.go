package casosdeuso

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
)

const (
	Colegiatura               = "COLEGIATURA"
	PPP                       = "PPP"
	VersionAutorizacionCorreo = "003-v1"
)
const TextoAutorizacionCorreo = "Autorizo el uso de mi correo como medio formal de notificación del proceso SERUMS."

var ErrCustodia = errors.New("no se pudo confirmar el almacenamiento de las dos copias")
var ErrFirma = errors.New("no se pudo emitir el cargo firmado")

type Archivo struct {
	ID     string `json:"documentoId"`
	Tipo   string `json:"tipo"`
	Estado string `json:"estado"`
}

type Confirmacion struct {
	Declaracion bool     `json:"declaracion"`
	Autoriza    bool     `json:"autorizaNotificacionCorreo"`
	Documentos  []string `json:"documentos"`
}

type Recepcion struct {
	ID       string    `json:"recepcionId"`
	Instante time.Time `json:"instante"`
	Clase    string    `json:"clase"`
}

type AccionExpediente struct {
	Proceso    string
	Expediente string
	Actor      auditoria.Entrada
	Version    int
	Clave      string
}

type RepositorioDocumental interface {
	VerificarTitular(context.Context, AccionExpediente) error
	GuardarArchivo(context.Context, AccionExpediente, string, []byte) (Archivo, int, error)
	Subsanar(context.Context, AccionExpediente, []string) (Recepcion, int, error)
	Confirmar(context.Context, AccionExpediente, Confirmacion) (Recepcion, int, error)
	Cargo(context.Context, AccionExpediente, string) ([]byte, error)
	Archivo(context.Context, AccionExpediente, string, bool, bool) ([]byte, error)
}

type Documentos struct {
	Repo       RepositorioDocumental
	Escaner    antivirus.Escaner
	ValidarPDF func(context.Context, []byte) error
}

func (d Documentos) Adjuntar(ctx context.Context, a AccionExpediente, tipo string, lector io.Reader) (Archivo, int, error) {
	if tipo != Colegiatura && tipo != PPP {
		return Archivo{}, 0, proceso.Invalido("TIPO_INVALIDO", "Elija colegiatura o constancia del PPP")
	}
	if err := d.Repo.VerificarTitular(ctx, a); err != nil {
		return Archivo{}, 0, err
	}
	b, err := io.ReadAll(io.LimitReader(lector, MaximoPDFDemo+1))
	if err != nil {
		return Archivo{}, 0, err
	}
	if len(b) > MaximoPDFDemo {
		return Archivo{}, 0, proceso.MuyGrande("ARCHIVO_DEMASIADO_GRANDE", "El máximo es 1 MB por PDF")
	}
	if len(b) == 0 || d.ValidarPDF(ctx, b) != nil {
		return Archivo{}, 0, proceso.Invalido("PDF_INVALIDO", "El documento debe ser un PDF legible y sin contenido activo")
	}
	r, err := d.Escaner.Analizar(ctx, b)
	if err != nil {
		return Archivo{}, 0, fmt.Errorf("%w: %v", antivirus.ErrNoDisponible, err)
	}
	if r.Infectado {
		return Archivo{}, 0, proceso.Invalido("ARCHIVO_RECHAZADO", "El antivirus rechazó este documento")
	}
	return d.Repo.GuardarArchivo(ctx, a, tipo, b)
}

func (d Documentos) Confirmar(ctx context.Context, a AccionExpediente, c Confirmacion) (Recepcion, int, error) {
	if !c.Declaracion || !c.Autoriza {
		return Recepcion{}, 0, proceso.Invalido("DECLARACIONES_REQUERIDAS", "Confirme por separado la declaración y la autorización del correo")
	}
	if len(c.Documentos) != 2 || strings.EqualFold(c.Documentos[0], c.Documentos[1]) ||
		!proceso.EsUUID(c.Documentos[0]) || !proceso.EsUUID(c.Documentos[1]) {
		return Recepcion{}, 0, proceso.Invalido("DOCUMENTOS_REQUERIDOS", "Adjunte los dos PDF vigentes")
	}
	return d.Repo.Confirmar(ctx, a, c)
}
