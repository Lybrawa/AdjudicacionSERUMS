// Package padron contiene las entidades y reglas puras del padrón de postulantes habilitados
// (anillo de entidades, ADR 0001): la validación de las filas, la versión con su doble carga y las
// reglas para aprobarla o rechazarla. Los casos de uso están en padron/casosdeuso y el SQL en
// padron/postgres.
package padron

import (
	"strings"
	"time"

	"serums/backend/internal/proceso"
)

// Acciones de auditoría del padrón.
const (
	AccionCargar   = "PADRON_CARGAR"
	AccionAprobar  = "PADRON_APROBAR"
	AccionRechazar = "PADRON_RECHAZAR"
)

// Estados de una versión del padrón.
const (
	EsperandoSegundaCarga = "ESPERANDO_SEGUNDA_CARGA"
	PendienteAprobacion   = "PENDIENTE_APROBACION"
	Aprobado              = "APROBADO"
	NoAprobado            = "NO_APROBADO"
	Reemplazado           = "REEMPLAZADO"
)

// Totales del padrón: total y desglose por profesión (FR-023).
type Totales struct {
	Total        int            `json:"total"`
	PorProfesion map[string]int `json:"por_profesion"`
}

// TotalesDe calcula los totales de registros ya validados.
func TotalesDe(ps []Postulante) Totales {
	t := Totales{PorProfesion: map[string]int{}}
	for _, p := range ps {
		t.Total++
		t.PorProfesion[p.Profesion]++
	}
	return t
}

// Version es una versión del padrón (esquema PadronVersion, sin las fichas de sus cargas).
type Version struct {
	ID            string     `json:"id"`
	ProcesoID     string     `json:"-"`
	Numero        int        `json:"numero"`
	Estado        string     `json:"estado"`
	Origen        string     `json:"origen"`
	CargaAID      string     `json:"-"`
	CargaBID      *string    `json:"-"`
	Coinciden     *bool      `json:"coinciden"`
	Diferencias   int        `json:"diferencias"`
	DecididoPor   *string    `json:"decidido_por"`
	DecididoEn    *time.Time `json:"decidido_en"`
	MotivoRechazo *string    `json:"motivo_rechazo"`
	Totales       Totales    `json:"totales"`
}

// Cargas devuelve los identificadores de las cargas A y, si la hay, B.
func (v *Version) Cargas() []string {
	if v.CargaBID == nil {
		return []string{v.CargaAID}
	}
	return []string{v.CargaAID, *v.CargaBID}
}

// ExigirDobleCarga aplica la doble carga sobre la versión en curso (nil si no hay): nada mientras
// hay una versión pendiente de aprobación (RN-053) y la segunda carga la hace otra persona (RN-025).
func ExigirDobleCarga(enCurso *Version, autorA, usuario string) error {
	if enCurso == nil {
		return nil
	}
	if enCurso.Estado == PendienteAprobacion {
		return proceso.Conflicto("PADRON_EN_REVISION",
			"El padrón espera la decisión del Aprobador; no se aceptan cargas nuevas hasta entonces")
	}
	if autorA == usuario {
		return proceso.Conflicto("MISMA_PERSONA_DOBLE_CARGA",
			"La segunda carga del padrón debe hacerla otro Administrador funcional")
	}
	return nil
}

// ExigirConfiguracion exige las profesiones admitidas y el rango de notas antes de cargar.
func ExigirConfiguracion(admitidas []string, notaMin, notaMax string) error {
	if len(admitidas) == 0 || notaMin == "" || notaMax == "" {
		return proceso.Conflicto("CONFIGURACION_INCOMPLETA",
			"Registre las profesiones admitidas y el rango de notas antes de cargar el padrón")
	}
	return nil
}

// HuellaDe es la huella de la forma canónica de los registros (R-17).
func HuellaDe(ps []Postulante) (string, error) {
	t, err := proceso.CanonicoPadron(Canonicos(ps))
	return proceso.Huella(t), err
}

// Coinciden indica si las dos cargas tienen la misma forma canónica (R-17).
func Coinciden(a, b []Postulante) (bool, error) {
	ha, err := HuellaDe(a)
	if err != nil {
		return false, err
	}
	hb, err := HuellaDe(b)
	return ha == hb, err
}

// ExigirPendiente exige que la versión espere la decisión del Aprobador.
func ExigirPendiente(v *Version, accion string) error {
	if v.Estado != PendienteAprobacion {
		detalle := "Solo se aprueba un padrón pendiente de aprobación; revise la versión vigente"
		if accion == AccionRechazar {
			detalle = "Solo se rechaza un padrón pendiente de aprobación"
		}
		return proceso.Conflicto("VERSION_NO_PENDIENTE", detalle)
	}
	return nil
}

// ExigirAprobable exige que quien aprueba no haya hecho ninguna de las cargas (RN-056) y que las
// dos cargas coincidan (RN-027).
func ExigirAprobable(v *Version, cargasDelAprobador int) error {
	if cargasDelAprobador > 0 {
		return proceso.Prohibido("AUTOR_NO_PUEDE_APROBAR", "Quien hizo una de las cargas del padrón no puede aprobarlo")
	}
	if v.Coinciden == nil || !*v.Coinciden {
		return proceso.Conflicto("CARGAS_NO_COINCIDEN",
			"Las dos cargas del padrón no coinciden; revise la comparación y rechácelo")
	}
	return nil
}

// MotivoRechazo limpia el motivo y exige al menos 5 caracteres (RN-028).
func MotivoRechazo(motivo string) (string, error) {
	motivo = strings.TrimSpace(motivo)
	if len([]rune(motivo)) < 5 {
		return "", proceso.Invalido("DATOS_INVALIDOS", "El motivo del rechazo es obligatorio (al menos 5 caracteres)")
	}
	return motivo, nil
}

// Diferencia es un registro distinto entre las dos cargas (esquema DiferenciaPadron).
type Diferencia struct {
	NumeroDocumento string            `json:"numero_documento"`
	Profesion       string            `json:"profesion"`
	Tipo            string            `json:"tipo"`
	Campos          []string          `json:"campos"`
	ValoresA        map[string]string `json:"valores_a,omitempty"`
	ValoresB        map[string]string `json:"valores_b,omitempty"`
}

// Enmascarar deja visibles solo los 3 últimos caracteres del documento.
func Enmascarar(doc string) string {
	if len(doc) <= 3 {
		return strings.Repeat("*", len(doc))
	}
	return strings.Repeat("*", len(doc)-3) + doc[len(doc)-3:]
}
