// Package httpapi define las rutas de la API, sus middleware y las respuestas de error.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"serums/backend/internal/acceso"
	accesoweb "serums/backend/internal/acceso/web"
	auditoriacu "serums/backend/internal/auditoria/casosdeuso"
	cargacu "serums/backend/internal/carga/casosdeuso"
	correccioncu "serums/backend/internal/correccion/casosdeuso"
	"serums/backend/internal/httpapi/problema"
	integridadcu "serums/backend/internal/integridad/casosdeuso"
	ofertacu "serums/backend/internal/oferta/casosdeuso"
	padroncu "serums/backend/internal/padron/casosdeuso"
	procesocu "serums/backend/internal/proceso/casosdeuso"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
)

// Prefijo es la base de todas las rutas del contrato (servers: /api/v1).
const Prefijo = "/api/v1"

// LimiteCuerpoJSON es el tamaño máximo del cuerpo de las rutas JSON.
const LimiteCuerpoJSON = 1 << 20

// ConfigServidor reúne la configuración que usan las rutas.
type ConfigServidor struct {
	Limites ConfigLimite
}

// ConfigPrueba tiene límites altos para que las pruebas de contrato no los alcancen.
func ConfigPrueba() ConfigServidor {
	return ConfigServidor{Limites: ConfigLimite{UsuarioRPS: 10000, CargasPorMinuto: 10000, IPRPS: 10000}}
}

// Sesiones guarda y busca las sesiones (acceso/postgres).
type Sesiones interface {
	accesoweb.AlmacenSesiones
	accesoweb.BuscadorSesiones
}

// Servicios son los casos de uso que llaman los controladores (ADR 0001). Los arma la raíz de
// composición (internal/composicion): httpapi no conoce la base de datos.
type Servicios struct {
	Procesos      *procesocu.Servicio
	Oferta        *ofertacu.Servicio
	Padron        *padroncu.Servicio
	Correccion    *correccioncu.Servicio
	Cargas        *cargacu.Servicio
	Integridad    *integridadcu.Servicio
	Publicaciones *publicacioncu.Consultas
	Auditoria     *auditoriacu.Servicio
	Sesiones      Sesiones
	// Rechazos audita cada rechazo en su propia transacción (R-10).
	Rechazos     accesoweb.RegistradorRechazos
	Idempotencia AlmacenIdempotencia
}

// Dependencias son lo que necesita la API.
type Dependencias struct {
	Config ConfigServidor
	// BFF es opcional: sin él, /auth/login y /auth/callback no se registran (pruebas).
	BFF *accesoweb.BFF
	// Extensiones registran rutas adicionales (las añaden las historias de usuario).
	Extensiones []func(*Servidor)
	Servicios   Servicios
}

// Servidor agrupa el enrutador y los middleware de cada ruta.
type Servidor struct {
	Dep        Dependencias
	Mux        *http.ServeMux
	Guardia    *accesoweb.Guardia
	Limitador  *Limitador
	idem       func(http.Handler) http.Handler
	porUsuario func(http.Handler) http.Handler
	cargas     map[string]bool
	rutas      []string
	// Integridad verifica huellas, abre incidentes y los resuelve (historia 8).
	Integridad *integridadcu.Servicio
}

// OpcionRuta modifica cómo se registra una ruta.
type OpcionRuta int

const (
	// RutaArchivo indica que la ruta recibe un archivo: no usa el límite de 1 MB (lee el multipart con su
	// propio corte) y cuenta para el límite de cargas por minuto.
	RutaArchivo OpcionRuta = iota + 1
	// RutaDocumento recibe un PDF (corte propio de 10 MB) sin contar como carga.
	RutaDocumento
	// RutaIdempotenciaPropia evita cachear en claro una respuesta con datos de contacto.
	RutaIdempotenciaPropia
)

func usuarioDeSesion(r *http.Request) string {
	if s := acceso.SesionDe(r.Context()); s != nil {
		return s.Usuario
	}
	return ""
}

// NuevoServidor arma la API completa.
func NuevoServidor(d Dependencias) (http.Handler, error) {
	sv := d.Servicios
	s := &Servidor{Dep: d, Mux: http.NewServeMux(), cargas: map[string]bool{}, Integridad: sv.Integridad}
	s.Guardia = &accesoweb.Guardia{Sesiones: sv.Sesiones, Auditor: sv.Rechazos}
	s.Limitador = NuevoLimitador(d.Config.Limites, time.Now)
	s.idem = Idempotencia(sv.Idempotencia, usuarioDeSesion)
	s.porUsuario = s.Limitador.PorUsuario(usuarioDeSesion, func(r *http.Request) bool {
		return r.Method == http.MethodPost && s.cargas[r.Pattern]
	})

	if d.BFF != nil {
		d.BFF.Registrar(s.Mux, s.Guardia, Prefijo)
	} else {
		accesoweb.RegistrarSesion(s.Mux, s.Guardia, sv.Sesiones, Prefijo)
	}
	s.registrarProcesos()
	s.registrarPlantillas()
	s.registrarOferta()
	s.registrarPadron()
	s.registrarCierre()
	s.registrarIntegridad()
	s.registrarCorreccion()
	s.registrarCargas()
	for _, ext := range d.Extensiones {
		ext(s)
	}
	s.Mux.HandleFunc(Prefijo+"/", func(w http.ResponseWriter, _ *http.Request) {
		problema.Simple(w, http.StatusNotFound, "NO_ENCONTRADO", "La ruta no existe")
	})

	var h http.Handler = s.Mux
	h = s.Limitador.PorIP(h)
	h = cabecerasSeguridad(h)
	h = identificador(h)
	h = recuperar(h)
	return h, nil
}

// Ruta registra un manejador protegido: sesión y permiso declarado, límite por usuario, límite de
// cuerpo e idempotencia, en ese orden.
func (s *Servidor) Ruta(patron string, accion acceso.Accion, h http.HandlerFunc, opciones ...OpcionRuta) {
	metodo, ruta, _ := strings.Cut(patron, " ")
	completo := metodo + " " + Prefijo + ruta
	archivo := false
	idem := true
	for _, o := range opciones {
		if o == RutaIdempotenciaPropia {
			idem = false
		}
		if o == RutaArchivo || o == RutaDocumento {
			archivo = true
		}
		if o == RutaArchivo {
			s.cargas[completo] = true
		}
	}
	var manejador http.Handler = h
	if idem && (metodo == http.MethodPost || metodo == http.MethodPut) {
		manejador = s.idem(manejador)
	}
	if !archivo {
		manejador = limitarCuerpo(manejador)
	}
	manejador = s.porUsuario(manejador)
	s.Mux.Handle(completo, s.Guardia.Proteger(accion, manejador))
	s.rutas = append(s.rutas, patron)
}

// Rutas devuelve cada "MÉTODO /ruta" registrada, sin el prefijo: las de Ruta y las de la sesión
// (y las del inicio de sesión si hay BFF). Permite comprobar la API contra el contrato (T160).
func (s *Servidor) Rutas() []string {
	todas := append([]string{}, accesoweb.RutasSesion...)
	if s.Dep.BFF != nil {
		todas = append(todas, accesoweb.RutasBFF...)
	}
	return append(todas, s.rutas...)
}

func limitarCuerpo(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, LimiteCuerpoJSON)
		}
		h.ServeHTTP(w, r)
	})
}

func cabecerasSeguridad(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := w.Header()
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		c.Set("Strict-Transport-Security", "max-age=31536000")
		c.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.ServeHTTP(w, r)
	})
}

type claveID struct{}

func identificador(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := hex.EncodeToString(b)
		w.Header().Set("X-Request-Id", id)
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claveID{}, id)))
	})
}

func recuperar(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				slog.Error("pánico en la petición", "valor", p, "ruta", r.URL.Path, "pila", string(debug.Stack()))
				problema.Simple(w, http.StatusInternalServerError, "ERROR_INTERNO", "Ocurrió un error interno")
			}
		}()
		h.ServeHTTP(w, r)
	})
}
