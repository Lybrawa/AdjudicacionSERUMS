package merito

import (
	"testing"
	"time"
)

func TestCalcularPuntajeTruncadoExacto(t *testing.T) {
	// Caso clásico IEEE-754: 15.40 * 0.3 + 14.20 * 0.7 = 4.62 + 9.94 = 14.5600 exacto.
	reglas := ReglasMerito{
		PesoEvaluacion:        "0.7",
		PesoPromedioPonderado: "0.3",
		DecimalesPuntaje:      4,
		CriterioDesempate:     []string{"fecha_inscripcion"},
	}
	got, err := CalcularPuntajeFinal("14.20", "15.40", "0", reglas)
	if err != nil {
		t.Fatal(err)
	}
	if got != "14.5600" {
		t.Fatalf("esperaba 14.5600 exacto, obtuve %s", got)
	}

	// Truncamiento sin redondeo: 15.33339 * 0.3 + 16.77779 * 0.7 = 4.600017 + 11.744453 = 16.34447 -> truncado 16.3444
	got2, err := CalcularPuntajeFinal("16.77779", "15.33339", "0", reglas)
	if err != nil {
		t.Fatal(err)
	}
	if got2 != "16.3444" {
		t.Fatalf("debe truncar sin redondear a 16.3444, obtuve %s", got2)
	}

	// Con bonificación porcentual configurada (si un proceso futuro la habilita)
	got3, err := CalcularPuntajeFinal("10.0000", "10.0000", "1.5000", reglas)
	if err != nil {
		t.Fatal(err)
	}
	if got3 != "11.5000" {
		t.Fatalf("esperaba 11.5000 con bonificación, obtuve %s", got3)
	}

	if _, err := CalcularPuntajeFinal("no-numero", "15.0", "0", reglas); err == nil {
		t.Fatal("esperaba error ante nota inválida")
	}
	if _, err := CalcularPuntajeFinal("", "15.0", "0", reglas); err == nil {
		t.Fatal("esperaba error ante nota vacía")
	}
	if _, err := CalcularPuntajeFinal("15.0", "bad", "0", reglas); err == nil {
		t.Fatal("esperaba error ante ppp inválido")
	}
	if _, err := CalcularPuntajeFinal("15.0", "15.0", "bad", reglas); err == nil {
		t.Fatal("esperaba error ante bonificación inválida")
	}
	if _, err := CalcularPuntajeFinal("15.0", "15.0", "", ReglasMerito{PesoEvaluacion: "bad", PesoPromedioPonderado: "0.3", DecimalesPuntaje: 4}); err == nil {
		t.Fatal("esperaba error ante peso_evaluacion inválido")
	}
	if _, err := CalcularPuntajeFinal("15.0", "15.0", "", ReglasMerito{PesoEvaluacion: "0.7", PesoPromedioPonderado: "bad", DecimalesPuntaje: 4}); err == nil {
		t.Fatal("esperaba error ante peso_promedio_ponderado inválido")
	}
	// 0 decimales y negativos
	if got0, err := CalcularPuntajeFinal("15.9", "15.9", "", ReglasMerito{PesoEvaluacion: "0.7", PesoPromedioPonderado: "0.3", DecimalesPuntaje: 0}); err != nil || got0 != "15" {
		t.Fatalf("esperaba 15 con 0 decimales, obtuve %q err=%v", got0, err)
	}
	if gotNeg, err := CalcularPuntajeFinal("-1.25", "-1.25", "", ReglasMerito{PesoEvaluacion: "0.7", PesoPromedioPonderado: "0.3", DecimalesPuntaje: 2}); err != nil || gotNeg != "-1.25" {
		t.Fatalf("esperaba -1.25, obtuve %q err=%v", gotNeg, err)
	}
	if _, err := CalcularOrdenMerito(nil, ReglasMerito{DecimalesPuntaje: 9}); err == nil {
		t.Fatal("esperaba error con decimales > 6")
	}
	// Criterios nota y ppp
	t0 := time.Date(2026, 9, 10, 14, 0, 0, 0, time.UTC)
	resCrit, err := CalcularOrdenMerito([]EntradaApto{
		{ExpedienteID: "a", Profesion: "MEDICINA", NumeroDocumento: "12345678", Nota: "14.0", PPP: "16.0", InscritoEn: t0},
		{ExpedienteID: "b", Profesion: "MEDICINA", NumeroDocumento: "87654321", Nota: "16.0", PPP: "14.0", InscritoEn: t0},
	}, ReglasMerito{PesoEvaluacion: "0.5", PesoPromedioPonderado: "0.5", DecimalesPuntaje: 4, CriterioDesempate: []string{"nota", "ppp", "otro"}})
	if err != nil || resCrit.Posiciones[0].ExpedienteID != "b" {
		t.Fatalf("desempate por nota falló: %+v err=%v", resCrit, err)
	}
}

func TestOrdenarYDetectarEmpates(t *testing.T) {
	t0 := time.Date(2026, 9, 10, 14, 0, 0, 0, time.UTC)
	t1 := t0.Add(5 * time.Second)
	reglas := ReglasMerito{
		PesoEvaluacion:        "0.7",
		PesoPromedioPonderado: "0.3",
		DecimalesPuntaje:      4,
		CriterioDesempate:     []string{"fecha_inscripcion"},
	}
	entradas := []EntradaApto{
		{ExpedienteID: "e3", Usuario: "u3", Profesion: "MEDICINA", TipoDocumento: "DNI", NumeroDocumento: "33333333", NombreCompleto: "TERCERO", Nota: "15.0000", PPP: "15.0000", InscritoEn: t1},
		{ExpedienteID: "e1", Usuario: "u1", Profesion: "MEDICINA", TipoDocumento: "DNI", NumeroDocumento: "11111111", NombreCompleto: "PRIMERO", Nota: "16.0000", PPP: "16.0000", InscritoEn: t1},
		{ExpedienteID: "e2", Usuario: "u2", Profesion: "MEDICINA", TipoDocumento: "DNI", NumeroDocumento: "22222222", NombreCompleto: "SEGUNDO", Nota: "15.0000", PPP: "15.0000", InscritoEn: t0},
		// Empate exacto en ENFERMERIA (mismo puntaje e idéntico instante)
		{ExpedienteID: "e5", Usuario: "u5", Profesion: "ENFERMERIA", TipoDocumento: "DNI", NumeroDocumento: "55555555", NombreCompleto: "EMPATADO B", Nota: "14.0000", PPP: "14.0000", InscritoEn: t0},
		{ExpedienteID: "e4", Usuario: "u4", Profesion: "ENFERMERIA", TipoDocumento: "DNI", NumeroDocumento: "44444444", NombreCompleto: "EMPATADO A", Nota: "14.0000", PPP: "14.0000", InscritoEn: t0},
	}
	res, err := CalcularOrdenMerito(entradas, reglas)
	if err != nil {
		t.Fatal(err)
	}
	if res.EmpatesPendientes != 1 {
		t.Fatalf("esperaba 1 grupo de empate pendiente, obtuve %d", res.EmpatesPendientes)
	}
	// Verificar orden en MEDICINA: e1 (16), e2 (15, t0), e3 (15, t1)
	var med []PosicionCalculada
	var enf []PosicionCalculada
	for _, p := range res.Posiciones {
		if p.Profesion == "MEDICINA" {
			med = append(med, p)
		} else {
			enf = append(enf, p)
		}
	}
	if len(med) != 3 || med[0].ExpedienteID != "e1" || med[1].ExpedienteID != "e2" || med[2].ExpedienteID != "e3" {
		t.Fatalf("orden inesperado en MEDICINA: %+v", med)
	}
	if med[0].EmpatePendiente || med[1].EmpatePendiente || med[2].EmpatePendiente {
		t.Fatal("MEDICINA no debe tener empates pendientes")
	}
	if med[0].DocumentoEnmascarado != "11****11" {
		t.Fatalf("documento no enmascarado: %q", med[0].DocumentoEnmascarado)
	}
	if len(enf) != 2 || !enf[0].EmpatePendiente || !enf[1].EmpatePendiente || enf[0].GrupoEmpate == "" || enf[0].GrupoEmpate != enf[1].GrupoEmpate {
		t.Fatalf("ENFERMERIA debe marcar grupo empatado: %+v", enf)
	}
}
