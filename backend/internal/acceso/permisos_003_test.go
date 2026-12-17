package acceso

import "testing"

func TestRoles003NoHeredanPermisos001(t *testing.T) {
	for _, rol := range []string{RolPostulante, RolRevisor} {
		if !TieneRol(RolesConocidos, rol) || !Permite(AccionSesion, []string{rol}) {
			t.Errorf("el rol %s debe poder consultar su sesión", rol)
		}
		for accion := range Permisos {
			switch accion {
			case AccionSesion, AccionBorradorInscripcion, AccionBandejaInscripcion, AccionRevisarInscripcion, AccionReasignarInscripcion, AccionLeerPDFInscripcion, AccionMiMeritoConsultar, AccionSalaEstado, AccionSalaAdjudicar:
				continue
			}
			if Permite(accion, []string{rol}) {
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

func TestPermisosDeRevisionInscripcion(t *testing.T) {
	permitidos := map[Accion][]string{
		AccionBandejaInscripcion:   {RolAdministrador, RolRevisor},
		AccionRevisarInscripcion:   {RolRevisor},
		AccionReasignarInscripcion: {RolAdministrador},
		AccionLeerPDFInscripcion:   {RolRevisor, RolPostulante},
	}
	for accion, roles := range permitidos {
		for _, rol := range RolesConocidos {
			if Permite(accion, []string{rol}) != TieneRol(roles, rol) {
				t.Errorf("permiso incorrecto para %s y %s", accion, rol)
			}
		}
	}
}
