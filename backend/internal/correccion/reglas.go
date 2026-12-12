package correccion

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"serums/backend/internal/padron"
	"serums/backend/internal/proceso"
)

// Acciones de auditoría de la historia 7.
const (
	AccionRegistrarResolucion  = "RESOLUCION_REGISTRAR"
	AccionActualizarResolucion = "RESOLUCION_ACTUALIZAR"
	AccionSolicitar            = "REAPERTURA_SOLICITAR"
	AccionConfirmar            = "REAPERTURA_CONFIRMAR"
	AccionRechazar             = "REAPERTURA_RECHAZAR"
	AccionCancelar             = "REAPERTURA_CANCELAR"
)

// Estados de la reapertura.
const (
	Solicitada = "SOLICITADA"
	Confirmada = "CONFIRMADA"
	Rechazada  = "RECHAZADA"
	Cancelada  = "CANCELADA"
	Cerrada    = "CERRADA"
)

// TamanoMaximoDocumento es el tamaño máximo del PDF de una resolución o de una cancelación.
const TamanoMaximoDocumento = 10 << 20

// MotivoDescarte es el motivo con que se descartan las versiones y cargas de una corrección cancelada.
const MotivoDescarte = "Corrección cancelada por resolución de la DIGEP"

// EntradaResolucion son los datos de una resolución (esquema ResolucionEntrada).
type EntradaResolucion struct {
	Numero  string           `json:"numero"`
	Fecha   string           `json:"fecha"`
	Tipo    string           `json:"tipo"`
	Motivo  string           `json:"motivo"`
	Alcance []proceso.Cambio `json:"alcance"`
}

// Documento es un PDF subido.
type Documento struct {
	Nombre    string
	Contenido []byte
	Tamano    int64
}

// Resolucion es una resolución registrada (esquema Resolucion).
type Resolucion struct {
	EntradaResolucion
	ID                string    `json:"id"`
	ProcesoID         string    `json:"proceso_id"`
	DocumentoNombre   string    `json:"documento_nombre"`
	DocumentoSHA256   string    `json:"documento_sha256"`
	DocumentoAnalisis string    `json:"documento_analisis"`
	RegistradaPor     string    `json:"registrada_por"`
	RegistradaEn      time.Time `json:"registrada_en"`
	Inmutable         bool      `json:"inmutable"`
}

// Reapertura es una reapertura con su resolución y sus huellas (esquema Reapertura).
type Reapertura struct {
	ID                     string                   `json:"id"`
	ProcesoID              string                   `json:"proceso_id"`
	ResolucionID           string                   `json:"resolucion_id"`
	ResolucionNumero       string                   `json:"resolucion_numero"`
	Estado                 string                   `json:"estado"`
	ElementosDesbloqueados []proceso.Elemento       `json:"elementos_desbloqueados"`
	SolicitadaPor          string                   `json:"solicitada_por"`
	SolicitadaEn           time.Time                `json:"solicitada_en"`
	DecididaPor            *string                  `json:"decidida_por"`
	DecididaEn             *time.Time               `json:"decidida_en"`
	MotivoRechazo          *string                  `json:"motivo_rechazo"`
	CerradaEn              *time.Time               `json:"cerrada_en"`
	CanceladaPor           *string                  `json:"cancelada_por"`
	CanceladaEn            *time.Time               `json:"cancelada_en"`
	MotivoCancelacion      *string                  `json:"motivo_cancelacion"`
	HuellasAnteriores      []proceso.HuellaGuardada `json:"huellas_anteriores"`
	HuellasNuevas          []proceso.HuellaGuardada `json:"huellas_nuevas"`
}

// DatosInvalidos agrupa los errores de una resolución en DATOS_INVALIDOS.
func DatosInvalidos(errs []string) error {
	r := proceso.Invalido("DATOS_INVALIDOS", "La resolución tiene datos inválidos")
	r.Faltantes = errs
	return r
}

// Validar normaliza la entrada y comprueba número, fecha, tipo, motivo y alcance (RN-036).
func (in *EntradaResolucion) Validar() error {
	in.Numero, in.Tipo, in.Motivo = strings.TrimSpace(in.Numero), strings.TrimSpace(in.Tipo), strings.TrimSpace(in.Motivo)
	in.Alcance = normalizarAlcance(in.Alcance)
	var errs []string
	if n := utf8.RuneCountInString(in.Numero); n < 3 || n > 80 {
		errs = append(errs, "El número debe tener de 3 a 80 caracteres")
	}
	if _, err := time.Parse(time.DateOnly, in.Fecha); err != nil {
		errs = append(errs, "La fecha debe tener el formato AAAA-MM-DD")
	}
	if in.Tipo != "RECTIFICACION" && in.Tipo != "MODIFICACION" {
		errs = append(errs, "El tipo debe ser RECTIFICACION o MODIFICACION")
	}
	if n := utf8.RuneCountInString(in.Motivo); n < 5 || n > 4000 {
		errs = append(errs, "El motivo debe tener de 5 a 4000 caracteres")
	}
	if len(in.Alcance) > 5000 {
		errs = append(errs, "El alcance admite como máximo 5000 cambios")
	} else {
		errs = append(errs, ValidarAlcance(in.Alcance)...)
	}
	if len(errs) > 0 {
		return DatosInvalidos(errs)
	}
	return nil
}

// ExigirPDF exige un documento PDF de hasta 10 MB (FR-083). El antivirus se pasa aparte.
func ExigirPDF(d *Documento) error {
	if d == nil || d.Tamano == 0 {
		return proceso.Invalido("DOCUMENTO_INVALIDO", "Adjunte el documento en PDF")
	}
	if d.Tamano > TamanoMaximoDocumento || d.Contenido == nil {
		return proceso.MuyGrande("ARCHIVO_DEMASIADO_GRANDE", "El documento supera el tamaño máximo de 10 MB")
	}
	if !bytes.HasPrefix(d.Contenido, []byte("%PDF-")) {
		return proceso.Invalido("DOCUMENTO_INVALIDO", "El documento debe ser un PDF")
	}
	return nil
}

// NombreDocumento devuelve el nombre con que se guarda el documento (como mucho 255 caracteres).
func NombreDocumento(d *Documento) string {
	n := strings.TrimSpace(d.Nombre)
	if n == "" {
		n = "documento.pdf"
	}
	if utf8.RuneCountInString(n) > 255 {
		n = string([]rune(n)[:255])
	}
	return n
}

// ValidarMotivo exige un motivo de 5 a 4000 caracteres.
func ValidarMotivo(motivo string) (string, error) {
	motivo = strings.TrimSpace(motivo)
	if n := utf8.RuneCountInString(motivo); n < 5 || n > 4000 {
		return "", proceso.Invalido("DATOS_INVALIDOS", "El motivo debe tener de 5 a 4000 caracteres")
	}
	return motivo, nil
}

// Inmutable es el rechazo de cambiar una resolución que ya sustentó una reapertura (RN-038).
func Inmutable() error {
	return proceso.Conflicto("RESOLUCION_INMUTABLE",
		"La resolución ya sustenta una reapertura confirmada: no se modifica (RN-038)")
}

// NoExisteResolucion es el rechazo de una resolución desconocida.
func NoExisteResolucion() error {
	return proceso.NoEncontrado("NO_ENCONTRADO", "La resolución no existe")
}

// NoExisteReapertura es el rechazo de una reapertura desconocida.
func NoExisteReapertura() error {
	return proceso.NoEncontrado("NO_ENCONTRADO", "La reapertura no existe")
}

// ExigirEstado rechaza si la reapertura no está en el estado que pide la acción.
func ExigirEstado(x *Reapertura, estado string) error {
	if x.Estado != estado {
		return proceso.Conflicto("ESTADO_NO_PERMITIDO",
			fmt.Sprintf("La reapertura está %s; esta acción requiere que esté %s", x.Estado, estado))
	}
	return nil
}

// ExigirOtroDecisor impide que quien solicitó la reapertura la decida (RN-031); accion es
// "confirmarla" o "decidirla".
func ExigirOtroDecisor(x *Reapertura, usuario, accion string) error {
	if x.SolicitadaPor == usuario {
		return proceso.Prohibido("SOLICITANTE_NO_PUEDE_CONFIRMAR",
			"Quien solicitó la reapertura no puede "+accion+" (RN-031)")
	}
	return nil
}

// ExigirReabrible exige un proceso listo para convocar (RN-033).
func ExigirReabrible(p *proceso.Proceso) error {
	if p.Estado != proceso.ListoParaConvocar {
		return proceso.Conflicto("PROCESO_NO_REABRIBLE", "Solo se reabre un proceso listo para convocar (RN-033)")
	}
	return nil
}

// ResolucionRequerida es el rechazo de una solicitud sin resolución válida para el proceso.
func ResolucionRequerida(detalle string) error {
	return proceso.Invalido("RESOLUCION_REQUERIDA", detalle)
}

// ExigirSolicitable aplica RN-034, RN-050 y RN-033 a una nueva solicitud: la resolución no sustentó
// otra reapertura, el proceso no tiene otra en curso y está listo para convocar.
func ExigirSolicitable(p *proceso.Proceso, res *Resolucion, usada, pendiente bool) error {
	switch {
	case usada:
		return proceso.Conflicto("RESOLUCION_YA_USADA",
			fmt.Sprintf("La resolución %s ya sustentó una reapertura (RN-034)", res.Numero))
	case pendiente:
		return proceso.Conflicto("REAPERTURA_PENDIENTE",
			"El proceso ya tiene una reapertura solicitada o en curso (RN-050)")
	}
	return ExigirReabrible(p)
}

// UltimoCierre devuelve, de las huellas ordenadas del último cierre al primero, las del último.
func UltimoCierre(hs []proceso.HuellaGuardada) []proceso.HuellaGuardada {
	var out []proceso.HuellaGuardada
	for _, h := range hs {
		if h.Cierre == hs[0].Cierre {
			out = append(out, h)
		}
	}
	return out
}

// Completar añade a la reapertura los elementos que desbloquea su alcance y las huellas de antes y
// después: anteriores, las del último cierre previo a la solicitud; nuevas, las del cierre de esta
// reapertura.
func (x *Reapertura) Completar(alcance []proceso.Cambio, hs []proceso.HuellaGuardada) {
	x.ElementosDesbloqueados = ElementosDesbloqueados(alcance)
	if x.ElementosDesbloqueados == nil {
		x.ElementosDesbloqueados = []proceso.Elemento{}
	}
	x.HuellasAnteriores, x.HuellasNuevas = []proceso.HuellaGuardada{}, []proceso.HuellaGuardada{}
	anterior := 0
	for _, h := range hs {
		if h.ReaperturaID != nil && *h.ReaperturaID == x.ID {
			x.HuellasNuevas = append(x.HuellasNuevas, h)
		} else if anterior == 0 && h.CalculadaEn.Before(x.SolicitadaEn) {
			anterior = h.Cierre
		}
	}
	for _, h := range hs {
		if h.Cierre == anterior {
			x.HuellasAnteriores = append(x.HuellasAnteriores, h)
		}
	}
}

func enmascararClave(clave string) string {
	doc, resto, ok := strings.Cut(clave, "|")
	if !ok {
		return padron.Enmascarar(clave)
	}
	return padron.Enmascarar(doc) + "|" + resto
}

// EnmascararInforme oculta el número de documento en las claves y valores del padrón.
func EnmascararInforme(inf *Informe) {
	for i := range inf.Cambios {
		c := &inf.Cambios[i]
		if c.Elemento != proceso.ElementoPadron {
			continue
		}
		c.Clave = enmascararClave(c.Clave)
		for _, v := range []map[string]string{c.ValorAnterior, c.ValorNuevo} {
			if d, ok := v["numero_documento"]; ok {
				v["numero_documento"] = padron.Enmascarar(d)
			}
		}
	}
	for i := range inf.Faltantes {
		if inf.Faltantes[i].Elemento == proceso.ElementoPadron {
			inf.Faltantes[i].Clave = enmascararClave(inf.Faltantes[i].Clave)
		}
	}
}
