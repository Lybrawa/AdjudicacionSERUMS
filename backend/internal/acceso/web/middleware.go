package web

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"serums/backend/internal/acceso"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/httpapi/problema"
)

// BuscadorSesiones obtiene la sesión de un identificador.
type BuscadorSesiones interface {
	Obtener(ctx context.Context, id string) (*acceso.Sesion, error)
}

// RegistradorRechazos audita un rechazo en su propia transacción.
type RegistradorRechazos interface {
	RegistrarRechazo(ctx context.Context, e auditoria.Entrada) error
}

// Guardia protege cada ruta: exige sesión, CSRF en los cambios, el permiso declarado y la solo
// lectura del auditor; audita cada rechazo (RN-039, RN-040, R-02, R-11).
type Guardia struct {
	Sesiones BuscadorSesiones
	Auditor  RegistradorRechazos
}

// IP devuelve la dirección de origen de la petición.
func IP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func esLectura(m string) bool { return m == http.MethodGet || m == http.MethodHead }

func (g *Guardia) rechazar(w http.ResponseWriter, r *http.Request, s *acceso.Sesion, accion acceso.Accion, status int, codigo, detalle string) {
	if g.Auditor != nil {
		e := auditoria.Entrada{
			IP: IP(r), Accion: string(accion), ElementoTipo: "ruta", ElementoID: r.URL.Path,
			Resultado: auditoria.Rechazado,
			Detalle:   map[string]any{"codigo": codigo, "metodo": r.Method},
		}
		if s != nil {
			e.Usuario, e.Rol = s.Usuario, s.RolesTexto()
		} else {
			e.Usuario, e.Rol = "anonimo", "-"
		}
		if err := g.Auditor.RegistrarRechazo(r.Context(), e); err != nil {
			slog.Error("no se pudo auditar el rechazo", "error", err, "codigo", codigo)
		}
	}
	problema.Simple(w, status, codigo, detalle)
}

// Autenticar devuelve la sesión de la cookie o nil.
func (g *Guardia) Autenticar(r *http.Request) (*acceso.Sesion, error) {
	c, err := r.Cookie(NombreCookie)
	if err != nil {
		return nil, acceso.ErrSinSesion
	}
	return g.Sesiones.Obtener(r.Context(), c.Value)
}

// Proteger envuelve el manejador con los controles de acceso de la acción declarada.
func (g *Guardia) Proteger(accion acceso.Accion, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := g.Autenticar(r)
		if errors.Is(err, acceso.ErrSesionExpirada) {
			problema.Simple(w, http.StatusUnauthorized, "SESION_EXPIRADA", "La sesión se cerró tras 15 minutos sin actividad; inicie sesión de nuevo")
			return
		}
		if err != nil {
			if !errors.Is(err, acceso.ErrSinSesion) {
				slog.Error("error al leer la sesión", "error", err)
				problema.Simple(w, http.StatusInternalServerError, "ERROR_INTERNO", "No se pudo validar la sesión")
				return
			}
			problema.Simple(w, http.StatusUnauthorized, "NO_AUTENTICADO", "Inicie sesión para continuar")
			return
		}
		if _, declarada := acceso.Permisos[accion]; !declarada {
			g.rechazar(w, r, s, accion, http.StatusForbidden, "PERMISO_NO_DECLARADO", "La operación no tiene un permiso declarado")
			return
		}
		if acceso.TieneRol(s.Roles, acceso.RolAuditor) && !esLectura(r.Method) && accion != acceso.AccionHuellasVerificar && accion != acceso.AccionAvisosLeer {
			g.rechazar(w, r, s, accion, http.StatusForbidden, "SOLO_LECTURA", "El rol Auditor es de solo lectura")
			return
		}
		if !esLectura(r.Method) {
			token := r.Header.Get("X-CSRF-Token")
			if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.CSRF)) != 1 {
				g.rechazar(w, r, s, accion, http.StatusForbidden, "CSRF_INVALIDO", "Falta el token X-CSRF-Token o no es válido")
				return
			}
		}
		if !acceso.Permite(accion, s.Roles) {
			g.rechazar(w, r, s, accion, http.StatusForbidden, "PERMISO_DENEGADO", "Su rol no permite esta operación")
			return
		}
		h.ServeHTTP(w, r.WithContext(acceso.ConSesion(r.Context(), s)))
	})
}
