package acceso

import (
	"context"
	"testing"
)

func TestSesionEnElContexto(t *testing.T) {
	if SesionDe(context.Background()) != nil {
		t.Fatal("un contexto sin sesión no tiene sesión")
	}
	s := &Sesion{Usuario: "u", Roles: []string{RolAdministrador, RolAuditor}}
	if SesionDe(ConSesion(context.Background(), s)) != s {
		t.Fatal("la sesión debe recuperarse del contexto")
	}
	if s.RolesTexto() != RolAdministrador+","+RolAuditor || (&Sesion{}).RolesTexto() != "" {
		t.Fatal(s.RolesTexto())
	}
}

func TestAleatorio(t *testing.T) {
	a, b := Aleatorio(32), Aleatorio(32)
	if len(a) != 43 || a == b {
		t.Fatalf("se esperaban 256 bits distintos en base64 URL: %q %q", a, b)
	}
}

// RN-039, R-11
func TestPermisosYAlcance(t *testing.T) {
	if !Permite(AccionProcesoConsultar, []string{RolAuditor}) || Permite(AccionProcesoCrear, []string{RolAuditor}) {
		t.Fatal("el auditor consulta pero no crea procesos")
	}
	if Permite(Accion("NO_EXISTE"), []string{RolAdministrador}) {
		t.Fatal("una acción sin permisos declarados se niega")
	}
	if !AcotadoAInstitucion([]string{RolInstitucion}) || AcotadoAInstitucion([]string{RolInstitucion, RolAdministrador}) {
		t.Fatal("solo la institución ofertante sin otro rol se acota a su institución")
	}
	if !Permite(AccionMeritoCalcular, []string{RolAdministrador}) || Permite(AccionMeritoAprobar, []string{RolAdministrador}) {
		t.Fatal("el administrador calcula pero no aprueba el orden de mérito")
	}
	if !Permite(AccionMeritoPublicar, []string{RolComiteCentral}) || Permite(AccionMeritoPublicar, []string{RolAprobador}) {
		t.Fatal("solo el comité central publica el orden de mérito")
	}
	if !Permite(AccionMeritoConsultar, []string{RolVeedor}) || Permite(AccionSalasProgramar, []string{RolVeedor}) {
		t.Fatal("el veedor solo consulta, no programa salas")
	}
	if !Permite(AccionMiMeritoConsultar, []string{RolPostulante}) || !Permite(AccionSalasConsultar, []string{RolConductorSala}) {
		t.Fatal("postulante consulta su mérito y conductor consulta salas")
	}
	if !Permite(AccionSalaConducir, []string{RolConductorSala}) || Permite(AccionSalaConducir, []string{RolRegistrador}) {
		t.Fatal("solo el conductor conduce la sala")
	}
	if !Permite(AccionSalaAdjudicar, []string{RolPostulante}) || !Permite(AccionSalaAdjudicar, []string{RolRegistrador}) {
		t.Fatal("postulante y registrador pueden registrar adjudicación en turno")
	}
	if !Permite(AccionAdjudicacionAnular, []string{RolComiteCentral}) || !Permite(AccionAdjudicacionIncid, []string{RolCoordinadorRegional}) {
		t.Fatal("comité anula y coordinador regional registra incidencias")
	}
}
