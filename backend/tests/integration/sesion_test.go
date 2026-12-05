package integration

import (
	"net/http"
	"testing"

	"serums/backend/tests/testutil"
)

// T182, RNF-22: la sesión se cierra tras 15 minutos sin peticiones; el uso la renueva.
func TestSesionSeCierraPorInactividad(t *testing.T) {
	a := nuevaAPI(t)
	activa := testutil.Sesion(t, a.base.API, "admin1")
	inactiva := testutil.Sesion(t, a.base.API, "admin2")
	a.base.EjecutarSQL(t,
		`UPDATE sesion SET ultimo_uso = now() - interval '10 minutes' WHERE usuario = 'admin1'`,
		`UPDATE sesion SET ultimo_uso = now() - interval '16 minutes' WHERE usuario = 'admin2'`)

	if code, _, cuerpo := a.pedir(http.MethodGet, "/me", nil, activa); code != http.StatusOK {
		t.Fatalf("una sesión usada hace 10 minutos sigue activa: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM sesion WHERE usuario = 'admin1' AND ultimo_uso > now() - interval '1 minute'`); n != 1 {
		t.Fatal("cada petición renueva el último uso")
	}
	code, m, _ := a.pedir(http.MethodGet, "/me", nil, inactiva)
	if code != http.StatusUnauthorized || m["codigo"] != "SESION_EXPIRADA" {
		t.Fatalf("tras 16 minutos sin uso: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM sesion WHERE usuario = 'admin2'`); n != 0 {
		t.Fatal("la sesión vencida se borra")
	}
	if code, m, _ := a.pedir(http.MethodGet, "/me", nil, inactiva); code != http.StatusUnauthorized || m["codigo"] != "NO_AUTENTICADO" {
		t.Fatalf("una vez borrada ya no existe: %d %v", code, m)
	}
}
