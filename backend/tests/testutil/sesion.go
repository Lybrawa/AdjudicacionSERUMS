package testutil

import (
	"context"
	"encoding/base64"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/acceso"
	accesopg "serums/backend/internal/acceso/postgres"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/plataforma"
)

// UsuarioPrueba describe a uno de los siete usuarios del reino de desarrollo (T007).
type UsuarioPrueba struct {
	Roles         []string
	InstitucionID string
}

// Usuarios son los mismos usuarios de deploy/keycloak/realm-dev.json.
var Usuarios = map[string]UsuarioPrueba{
	"admin1":          {Roles: []string{acceso.RolAdministrador}},
	"admin2":          {Roles: []string{acceso.RolAdministrador}},
	"aprobador1":      {Roles: []string{acceso.RolAprobador}},
	"aprobador2":      {Roles: []string{acceso.RolAprobador}},
	"inst-diresa-aya": {Roles: []string{acceso.RolInstitucion}, InstitucionID: "DIRESA-AYACUCHO"},
	"inst-essalud":    {Roles: []string{acceso.RolInstitucion}, InstitucionID: "ESSALUD"},
	"auditor1":        {Roles: []string{acceso.RolAuditor}},
	// Solo en pruebas: un usuario con el rol de institución pero sin institución asignada.
	"inst-sin-asignar": {Roles: []string{acceso.RolInstitucion}},
}

// ClaveCifradoPrueba es una clave fija de 32 bytes, solo para pruebas.
var ClaveCifradoPrueba = base64.StdEncoding.EncodeToString([]byte("clave-de-prueba-de-32-bytes-0001"))

// Cifrador devuelve un cifrador con la clave fija de pruebas.
func Cifrador(t testing.TB) *plataforma.Cifrador {
	t.Helper()
	c, err := plataforma.NuevoCifrador(ClaveCifradoPrueba, 1)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// SesionPrueba es una sesión ya creada en la base para un usuario de prueba.
type SesionPrueba struct {
	Usuario string
	Cookie  *http.Cookie
	CSRF    string
}

// Preparar añade la cookie de sesión y el token CSRF a la petición.
func (s SesionPrueba) Preparar(r *http.Request) *http.Request {
	r.AddCookie(s.Cookie)
	r.Header.Set("X-CSRF-Token", s.CSRF)
	return r
}

// Sesion crea una sesión en la tabla `sesion` para el usuario dado, sin pasar por Keycloak.
func Sesion(t testing.TB, pool *pgxpool.Pool, usuario string) SesionPrueba {
	t.Helper()
	u, ok := Usuarios[usuario]
	if !ok {
		t.Fatalf("usuario de prueba desconocido: %s", usuario)
	}
	almacen := accesopg.NuevoAlmacen(pool, Cifrador(t))
	id, s, err := almacen.Crear(context.Background(), acceso.Sesion{
		Usuario: usuario, Roles: u.Roles, InstitucionID: u.InstitucionID,
	}, []byte(`{"prueba":true}`), time.Hour)
	if err != nil {
		t.Fatalf("crear sesión de prueba: %v", err)
	}
	return SesionPrueba{
		Usuario: usuario,
		Cookie:  &http.Cookie{Name: accesoweb.NombreCookie, Value: id, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode},
		CSRF:    s.CSRF,
	}
}
