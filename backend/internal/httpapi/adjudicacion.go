package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"serums/backend/internal/acceso"
	adjcu "serums/backend/internal/adjudicacion/casosdeuso"
)

// RegistrarAdjudicacion registra las rutas HTTP y el canal SSE de la Spec 005.
func RegistrarAdjudicacion(s *Servidor, svc adjcu.Servicio) {
	rechazos := s.Dep.Servicios.Rechazos

	s.Ruta("GET /salas/{salaId}/estado", acceso.AccionSalaEstado, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_ESTADO", "sala_viva", id)
		snap, err := svc.ObtenerEstado(r.Context(), id, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		EscribirJSON(w, http.StatusOK, snap)
	})

	// Canal SSE en tiempo real con reconexión Last-Event-ID (FR-008, RNF-04)
	s.Ruta("GET /salas/{salaId}/eventos", acceso.AccionSalaEstado, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_EVENTOS_SSE", "sala_viva", id)
		ultimoID, _ := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
		previos, err := svc.EventosDesde(r.Context(), id, ultimoID)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		flusher, ok := w.(http.Flusher)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)

		for _, ev := range previos {
			_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.ID, ev.Tipo, string(ev.Payload))
		}
		if ok {
			flusher.Flush()
		}
		if svc.Hub == nil {
			return
		}
		ch, baja := svc.Hub.Suscribir(id)
		defer baja()
		for {
			select {
			case <-r.Context().Done():
				return
			case msg, abierto := <-ch:
				if !abierto {
					return
				}
				_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", msg.ID, msg.Tipo, string(msg.Datos))
				if ok {
					flusher.Flush()
				}
			}
		}
	})

	s.Ruta("POST /salas/{salaId}/abrir", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_ABRIR", "sala_viva", id)
		snap, err := svc.Abrir(r.Context(), id, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/pausar", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_PAUSAR", "sala_viva", id)
		var body struct {
			Motivo string `json:"motivo"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		snap, err := svc.Pausar(r.Context(), id, body.Motivo, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/reanudar", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_REANUDAR", "sala_viva", id)
		snap, err := svc.Reanudar(r.Context(), id, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/llamar", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_LLAMAR", "sala_viva", id)
		snap, err := svc.Llamar(r.Context(), id, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/ampliar-tiempo", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_AMPLIAR_TIEMPO", "sala_viva", id)
		var body struct {
			Segundos int    `json:"segundos"`
			Motivo   string `json:"motivo"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		snap, err := svc.AmpliarTiempo(r.Context(), id, body.Segundos, body.Motivo, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/ausente", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "TURNO_AUSENTE", "sala_viva", id)
		snap, err := svc.DeclararAusente(r.Context(), id, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/adjudicar", acceso.AccionSalaAdjudicar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "PLAZA_ADJUDICAR", "sala_viva", id)
		var body struct {
			CupoID             string `json:"cupoId"`
			MotivoContingencia string `json:"motivoContingencia"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		ses := acceso.SesionDe(r.Context())
		esReg := acceso.TieneRol(ses.Roles, acceso.RolRegistrador) && !acceso.TieneRol(ses.Roles, acceso.RolPostulante)
		cons, err := svc.Adjudicar(r.Context(), id, body.CupoID, r.Header.Get("Idempotency-Key"), ses.Usuario, esReg, body.MotivoContingencia)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, cons)
	})

	s.Ruta("POST /salas/{salaId}/desistir", acceso.AccionSalaAdjudicar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "TURNO_DESISTIR", "sala_viva", id)
		var body struct {
			MotivoContingencia string `json:"motivoContingencia"`
		}
		_ = leerJSONMerito(r, &body)
		ses := acceso.SesionDe(r.Context())
		esReg := acceso.TieneRol(ses.Roles, acceso.RolRegistrador) && !acceso.TieneRol(ses.Roles, acceso.RolPostulante)
		snap, err := svc.Desistir(r.Context(), id, ses.Usuario, esReg, body.MotivoContingencia)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, snap)
	})

	s.Ruta("POST /salas/{salaId}/cerrar", acceso.AccionSalaConducir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_CERRAR", "sala_viva", id)
		acta, err := svc.Cerrar(r.Context(), id, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, acta)
	})

	s.Ruta("GET /salas/{salaId}/acta", acceso.AccionSalaActa, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_ACTA", "acta_sala", id)
		acta, err := svc.ObtenerActa(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, acta)
	})

	s.Ruta("POST /adjudicaciones/{adjudicacionId}/anular", acceso.AccionAdjudicacionAnular, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("adjudicacionId")
		entrada := EntradaDe(r, "ADJUDICACION_ANULAR", "adjudicacion", id)
		var body struct {
			Resolucion string `json:"resolucion"`
			Motivo     string `json:"motivo"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		res, err := svc.AnularAdjudicacion(r.Context(), id, body.Resolucion, body.Motivo, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	})

	s.Ruta("POST /adjudicaciones/{adjudicacionId}/incidencia", acceso.AccionAdjudicacionIncid, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("adjudicacionId")
		entrada := EntradaDe(r, "ADJUDICACION_INCIDENCIA", "adjudicacion", id)
		var body struct {
			Tipo       string `json:"tipo"`
			Resolucion string `json:"resolucion"`
			Motivo     string `json:"motivo"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		res, err := svc.RegistrarIncidencia(r.Context(), id, body.Tipo, body.Resolucion, body.Motivo, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	})

	// Tablero público de sala (sin PII, X-Robots-Tag: noindex, nofollow, caché 2 s + ETag)
	cacheSalaPublica := NuevoCachePublico(2*time.Second, 512)
	s.Mux.HandleFunc("GET "+Prefijo+"/publico/salas/{salaId}/estado", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		id := r.PathValue("salaId")
		entrada := EntradaDe(r, "SALA_PUBLICA_ESTADO", "sala_viva", id)
		err := cacheSalaPublica.ServirJSON(w, r, id, func() (any, error) {
			return svc.ObtenerEstado(r.Context(), id, "")
		})
		if err != nil {
			w.Header().Set("Cache-Control", "no-store")
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
	})
}
