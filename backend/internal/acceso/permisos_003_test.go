package acceso

import "testing"

func TestRoles003NoHeredanPermisos001(t *testing.T) {
	for _, rol := range []string{RolPostulante, RolRevisor} {
		if !TieneRol(RolesConocidos, rol) || !Permite(AccionSesion, []string{rol}) {
			t.Errorf("el rol %s debe poder consultar su sesión", rol)
		}
		for accion := range Permisos {
			if accion != AccionSesion && accion != AccionBorradorInscripcion && Permite(accion, []string{rol}) {
				t.Errorf("el rol %s heredó acceso a la acción %s de la 001", rol, accion)
			}
		}
	}
}

func TestBorradorSoloPostulante(t *testing.T) {
	for _, rol := range RolesConocidos {
		if Permite(AccionBorradorInscripcion, []string{rol}) != (rol == RolPostulante) {
			t.Errorf("permisos de borrador incorrectos para %s", rol)
		}
	}
}
