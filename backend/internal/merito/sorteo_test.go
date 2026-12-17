package merito

import "testing"

func TestSorteoDeterministaYVerificable(t *testing.T) {
	participantes := []ParticipanteSorteo{
		{ExpedienteID: "exp-3", DocumentoEnmascarado: "33****33", NombreCompleto: "TERCERO"},
		{ExpedienteID: "exp-1", DocumentoEnmascarado: "11****11", NombreCompleto: "PRIMERO"},
		{ExpedienteID: "exp-2", DocumentoEnmascarado: "22****22", NombreCompleto: "SEGUNDO"},
	}
	acta1, err := EjecutarSorteo("proc-1", FaseRemunerada, "ENFERMERIA", "GRP-1", "ACTA-DIGEP-2026-II", 5, participantes)
	if err != nil {
		t.Fatal(err)
	}
	acta2, err := EjecutarSorteo("proc-1", FaseRemunerada, "ENFERMERIA", "GRP-1", "ACTA-DIGEP-2026-II", 5, participantes)
	if err != nil {
		t.Fatal(err)
	}
	if acta1.HuellaActa != acta2.HuellaActa || len(acta1.Resultado) != 3 {
		t.Fatalf("el sorteo debe ser 100%% determinista: %+v vs %+v", acta1, acta2)
	}
	if acta1.Resultado[0].PuestoFinal != 5 || acta1.Resultado[1].PuestoFinal != 6 || acta1.Resultado[2].PuestoFinal != 7 {
		t.Fatalf("puestos finales deben iniciar en 5: %+v", acta1.Resultado)
	}
	ver, err := VerificarActaSorteo("proc-1", FaseRemunerada, acta1)
	if err != nil || !ver.Valido {
		t.Fatalf("verificación válida falló: ver=%+v err=%v", ver, err)
	}
	// Alterar un puesto debe invalidar la verificación
	alterada := acta1
	alterada.HuellaActa = "0000000000000000000000000000000000000000000000000000000000000000"
	verBad, err := VerificarActaSorteo("proc-1", FaseRemunerada, alterada)
	if err != nil || verBad.Valido {
		t.Fatalf("un acta alterada debe dar valido=false: %+v", verBad)
	}
	// Semilla muy corta debe fallar
	if _, err := EjecutarSorteo("proc-1", FaseRemunerada, "ENFERMERIA", "GRP-1", "ab", 1, participantes); err == nil {
		t.Fatal("esperaba error por semilla corta")
	}
	// Menos de 2 participantes debe fallar
	if _, err := EjecutarSorteo("proc-1", FaseRemunerada, "ENFERMERIA", "GRP-1", "SEMILLA-OK", 1, participantes[:1]); err == nil {
		t.Fatal("esperaba error con menos de 2 participantes")
	}
}
