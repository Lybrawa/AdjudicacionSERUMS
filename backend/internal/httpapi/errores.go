package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/acceso"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/httpapi/problema"
	"serums/backend/internal/proceso"
)

// Problema es el cuerpo de error del contrato.
type Problema = problema.Problema

// EscribirJSON responde un cuerpo JSON.
func EscribirJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// EscribirProblema responde un Rechazo de negocio sin auditarlo (cuando ya quedó auditado).
func EscribirProblema(w http.ResponseWriter, r *proceso.Rechazo) {
	problema.Escribir(w, problema.Problema{Status: r.Status, Codigo: r.Codigo, Detail: r.Detalle, Faltantes: r.Faltantes})
}

// EntradaDe arma la entrada de auditoría base de una petición autenticada.
func EntradaDe(r *http.Request, accion, elementoTipo, elementoID string) auditoria.Entrada {
	e := auditoria.Entrada{IP: acceso.IP(r), Accion: accion, ElementoTipo: elementoTipo, ElementoID: elementoID}
	if s := acceso.SesionDe(r.Context()); s != nil {
		e.Usuario, e.Rol = s.Usuario, s.RolesTexto()
	} else {
		e.Usuario, e.Rol = "anonimo", "-"
	}
	return e
}

// ResponderRechazo registra el rechazo en su propia transacción (para que quede aunque la de la
// operación se revierta) y responde el Problema (R-10, R-18).
func ResponderRechazo(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, rechazo *proceso.Rechazo, e auditoria.Entrada) {
	if e.Detalle == nil {
		e.Detalle = map[string]any{}
	}
	e.Detalle["codigo"] = rechazo.Codigo
	if err := auditoria.RegistrarRechazo(r.Context(), pool, e); err != nil {
		slog.Error("no se pudo auditar el rechazo", "error", err, "codigo", rechazo.Codigo)
	}
	p := problema.Problema{Status: rechazo.Status, Codigo: rechazo.Codigo, Detail: rechazo.Detalle, Faltantes: rechazo.Faltantes}
	if inf, ok := rechazo.Extra["informe"]; ok {
		p.Informe = inf
	}
	problema.Escribir(w, p)
}

// ResponderError responde un error: si es un Rechazo de negocio, lo audita y responde su código;
// si no, registra el error técnico y responde 500 sin detalles internos.
func ResponderError(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, err error, e auditoria.Entrada) {
	if rechazo, ok := proceso.ComoRechazo(err); ok {
		if rechazo.Status == http.StatusNotFound || rechazo.Status == http.StatusBadRequest && rechazo.Codigo == "DATOS_INVALIDOS" {
			// Los errores de forma no cambian nada: se responden sin auditar.
			problema.Escribir(w, problema.Problema{Status: rechazo.Status, Codigo: rechazo.Codigo, Detail: rechazo.Detalle, Faltantes: rechazo.Faltantes})
			return
		}
		ResponderRechazo(w, r, pool, rechazo, e)
		return
	}
	var mb *http.MaxBytesError
	if errors.As(err, &mb) {
		problema.Simple(w, http.StatusRequestEntityTooLarge, "CUERPO_DEMASIADO_GRANDE", "La petición supera el tamaño máximo")
		return
	}
	slog.Error("error interno", "error", err, "ruta", r.URL.Path, "metodo", r.Method)
	problema.Simple(w, http.StatusInternalServerError, "ERROR_INTERNO", "Ocurrió un error interno; inténtelo de nuevo")
}

// LeerJSON decodifica el cuerpo; un JSON inválido es un Rechazo 400 DATOS_INVALIDOS.
func LeerJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var mb *http.MaxBytesError
		if errors.As(err, &mb) {
			return err
		}
		return proceso.NuevoRechazo(http.StatusBadRequest, "DATOS_INVALIDOS", "El cuerpo de la petición no es un JSON válido: "+err.Error())
	}
	return nil
}
