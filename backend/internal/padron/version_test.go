package padron

import (
	"testing"

	"serums/backend/internal/proceso"
)

func codigo(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	r, ok := proceso.ComoRechazo(err)
	if !ok {
		t.Fatalf("se esperaba un rechazo, llegó %v", err)
	}
	return r.Codigo
}

func TestReglasDeLaCarga(t *testing.T) {
	casos := []struct {
		v      *Version
		autorA string
		quiere string
	}{
		{nil, "", ""},
		{&Version{Estado: PendienteAprobacion}, "b", "PADRON_EN_REVISION"},
		{&Version{Estado: EsperandoSegundaCarga}, "a", "MISMA_PERSONA_DOBLE_CARGA"},
		{&Version{Estado: EsperandoSegundaCarga}, "b", ""},
	}
	for _, c := range casos {
		if got := codigo(t, ExigirDobleCarga(c.v, c.autorA, "a")); got != c.quiere {
			t.Errorf("doble carga %+v: %q, se esperaba %q", c.v, got, c.quiere)
		}
	}
	if c := codigo(t, ExigirConfiguracion(nil, "0", "20")); c != "CONFIGURACION_INCOMPLETA" {
		t.Errorf("sin profesiones: %q", c)
	}
	if c := codigo(t, ExigirConfiguracion([]string{"MEDICINA"}, "0", "")); c != "CONFIGURACION_INCOMPLETA" {
		t.Errorf("sin rango: %q", c)
	}
	if c := codigo(t, ExigirConfiguracion([]string{"MEDICINA"}, "0", "20")); c != "" {
		t.Errorf("completa: %q", c)
	}
}

func TestReglasDeLaDecision(t *testing.T) {
	if c := codigo(t, ExigirPendiente(&Version{Estado: Aprobado}, AccionAprobar)); c != "VERSION_NO_PENDIENTE" {
		t.Errorf("aprobar no pendiente: %q", c)
	}
	if c := codigo(t, ExigirPendiente(&Version{Estado: Aprobado}, AccionRechazar)); c != "VERSION_NO_PENDIENTE" {
		t.Errorf("rechazar no pendiente: %q", c)
	}
	if c := codigo(t, ExigirPendiente(&Version{Estado: PendienteAprobacion}, AccionAprobar)); c != "" {
		t.Errorf("pendiente: %q", c)
	}
	si, no := true, false
	if c := codigo(t, ExigirAprobable(&Version{Coinciden: &si}, 1)); c != "AUTOR_NO_PUEDE_APROBAR" {
		t.Errorf("autor: %q", c)
	}
	if c := codigo(t, ExigirAprobable(&Version{Coinciden: &no}, 0)); c != "CARGAS_NO_COINCIDEN" {
		t.Errorf("no coinciden: %q", c)
	}
	if c := codigo(t, ExigirAprobable(&Version{}, 0)); c != "CARGAS_NO_COINCIDEN" {
		t.Errorf("sin comparar: %q", c)
	}
	if c := codigo(t, ExigirAprobable(&Version{Coinciden: &si}, 0)); c != "" {
		t.Errorf("aprobable: %q", c)
	}
	if _, err := MotivoRechazo("  no "); codigo(t, err) != "DATOS_INVALIDOS" {
		t.Errorf("motivo corto: %v", err)
	}
	if m, err := MotivoRechazo("  Faltan registros  "); err != nil || m != "Faltan registros" {
		t.Errorf("motivo: %q %v", m, err)
	}
}

func TestVersionYTotales(t *testing.T) {
	b := "b"
	if got := (&Version{CargaAID: "a"}).Cargas(); len(got) != 1 || got[0] != "a" {
		t.Errorf("solo A: %v", got)
	}
	if got := (&Version{CargaAID: "a", CargaBID: &b}).Cargas(); len(got) != 2 || got[1] != "b" {
		t.Errorf("A y B: %v", got)
	}
	ps := []Postulante{{Profesion: "MEDICINA"}, {Profesion: "MEDICINA"}, {Profesion: "ENFERMERIA"}}
	tot := TotalesDe(ps)
	if tot.Total != 3 || tot.PorProfesion["MEDICINA"] != 2 || tot.PorProfesion["ENFERMERIA"] != 1 {
		t.Errorf("totales: %+v", tot)
	}
	if Enmascarar("90000001") != "*****001" || Enmascarar("12") != "**" {
		t.Error("enmascarar")
	}
}

func TestCoinciden(t *testing.T) {
	a := []Postulante{{TipoDocumento: "DNI", NumeroDocumento: "90000001", ApellidoPaterno: "QUISPE", Nombres: "ANA",
		Profesion: "MEDICINA", Nota: "14.2500"}}
	b := []Postulante{a[0]}
	b[0].FilaOrigen = 9 // la fila de origen no cuenta en la forma canónica
	if ok, err := Coinciden(a, b); err != nil || !ok {
		t.Errorf("iguales: %v %v", ok, err)
	}
	b[0].Nota = "15.0000"
	if ok, err := Coinciden(a, b); err != nil || ok {
		t.Errorf("distintas: %v %v", ok, err)
	}
}
