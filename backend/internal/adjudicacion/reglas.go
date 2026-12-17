// Package adjudicacion implementa el dominio puro de la Spec 005: reglas de sala en vivo,
// bitácora encadenada por hash SHA-256 y hub SSE en memoria.
package adjudicacion

import (
	"strings"
	"time"

	"serums/backend/internal/proceso"
)

const RotuloFirmaNoCualificada = "FIRMA NO CUALIFICADA — PROTOTIPO ACADÉMICO SERUMS"

// ReglasSala agrupa los parámetros versionados del proceso aplicables a la adjudicación (RNF-13).
type ReglasSala struct {
	NumeroLlamados      int
	IntentosPorTurno    int
	TiempoTurnoSegundos int
}

// ReglasPorDefecto devuelve los parámetros del Instructivo 2026-II (2 llamados, 3 intentos, 30 s).
func ReglasPorDefecto() ReglasSala {
	return ReglasSala{NumeroLlamados: 2, IntentosPorTurno: 3, TiempoTurnoSegundos: 30}
}

// EsInstitucionFfaaPnp identifica las sanidades de las FF.AA. y la PNP (Instructivo 10.1.8).
func EsInstitucionFfaaPnp(id, nombre, tipo string) bool {
	texto := strings.ToUpper(id + " " + nombre + " " + tipo)
	for _, clave := range []string{"FFAA", "FF.AA", "PNP", "POLICIA", "EJERCITO", "MARINA", "FUERZA AEREA", "FAP", "EP", "MGP", "SANIDAD"} {
		if strings.Contains(texto, clave) {
			return true
		}
	}
	return false
}

// ValidarEleccionPlaza verifica las reglas puras antes de descontar el cupo (FR-004, FR-005).
func ValidarEleccionPlaza(
	estadoSala string,
	turnoEstado string,
	ahora, venceEn time.Time,
	intentos, maxIntentos int,
	nacioEnExtranjero, esFfaaPnp bool,
	modo, motivoContingencia string,
) error {
	if estadoSala != "ABIERTA" {
		return proceso.Conflicto("SALA_NO_ABIERTA", "La sala debe estar abierta para adjudicar")
	}
	if turnoEstado != "EN_CURSO" {
		return proceso.Conflicto("TURNO_NO_ACTIVO", "El turno no está activo en este momento")
	}
	if !venceEn.IsZero() && ahora.After(venceEn) {
		return proceso.Conflicto("PLAZO_VENCIDO", "El tiempo del turno venció en el reloj oficial del servidor")
	}
	if intentos >= maxIntentos {
		return proceso.Conflicto("INTENTOS_AGOTADOS", "Se agotó el número máximo de intentos del turno")
	}
	if nacioEnExtranjero && esFfaaPnp {
		return proceso.Prohibido("RESTRICCION_FFAA_PNP", "Conforme al Instructivo 10.1.8, los nacidos en el extranjero no pueden adjudicar plazas de las FF.AA. o PNP")
	}
	if modo == "CONTINGENCIA" && len(strings.TrimSpace(motivoContingencia)) < 5 {
		return proceso.Invalido("MOTIVO_REQUERIDO", "El registro por contingencia requiere un motivo de al menos 5 caracteres")
	}
	return nil
}

// ValidarDeclararAusente comprueba que se hayan agotado los llamados configurados (FR-003).
func ValidarDeclararAusente(estadoSala, turnoEstado string, llamados, maxLlamados int) error {
	if estadoSala != "ABIERTA" {
		return proceso.Conflicto("SALA_NO_ABIERTA", "La sala debe estar abierta")
	}
	if turnoEstado != "EN_CURSO" {
		return proceso.Conflicto("TURNO_NO_ACTIVO", "No hay un turno en curso para declarar ausente")
	}
	if llamados < maxLlamados {
		return proceso.Conflicto("LLAMADOS_PENDIENTES", "Debe completar los llamados reglamentarios antes de declarar ausente")
	}
	return nil
}

// ProcesosInhabilitacion devuelve los procesos de impedimento según Instructivo 13.4.
func ProcesosInhabilitacion(tipo string) (int, error) {
	switch tipo {
	case "ABANDONO":
		return 3, nil
	case "RENUNCIA_INJUSTIFICADA":
		return 2, nil
	default:
		return 0, proceso.Invalido("TIPO_INCIDENCIA_INVALIDO", "El tipo debe ser ABANDONO o RENUNCIA_INJUSTIFICADA")
	}
}
