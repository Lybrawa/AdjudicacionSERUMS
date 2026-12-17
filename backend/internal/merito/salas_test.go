package merito

import (
	"testing"
	"time"
)

func TestValidarProgramaSalas(t *testing.T) {
	ventanaInicio := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	ventanaFin := time.Date(2026, 10, 5, 18, 0, 0, 0, time.UTC)
	totales := map[string]int{"MEDICINA": 10, "ENFERMERIA": 0}
	habilitados := map[string]bool{"conductor1": true, "conductor2": true}
	conflictos := map[string]map[string]bool{
		"conductor2": {"MEDICINA": true}, // conductor2 postula en MEDICINA
	}

	salasValidas := []SalaEntrada{
		{Profesion: "MEDICINA", Nombre: "Medicina Sala 1", PuestoDesde: 1, PuestoHasta: 5, Inicio: ventanaInicio, Fin: ventanaInicio.Add(2 * time.Hour), ConductorUsuario: "conductor1"},
		{Profesion: "MEDICINA", Nombre: "Medicina Sala 2", PuestoDesde: 6, PuestoHasta: 10, Inicio: ventanaInicio.Add(3 * time.Hour), Fin: ventanaInicio.Add(5 * time.Hour), ConductorUsuario: "conductor1"},
	}
	if err := ValidarProgramaSalas(salasValidas, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err != nil {
		t.Fatalf("programa válido rechazado: %v", err)
	}

	// 1. Hueco de puestos (falta 6)
	conHueco := []SalaEntrada{
		salasValidas[0],
		{Profesion: "MEDICINA", Nombre: "Sala 2", PuestoDesde: 7, PuestoHasta: 10, Inicio: ventanaInicio.Add(3 * time.Hour), Fin: ventanaInicio.Add(5 * time.Hour), ConductorUsuario: "conductor1"},
	}
	if err := ValidarProgramaSalas(conHueco, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err == nil {
		t.Fatal("esperaba error por hueco de puestos")
	}

	// 2. Solapamiento de puestos (5 repetido)
	conSolape := []SalaEntrada{
		salasValidas[0],
		{Profesion: "MEDICINA", Nombre: "Sala 2", PuestoDesde: 5, PuestoHasta: 10, Inicio: ventanaInicio.Add(3 * time.Hour), Fin: ventanaInicio.Add(5 * time.Hour), ConductorUsuario: "conductor1"},
	}
	if err := ValidarProgramaSalas(conSolape, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err == nil {
		t.Fatal("esperaba error por solapamiento de puestos")
	}

	// 3. Choque de horario del mismo conductor
	conChoque := []SalaEntrada{
		salasValidas[0],
		{Profesion: "MEDICINA", Nombre: "Sala 2", PuestoDesde: 6, PuestoHasta: 10, Inicio: ventanaInicio.Add(1 * time.Hour), Fin: ventanaInicio.Add(3 * time.Hour), ConductorUsuario: "conductor1"},
	}
	if err := ValidarProgramaSalas(conChoque, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err == nil {
		t.Fatal("esperaba error por choque de horario de conductor")
	}

	// 4. Conflicto de interés (conductor2 postula en MEDICINA)
	conConflicto := []SalaEntrada{
		salasValidas[0],
		{Profesion: "MEDICINA", Nombre: "Sala 2", PuestoDesde: 6, PuestoHasta: 10, Inicio: ventanaInicio.Add(3 * time.Hour), Fin: ventanaInicio.Add(5 * time.Hour), ConductorUsuario: "conductor2"},
	}
	if err := ValidarProgramaSalas(conConflicto, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err == nil {
		t.Fatal("esperaba error por conflicto de interés del conductor")
	}

	// 5. Fuera de ventana del cronograma
	fueraPlazo := []SalaEntrada{
		salasValidas[0],
		{Profesion: "MEDICINA", Nombre: "Sala 2", PuestoDesde: 6, PuestoHasta: 10, Inicio: ventanaFin.Add(1 * time.Hour), Fin: ventanaFin.Add(2 * time.Hour), ConductorUsuario: "conductor1"},
	}
	if err := ValidarProgramaSalas(fueraPlazo, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err == nil {
		t.Fatal("esperaba error por fecha fuera del cronograma")
	}

	// 6. Profesión o nombre vacío, profesión sin aptos, rango inválido, horario invertido, conductor no habilitado, cobertura incompleta
	casosErr := [][]SalaEntrada{
		{{Profesion: "", Nombre: "X", PuestoDesde: 1, PuestoHasta: 10, Inicio: ventanaInicio, Fin: ventanaInicio.Add(time.Hour), ConductorUsuario: "conductor1"}},
		{{Profesion: "ENFERMERIA", Nombre: "Vacía", PuestoDesde: 1, PuestoHasta: 1, Inicio: ventanaInicio, Fin: ventanaInicio.Add(time.Hour), ConductorUsuario: "conductor1"}},
		{{Profesion: "MEDICINA", Nombre: "Rango", PuestoDesde: 1, PuestoHasta: 11, Inicio: ventanaInicio, Fin: ventanaInicio.Add(time.Hour), ConductorUsuario: "conductor1"}},
		{{Profesion: "MEDICINA", Nombre: "Invertido", PuestoDesde: 1, PuestoHasta: 10, Inicio: ventanaInicio.Add(time.Hour), Fin: ventanaInicio, ConductorUsuario: "conductor1"}},
		{{Profesion: "MEDICINA", Nombre: "SinCond", PuestoDesde: 1, PuestoHasta: 10, Inicio: ventanaInicio, Fin: ventanaInicio.Add(time.Hour), ConductorUsuario: "desconocido"}},
		{},
		{{Profesion: "MEDICINA", Nombre: "IncompletaFin", PuestoDesde: 1, PuestoHasta: 8, Inicio: ventanaInicio, Fin: ventanaInicio.Add(time.Hour), ConductorUsuario: "conductor1"}},
	}
	for i, c := range casosErr {
		if err := ValidarProgramaSalas(c, totales, ventanaInicio, ventanaFin, habilitados, conflictos); err == nil {
			t.Fatalf("caso borde #%d debía fallar", i+1)
		}
	}
}
