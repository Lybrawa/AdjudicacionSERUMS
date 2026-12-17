package adjudicacion

import (
	"testing"
	"time"
)

func TestReglasSalaYRestricciones(t *testing.T) {
	def := ReglasPorDefecto()
	if def.NumeroLlamados != 2 || def.IntentosPorTurno != 3 || def.TiempoTurnoSegundos != 30 {
		t.Fatalf("reglas por defecto inesperadas: %+v", def)
	}
	if !EsInstitucionFfaaPnp("SANIDAD-PNP", "Sanidad PNP", "PNP") || !EsInstitucionFfaaPnp("FAP", "Fuerza Aerea", "FFAA") {
		t.Fatal("debe detectar FF.AA. y PNP")
	}
	if EsInstitucionFfaaPnp("MINSA-01", "DIRESA Ayacucho", "MINSA") {
		t.Fatal("MINSA no es FF.AA./PNP")
	}

	ahora := time.Date(2026, 10, 1, 14, 0, 0, 0, time.UTC)
	vence := ahora.Add(30 * time.Second)

	if err := ValidarEleccionPlaza("ABIERTA", "EN_CURSO", ahora, vence, 0, 3, false, true, "AUTONOMO", ""); err != nil {
		t.Fatalf("elección válida rechazada: %v", err)
	}
	if err := ValidarEleccionPlaza("PAUSADA", "EN_CURSO", ahora, vence, 0, 3, false, false, "AUTONOMO", ""); err == nil {
		t.Fatal("esperaba error si la sala está pausada")
	}
	if err := ValidarEleccionPlaza("ABIERTA", "PENDIENTE", ahora, vence, 0, 3, false, false, "AUTONOMO", ""); err == nil {
		t.Fatal("esperaba error si el turno no está en curso")
	}
	if err := ValidarEleccionPlaza("ABIERTA", "EN_CURSO", vence.Add(time.Second), vence, 0, 3, false, false, "AUTONOMO", ""); err == nil {
		t.Fatal("esperaba error por plazo vencido")
	}
	if err := ValidarEleccionPlaza("ABIERTA", "EN_CURSO", ahora, vence, 3, 3, false, false, "AUTONOMO", ""); err == nil {
		t.Fatal("esperaba error por intentos agotados")
	}
	if err := ValidarEleccionPlaza("ABIERTA", "EN_CURSO", ahora, vence, 0, 3, true, true, "AUTONOMO", ""); err == nil {
		t.Fatal("esperaba bloqueo FF.AA./PNP para nacido en extranjero")
	}
	if err := ValidarEleccionPlaza("ABIERTA", "EN_CURSO", ahora, vence, 0, 3, false, false, "CONTINGENCIA", "abc"); err == nil {
		t.Fatal("esperaba error por motivo de contingencia corto")
	}
	if err := ValidarEleccionPlaza("ABIERTA", "EN_CURSO", ahora, vence, 0, 3, false, false, "CONTINGENCIA", "Corte de red del postulante"); err != nil {
		t.Fatalf("contingencia válida rechazada: %v", err)
	}

	if err := ValidarDeclararAusente("PAUSADA", "EN_CURSO", 2, 2); err == nil {
		t.Fatal("esperaba error sala pausada")
	}
	if err := ValidarDeclararAusente("ABIERTA", "PENDIENTE", 2, 2); err == nil {
		t.Fatal("esperaba error turno inactivo")
	}
	if err := ValidarDeclararAusente("ABIERTA", "EN_CURSO", 1, 2); err == nil {
		t.Fatal("esperaba error con llamados pendientes")
	}
	if err := ValidarDeclararAusente("ABIERTA", "EN_CURSO", 2, 2); err != nil {
		t.Fatalf("ausente válido rechazado: %v", err)
	}

	if n, err := ProcesosInhabilitacion("ABANDONO"); err != nil || n != 3 {
		t.Fatalf("ABANDONO debe ser 3 procesos: n=%d err=%v", n, err)
	}
	if n, err := ProcesosInhabilitacion("RENUNCIA_INJUSTIFICADA"); err != nil || n != 2 {
		t.Fatalf("RENUNCIA_INJUSTIFICADA debe ser 2 procesos: n=%d err=%v", n, err)
	}
	if _, err := ProcesosInhabilitacion("OTRA"); err == nil {
		t.Fatal("esperaba error para tipo inválido")
	}
}
