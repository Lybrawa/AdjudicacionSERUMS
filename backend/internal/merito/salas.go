package merito

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"serums/backend/internal/proceso"
)

// SalaEntrada define una sala de adjudicación propuesta por el Administrador funcional (FR-009).
type SalaEntrada struct {
	ID               string    `json:"id,omitempty"`
	Profesion        string    `json:"profesion"`
	Nombre           string    `json:"nombre"`
	PuestoDesde      int       `json:"puestoDesde"`
	PuestoHasta      int       `json:"puestoHasta"`
	Inicio           time.Time `json:"inicio"`
	Fin              time.Time `json:"fin"`
	ConductorUsuario string    `json:"conductorUsuario"`
	TotalTurnos      int       `json:"totalTurnos,omitempty"`
}

// ValidarProgramaSalas comprueba todas las invariantes de FR-009 y FR-010 antes de guardar o aprobar:
//   - Cobertura exacta del 100 % de aptos de cada profesión con total > 0 (sin vacíos ni solapamientos).
//   - No exigir salas para profesiones con 0 aptos y rechazar salas en profesiones sin aptos.
//   - Horarios válidos dentro de [ventanaInicio, ventanaFin] del cronograma oficial.
//   - Conductor habilitado, sin choque de horario entre salas y sin conflicto de interés (postulante de esa profesión).
func ValidarProgramaSalas(
	salas []SalaEntrada,
	totalesPorProfesion map[string]int,
	ventanaInicio, ventanaFin time.Time,
	conductoresHabilitados map[string]bool,
	conflictosConductor map[string]map[string]bool,
) error {
	porProfesion := make(map[string][]SalaEntrada)
	porConductor := make(map[string][]SalaEntrada)

	for i, s := range salas {
		prof := strings.TrimSpace(s.Profesion)
		if prof == "" || strings.TrimSpace(s.Nombre) == "" {
			return proceso.Invalido("SALA_INVALIDA", fmt.Sprintf("la sala #%d requiere profesión y nombre", i+1))
		}
		total, existe := totalesPorProfesion[prof]
		if !existe || total == 0 {
			return proceso.Invalido("PROFESION_SIN_APTOS", fmt.Sprintf("la profesión %s no tiene postulantes aptos para programar", prof))
		}
		if s.PuestoDesde < 1 || s.PuestoHasta < s.PuestoDesde || s.PuestoHasta > total {
			return proceso.Invalido("RANGO_INVALIDO", fmt.Sprintf("rango de puestos [%d, %d] fuera de [1, %d] en %s", s.PuestoDesde, s.PuestoHasta, total, prof))
		}
		if !s.Fin.After(s.Inicio) {
			return proceso.Invalido("HORARIO_INVALIDO", fmt.Sprintf("la sala %q debe tener fin posterior al inicio", s.Nombre))
		}
		if !ventanaInicio.IsZero() && (s.Inicio.Before(ventanaInicio) || s.Fin.After(ventanaFin)) {
			return proceso.Invalido("FUERA_CRONOGRAMA", fmt.Sprintf("la sala %q está fuera del periodo oficial de adjudicación", s.Nombre))
		}
		cond := strings.TrimSpace(s.ConductorUsuario)
		if !conductoresHabilitados[cond] {
			return proceso.Invalido("CONDUCTOR_NO_HABILITADO", fmt.Sprintf("el conductor %q no está habilitado", cond))
		}
		if conflictosConductor[cond][prof] {
			return proceso.Invalido("CONFLICTO_INTERES", fmt.Sprintf("el conductor %q figura como postulante de %s en este proceso", cond, prof))
		}
		porProfesion[prof] = append(porProfesion[prof], s)
		porConductor[cond] = append(porConductor[cond], s)
	}

	// Verificar cobertura 100 % sin vacíos ni solapamientos en cada profesión con aptos > 0
	profesiones := make([]string, 0, len(totalesPorProfesion))
	for p, total := range totalesPorProfesion {
		if total > 0 {
			profesiones = append(profesiones, p)
		}
	}
	sort.Strings(profesiones)

	for _, prof := range profesiones {
		total := totalesPorProfesion[prof]
		lista := porProfesion[prof]
		if len(lista) == 0 {
			return proceso.Invalido("COBERTURA_INCOMPLETA", fmt.Sprintf("faltan programar salas para %s (%d aptos)", prof, total))
		}
		sort.Slice(lista, func(i, j int) bool {
			if lista[i].PuestoDesde != lista[j].PuestoDesde {
				return lista[i].PuestoDesde < lista[j].PuestoDesde
			}
			return lista[i].PuestoHasta < lista[j].PuestoHasta
		})
		esperado := 1
		for _, s := range lista {
			if s.PuestoDesde > esperado {
				return proceso.Invalido("PUESTOS_FALTANTES", fmt.Sprintf("en %s faltan los puestos %d a %d", prof, esperado, s.PuestoDesde-1))
			}
			if s.PuestoDesde < esperado {
				return proceso.Invalido("PUESTOS_SOLAPADOS", fmt.Sprintf("en %s se solapa el puesto %d en la sala %q", prof, s.PuestoDesde, s.Nombre))
			}
			esperado = s.PuestoHasta + 1
		}
		if esperado != total+1 {
			return proceso.Invalido("PUESTOS_FALTANTES", fmt.Sprintf("en %s faltan los puestos %d a %d", prof, esperado, total))
		}
	}

	// Verificar que ningún conductor tenga dos salas con horarios superpuestos [Inicio, Fin)
	for cond, lista := range porConductor {
		sort.Slice(lista, func(i, j int) bool {
			return lista[i].Inicio.Before(lista[j].Inicio)
		})
		for i := 1; i < len(lista); i++ {
			if lista[i].Inicio.Before(lista[i-1].Fin) {
				return proceso.Invalido("CHOQUE_CONDUCTOR", fmt.Sprintf("el conductor %q tiene horarios superpuestos entre %q y %q", cond, lista[i-1].Nombre, lista[i].Nombre))
			}
		}
	}
	return nil
}
