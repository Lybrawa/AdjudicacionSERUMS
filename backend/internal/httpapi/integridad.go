package httpapi

import (
	"net/http"

	"serums/backend/internal/acceso"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
)

// registrarIntegridad añade las rutas de la historia 8 (T131).
func (s *Servidor) registrarIntegridad() {
	rech := s.Dep.Servicios.Rechazos

	s.Ruta("POST /procesos/{procesoId}/huellas/verificar", acceso.AccionHuellasVerificar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionHuellasVerificar), "proceso", id)
		// Si se abre un incidente, lo registra el usuario sistema; la auditoría guarda quién pidió la
		// verificación (también un Auditor).
		resultados, incidente, err := s.Integridad.Verificar(r.Context(), id, integridad.OrigenManual, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		if resultados == nil {
			resultados = []integridad.Resultado{}
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"incidente_id": incidente, "resultados": resultados})
	})

	s.Ruta("GET /procesos/{procesoId}/publicaciones", acceso.AccionHuellasConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionHuellasConsultar), "proceso", id)
		if _, err := s.Dep.Servicios.Procesos.Obtener(r.Context(), id); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		ps, err := s.Dep.Servicios.Publicaciones.Listar(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, ps)
	})

	s.Ruta("GET /procesos/{procesoId}/incidentes", acceso.AccionIncidenteConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionIncidenteConsultar), "proceso", id)
		is, err := s.Integridad.Incidentes(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, is)
	})

	s.Ruta("GET /incidentes/{incidenteId}", acceso.AccionIncidenteConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("incidenteId")
		i, err := s.Integridad.Incidente(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionIncidenteConsultar), "incidente", id))
			return
		}
		EscribirJSON(w, http.StatusOK, i)
	})

	s.Ruta("POST /incidentes/{incidenteId}/restaurar", acceso.AccionIncidenteRestaurar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("incidenteId")
		e := EntradaDe(r, integridad.AccionRestaurar, "incidente", id)
		i, err := s.Integridad.Restaurar(r.Context(), id, e)
		if err != nil {
			// El rechazo (HAY_ADJUDICACIONES, SIN_FUENTE_VALIDA) ya quedó auditado junto con el
			// cambio de estado del incidente: aquí solo se responde.
			if rechazo, ok := proceso.ComoRechazo(err); ok && (rechazo.Codigo == "HAY_ADJUDICACIONES" || rechazo.Codigo == "SIN_FUENTE_VALIDA") {
				EscribirProblema(w, rechazo)
				return
			}
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, i)
	})

	s.Ruta("POST /incidentes/{incidenteId}/resolver", acceso.AccionIncidenteResolver, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("incidenteId")
		e := EntradaDe(r, integridad.AccionResolver, "incidente", id)
		var cuerpo struct {
			ResolucionNumero string `json:"resolucion_numero"`
			Descripcion      string `json:"descripcion"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		i, err := s.Integridad.Resolver(r.Context(), id, cuerpo.ResolucionNumero, cuerpo.Descripcion, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, i)
	})

	s.Ruta("GET /avisos", acceso.AccionAvisosConsultar, func(w http.ResponseWriter, r *http.Request) {
		q := quienDe(r)
		avisos, err := s.Integridad.Avisos(r.Context(), q.Usuario, q.Roles, r.URL.Query().Get("no_leidos") != "false")
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionAvisosConsultar), "aviso", ""))
			return
		}
		if avisos == nil {
			avisos = []integridad.Aviso{}
		}
		EscribirJSON(w, http.StatusOK, avisos)
	})

	s.Ruta("POST /avisos/{avisoId}/leer", acceso.AccionAvisosLeer, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("avisoId")
		q := quienDe(r)
		if err := s.Integridad.MarcarLeido(r.Context(), id, q.Usuario, q.Roles); err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionAvisosLeer), "aviso", id))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
