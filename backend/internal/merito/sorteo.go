package merito

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"serums/backend/internal/proceso"
)

const AlgoritmoSorteoV1 = "SHA256-SERUMS-V1"

// ParticipanteSorteo identifica de forma enmascarada a cada postulante del grupo empatado.
type ParticipanteSorteo struct {
	ExpedienteID         string `json:"expedienteId"`
	DocumentoEnmascarado string `json:"documentoEnmascarado"`
	NombreCompleto       string `json:"nombreCompleto"`
}

// ResultadoParticipanteSorteo contiene la clave hash determinista y el puesto final asignado.
type ResultadoParticipanteSorteo struct {
	ExpedienteID         string `json:"expedienteId"`
	DocumentoEnmascarado string `json:"documentoEnmascarado"`
	NombreCompleto       string `json:"nombreCompleto"`
	ClaveHash            string `json:"claveHash"`
	OrdenGrupo           int    `json:"ordenGrupo"`
	PuestoFinal          int    `json:"puestoFinal"`
}

// ActaSorteo encapsula la evidencia determinista e inmutable de un sorteo verificable (FR-006).
type ActaSorteo struct {
	ID             string                        `json:"id,omitempty"`
	Profesion      string                        `json:"profesion"`
	GrupoClave     string                        `json:"grupoClave"`
	SemillaPublica string                        `json:"semillaPublica"`
	Algoritmo      string                        `json:"algoritmo"`
	Participantes  []ParticipanteSorteo          `json:"participantes"`
	Resultado      []ResultadoParticipanteSorteo `json:"resultado"`
	HuellaActa     string                        `json:"huellaActa"`
	EjecutadoPor   string                        `json:"ejecutadoPor,omitempty"`
}

// VerificacionSorteo es la respuesta del verificador independiente de actas.
type VerificacionSorteo struct {
	ActaID          string `json:"actaId"`
	Valido          bool   `json:"valido"`
	HuellaEsperada  string `json:"huellaEsperada"`
	HuellaCalculada string `json:"huellaCalculada"`
	Algoritmo       string `json:"algoritmo"`
}

type cuerpoCanonicoActa struct {
	ProcesoID      string                        `json:"procesoId"`
	Fase           Fase                          `json:"fase"`
	Profesion      string                        `json:"profesion"`
	GrupoClave     string                        `json:"grupoClave"`
	SemillaPublica string                        `json:"semillaPublica"`
	Algoritmo      string                        `json:"algoritmo"`
	Participantes  []ParticipanteSorteo          `json:"participantes"`
	Resultado      []ResultadoParticipanteSorteo `json:"resultado"`
}

func claveSorteo(procesoID string, fase Fase, profesion, grupoClave, semilla, expedienteID string) string {
	entrada := fmt.Sprintf("SERUMS-SORTEO-V1|%s|%s|%s|%s|%s|%s",
		procesoID, fase, profesion, grupoClave, semilla, expedienteID)
	sum := sha256.Sum256([]byte(entrada))
	return hex.EncodeToString(sum[:])
}

// EjecutarSorteo deriva el orden de desempate únicamente a partir de la semilla pública y los
// participantes del grupo empatado, devolviendo un acta determinista y reproducible.
func EjecutarSorteo(procesoID string, fase Fase, profesion, grupoClave, semillaPublica string, puestoInicial int, participantes []ParticipanteSorteo) (ActaSorteo, error) {
	semilla := strings.TrimSpace(semillaPublica)
	if len(semilla) < 4 {
		return ActaSorteo{}, proceso.Invalido("SEMILLA_INVALIDA", "la semilla pública debe tener al menos 4 caracteres")
	}
	if len(participantes) < 2 {
		return ActaSorteo{}, proceso.Invalido("GRUPO_INVALIDO", "un sorteo requiere al menos 2 participantes empatados")
	}
	if puestoInicial < 1 {
		return ActaSorteo{}, proceso.Invalido("PUESTO_INVALIDO", "el puesto inicial debe ser mayor o igual a 1")
	}

	ordenados := make([]ParticipanteSorteo, len(participantes))
	copy(ordenados, participantes)
	sort.Slice(ordenados, func(i, j int) bool {
		return ordenados[i].ExpedienteID < ordenados[j].ExpedienteID
	})

	resultados := make([]ResultadoParticipanteSorteo, len(ordenados))
	for i, p := range ordenados {
		resultados[i] = ResultadoParticipanteSorteo{
			ExpedienteID:         p.ExpedienteID,
			DocumentoEnmascarado: p.DocumentoEnmascarado,
			NombreCompleto:       p.NombreCompleto,
			ClaveHash:            claveSorteo(procesoID, fase, profesion, grupoClave, semilla, p.ExpedienteID),
		}
	}
	sort.Slice(resultados, func(i, j int) bool {
		if resultados[i].ClaveHash != resultados[j].ClaveHash {
			return resultados[i].ClaveHash < resultados[j].ClaveHash
		}
		return resultados[i].ExpedienteID < resultados[j].ExpedienteID
	})
	for i := range resultados {
		resultados[i].OrdenGrupo = i + 1
		resultados[i].PuestoFinal = puestoInicial + i
	}

	huella, err := HuellaCanonica(cuerpoCanonicoActa{
		ProcesoID:      procesoID,
		Fase:           fase,
		Profesion:      profesion,
		GrupoClave:     grupoClave,
		SemillaPublica: semilla,
		Algoritmo:      AlgoritmoSorteoV1,
		Participantes:  ordenados,
		Resultado:      resultados,
	})
	if err != nil {
		return ActaSorteo{}, err
	}
	return ActaSorteo{
		Profesion:      profesion,
		GrupoClave:     grupoClave,
		SemillaPublica: semilla,
		Algoritmo:      AlgoritmoSorteoV1,
		Participantes:  ordenados,
		Resultado:      resultados,
		HuellaActa:     huella,
	}, nil
}

// VerificarActaSorteo recalcula independientemente el sorteo desde la semilla y los participantes
// registrados en el acta y comprueba coincidencia exacta de huella y orden.
func VerificarActaSorteo(procesoID string, fase Fase, acta ActaSorteo) (VerificacionSorteo, error) {
	if len(acta.Resultado) == 0 {
		return VerificacionSorteo{ActaID: acta.ID, Valido: false, HuellaEsperada: acta.HuellaActa, Algoritmo: acta.Algoritmo}, nil
	}
	puestoInicial := acta.Resultado[0].PuestoFinal
	recalculada, err := EjecutarSorteo(procesoID, fase, acta.Profesion, acta.GrupoClave, acta.SemillaPublica, puestoInicial, acta.Participantes)
	if err != nil {
		return VerificacionSorteo{}, err
	}
	valido := recalculada.HuellaActa == acta.HuellaActa && len(recalculada.Resultado) == len(acta.Resultado)
	if valido {
		for i := range recalculada.Resultado {
			if recalculada.Resultado[i] != acta.Resultado[i] {
				valido = false
				break
			}
		}
	}
	return VerificacionSorteo{
		ActaID:          acta.ID,
		Valido:          valido,
		HuellaEsperada:  acta.HuellaActa,
		HuellaCalculada: recalculada.HuellaActa,
		Algoritmo:       AlgoritmoSorteoV1,
	}, nil
}
