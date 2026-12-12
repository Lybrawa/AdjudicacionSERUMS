package httpapi

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"

	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/httpapi/problema"
)

// ConfigLimite son los valores LIMITE_* (R-25).
type ConfigLimite struct {
	UsuarioRPS      float64
	CargasPorMinuto int
	IPRPS           float64
}

type entradaLimite struct {
	lim    *rate.Limiter
	ultimo time.Time
}

// Limitador limita por IP antes de autenticar y por usuario después (general y cargas por separado).
type Limitador struct {
	cfg   ConfigLimite
	ahora func() time.Time
	mu    sync.Mutex
	lims  map[string]*entradaLimite
	usos  int
}

// NuevoLimitador crea el limitador; ahora permite fijar el reloj en las pruebas.
func NuevoLimitador(cfg ConfigLimite, ahora func() time.Time) *Limitador {
	if ahora == nil {
		ahora = time.Now
	}
	return &Limitador{cfg: cfg, ahora: ahora, lims: map[string]*entradaLimite{}}
}

func (l *Limitador) obtener(clave string, r rate.Limit, rafaga int) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	// Cada 10 000 usos se liberan los limitadores inactivos, para que el mapa no crezca sin fin.
	l.usos++
	if l.usos%10000 == 0 {
		l.purgarSinBloqueo()
	}
	e, ok := l.lims[clave]
	if !ok {
		e = &entradaLimite{lim: rate.NewLimiter(r, rafaga)}
		l.lims[clave] = e
	}
	e.ultimo = l.ahora()
	return e.lim
}

// permitir devuelve 0 si hay cupo o los segundos de espera si no.
func (l *Limitador) permitir(clave string, r rate.Limit, rafaga int) int {
	lim := l.obtener(clave, r, rafaga)
	ahora := l.ahora()
	if lim.AllowN(ahora, 1) {
		return 0
	}
	res := lim.ReserveN(ahora, 1)
	espera := res.DelayFrom(ahora)
	res.CancelAt(ahora)
	s := int(math.Ceil(espera.Seconds()))
	if s < 1 {
		s = 1
	}
	return s
}

func responderLimite(w http.ResponseWriter, segundos int) {
	w.Header().Set("Retry-After", strconv.Itoa(segundos))
	problema.Simple(w, http.StatusTooManyRequests, "LIMITE_EXCEDIDO",
		"Demasiadas peticiones; espere "+strconv.Itoa(segundos)+" s y vuelva a intentarlo")
}

// PorIP limita cada dirección de origen antes de autenticar.
func (l *Limitador) PorIP(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s := l.permitir("ip|"+accesoweb.IP(r), rate.Limit(l.cfg.IPRPS), int(math.Max(1, l.cfg.IPRPS))); s > 0 {
			responderLimite(w, s)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// PorUsuario limita al usuario de la sesión; esCarga identifica las subidas de archivo, que tienen
// su propio límite por minuto y no consumen el general.
func (l *Limitador) PorUsuario(usuarioDe func(*http.Request) string, esCarga func(*http.Request) bool) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := usuarioDe(r)
			if u == "" {
				siguiente.ServeHTTP(w, r)
				return
			}
			var s int
			if esCarga(r) {
				por := rate.Every(time.Minute / time.Duration(max(1, l.cfg.CargasPorMinuto)))
				s = l.permitir("carga|"+u, por, max(1, l.cfg.CargasPorMinuto))
			} else {
				s = l.permitir("usuario|"+u, rate.Limit(l.cfg.UsuarioRPS), int(math.Max(1, l.cfg.UsuarioRPS)))
			}
			if s > 0 {
				responderLimite(w, s)
				return
			}
			siguiente.ServeHTTP(w, r)
		})
	}
}

// Purgar libera los limitadores sin uso en los últimos 10 minutos.
func (l *Limitador) Purgar() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.purgarSinBloqueo()
}

func (l *Limitador) purgarSinBloqueo() {
	limite := l.ahora().Add(-10 * time.Minute)
	for k, e := range l.lims {
		if e.ultimo.Before(limite) {
			delete(l.lims, k)
		}
	}
}

// Cantidad devuelve cuántos limitadores hay en memoria.
func (l *Limitador) Cantidad() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.lims)
}
