package httpapi

import (
	"net/http"

	"serums/backend/internal/acceso"
	"serums/backend/internal/correccion"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
)

// registrarCierre añade las rutas de la historia 5 (T108). La verificación de huellas está en
// integridad.go (historia 8).
func (s *Servidor) registrarCierre() {
	pool := s.Dep.Pool

	s.Ruta("POST /procesos/{procesoId}/listo-para-convocar", acceso.AccionMarcarListo, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, proceso.AccionMarcarListo, "proceso", id)
		visto, ok := numeroIfMatch(r)
		if !ok {
			ResponderError(w, r, pool, proceso.NuevoRechazo(http.StatusPreconditionFailed, "PRECONDICION_FALLIDA",
				"Falta la cabecera If-Match con la versión del proceso que se estaba viendo"), e)
			return
		}
		// FR-072: cerrar una corrección es un paso de no retorno; antes se verifican las huellas.
		// Si no se puede leer el estado, no se cierra: saltarse la verificación dejaría pasar una
		// alteración.
		actual, err := proceso.Obtener(r.Context(), pool, id)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		if actual.Estado == proceso.EnCorreccion {
			if err := s.Integridad.VerificarAntesDe(r.Context(), id, integridad.PasoRecerrar); err != nil {
				ResponderError(w, r, pool, err, e)
				return
			}
		}
		p, huellas, err := proceso.MarcarListo(r.Context(), pool, s.Dep.Cifrador, id, visto, e)
		if err != nil {
			if rechazo, ok := proceso.ComoRechazo(err); ok && enmascarar(r) {
				if inf, ok := rechazo.Extra["informe"].(*correccion.Informe); ok {
					correccion.EnmascararInforme(inf)
				}
			}
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"proceso": procesoJSON(p), "huellas": huellas})
	})

	s.Ruta("GET /procesos/{procesoId}/huellas", acceso.AccionHuellasConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionHuellasConsultar), "proceso", id)
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		hs, err := proceso.Huellas(r.Context(), pool, id)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, hs)
	})
}
