package httpapi

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"

	"serums/backend/internal/httpapi/problema"
)

// RespuestaGuardada es la respuesta de una operación con Idempotency-Key.
type RespuestaGuardada struct {
	Operacion string
	Estado    int
	Cabeceras map[string]string
	Cuerpo    []byte
}

// AlmacenIdempotencia guarda y busca respuestas por clave y usuario.
type AlmacenIdempotencia interface {
	Buscar(ctx context.Context, clave, usuario string) (*RespuestaGuardada, error)
	Guardar(ctx context.Context, clave, usuario string, r RespuestaGuardada) error
}

var cabecerasGuardadas = []string{"Content-Type", "ETag", "Location", "Content-Disposition"}

type grabadora struct {
	http.ResponseWriter
	estado int
	cuerpo bytes.Buffer
}

func (g *grabadora) WriteHeader(s int) { g.estado = s; g.ResponseWriter.WriteHeader(s) }
func (g *grabadora) Write(b []byte) (int, error) {
	if g.estado == 0 {
		g.estado = http.StatusOK
	}
	g.cuerpo.Write(b)
	return g.ResponseWriter.Write(b)
}

// Idempotencia repite la respuesta guardada cuando el mismo usuario reenvía la misma
// Idempotency-Key a la misma operación, sin volver a ejecutarla (R-09). Una clave reutilizada en
// otra operación responde 422. Los errores 5xx no se guardan, para que el reintento se ejecute.
func Idempotencia(almacen AlmacenIdempotencia, usuarioDe func(*http.Request) string) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clave := r.Header.Get("Idempotency-Key")
			if clave == "" || (r.Method != http.MethodPost && r.Method != http.MethodPut) {
				siguiente.ServeHTTP(w, r)
				return
			}
			if len(clave) > 100 {
				problema.Simple(w, http.StatusBadRequest, "IDEMPOTENCIA_INVALIDA", "Idempotency-Key demasiado larga")
				return
			}
			usuario := usuarioDe(r)
			operacion := r.Method + " " + r.URL.Path
			previa, err := almacen.Buscar(r.Context(), clave, usuario)
			if err != nil {
				slog.Error("idempotencia: búsqueda fallida", "error", err)
				problema.Simple(w, http.StatusInternalServerError, "ERROR_INTERNO", "No se pudo comprobar la clave de idempotencia")
				return
			}
			if previa != nil {
				if previa.Operacion != operacion {
					problema.Simple(w, http.StatusUnprocessableEntity, "IDEMPOTENCIA_REUTILIZADA",
						"La Idempotency-Key ya se usó en otra operación")
					return
				}
				for k, v := range previa.Cabeceras {
					w.Header().Set(k, v)
				}
				w.Header().Set("Idempotency-Replayed", "true")
				w.WriteHeader(previa.Estado)
				_, _ = w.Write(previa.Cuerpo) // #nosec G705 -- repite la respuesta JSON ya emitida por la API, con sus cabeceras originales
				return
			}
			g := &grabadora{ResponseWriter: w}
			siguiente.ServeHTTP(g, r)
			if g.estado == 0 || g.estado >= 500 {
				return
			}
			cab := map[string]string{}
			for _, k := range cabecerasGuardadas {
				if v := w.Header().Get(k); v != "" {
					cab[k] = v
				}
			}
			if err := almacen.Guardar(context.WithoutCancel(r.Context()), clave, usuario, RespuestaGuardada{
				Operacion: operacion, Estado: g.estado, Cabeceras: cab, Cuerpo: g.cuerpo.Bytes(),
			}); err != nil {
				slog.Error("idempotencia: no se pudo guardar", "error", err)
			}
		})
	}
}
