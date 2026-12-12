package acceso

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"
)

// ErrSinSesion indica que la cookie no corresponde a una sesión vigente.
var ErrSinSesion = errors.New("sin sesión vigente")

// ErrSesionExpirada indica que la sesión se cerró por inactividad (RNF-22).
var ErrSesionExpirada = errors.New("sesión cerrada por inactividad")

// InactividadMaxima es el tiempo sin peticiones tras el que se cierra la sesión (RNF-22).
const InactividadMaxima = 15 * time.Minute

// Sesion es la sesión de un usuario autenticado.
type Sesion struct {
	Usuario       string
	Roles         []string
	InstitucionID string
	CSRF          string
	ExpiraEn      time.Time
}

// RolesTexto une los roles para la auditoría.
func (s *Sesion) RolesTexto() string {
	t := ""
	for i, r := range s.Roles {
		if i > 0 {
			t += ","
		}
		t += r
	}
	return t
}

// Aleatorio devuelve n bytes aleatorios en base64 URL (identificadores de sesión, CSRF y state).
func Aleatorio(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("sin fuente aleatoria del sistema: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

type claveContexto struct{}

// ConSesion pone la sesión en el contexto.
func ConSesion(ctx context.Context, s *Sesion) context.Context {
	return context.WithValue(ctx, claveContexto{}, s)
}

// SesionDe devuelve la sesión del contexto (nil si no hay).
func SesionDe(ctx context.Context) *Sesion {
	s, _ := ctx.Value(claveContexto{}).(*Sesion)
	return s
}
