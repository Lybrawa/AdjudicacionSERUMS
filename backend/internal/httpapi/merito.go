package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"serums/backend/internal/acceso"
	"serums/backend/internal/merito"
	meritocu "serums/backend/internal/merito/casosdeuso"
	"serums/backend/internal/proceso"
)

func leerJSONMerito(r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, LimiteCuerpoJSON)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(destino); err != nil {
		return proceso.PeticionInvalida("JSON_INVALIDO", "El cuerpo de la petición no es un JSON válido")
	}
	return nil
}

// RegistrarMerito registra las rutas HTTP de la Spec 004 (orden de mérito, sorteos verificables,
// programación de salas/turnos, consulta del postulante y consulta pública sin indexación).
func RegistrarMerito(s *Servidor, svc meritocu.Servicio) {
	rechazos := s.Dep.Servicios.Rechazos

	s.Ruta("POST /procesos/{procesoId}/merito/calcular", acceso.AccionMeritoCalcular, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "MERITO_CALCULAR", "proceso", id)
		var body struct {
			Fase merito.Fase `json:"fase"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		res, err := svc.Calcular(r.Context(), id, body.Fase, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	})

	s.Ruta("GET /procesos/{procesoId}/merito", acceso.AccionMeritoConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "MERITO_CONSULTAR", "proceso", id)
		ses := acceso.SesionDe(r.Context())
		soloPub := acceso.TieneRol(ses.Roles, acceso.RolVeedor) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAdministrador) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAprobador) &&
			!acceso.TieneRol(ses.Roles, acceso.RolComiteCentral) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAuditor)
		det, err := svc.ObtenerCalculo(r.Context(), id, merito.Fase(r.URL.Query().Get("fase")), r.URL.Query().Get("profesion"), soloPub)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		EscribirJSON(w, http.StatusOK, det)
	})

	s.Ruta("POST /procesos/{procesoId}/merito/sorteos", acceso.AccionMeritoSortear, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "MERITO_SORTEAR", "proceso", id)
		var body struct {
			Fase           merito.Fase `json:"fase"`
			Profesion      string      `json:"profesion"`
			GrupoClave     string      `json:"grupoClave"`
			SemillaPublica string      `json:"semillaPublica"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		acta, err := svc.Sortear(r.Context(), id, body.Fase, body.Profesion, body.GrupoClave, body.SemillaPublica, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, acta)
	})

	s.Ruta("POST /procesos/{procesoId}/merito/aprobar", acceso.AccionMeritoAprobar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "MERITO_APROBAR", "proceso", id)
		var body struct {
			Fase       merito.Fase `json:"fase"`
			Resolucion string      `json:"resolucion"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		res, err := svc.AprobarMerito(r.Context(), id, body.Fase, body.Resolucion, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	})

	s.Ruta("POST /procesos/{procesoId}/merito/publicar", acceso.AccionMeritoPublicar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "MERITO_PUBLICAR", "proceso", id)
		var body struct {
			Fase merito.Fase `json:"fase"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		res, err := svc.PublicarMerito(r.Context(), id, body.Fase, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	})

	s.Ruta("GET /procesos/{procesoId}/salas", acceso.AccionSalasConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "SALAS_CONSULTAR", "proceso", id)
		ses := acceso.SesionDe(r.Context())
		soloPub := (acceso.TieneRol(ses.Roles, acceso.RolVeedor) || acceso.TieneRol(ses.Roles, acceso.RolConductorSala)) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAdministrador) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAprobador) &&
			!acceso.TieneRol(ses.Roles, acceso.RolComiteCentral) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAuditor)
		prog, err := svc.ObtenerPrograma(r.Context(), id, merito.Fase(r.URL.Query().Get("fase")), soloPub)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		EscribirJSON(w, http.StatusOK, prog)
	})

	s.Ruta("PUT /procesos/{procesoId}/salas", acceso.AccionSalasProgramar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "SALAS_PROGRAMAR", "proceso", id)
		var body struct {
			Fase  merito.Fase          `json:"fase"`
			Salas []merito.SalaEntrada `json:"salas"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		prog, err := svc.GuardarSalas(r.Context(), id, body.Fase, body.Salas, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, prog)
	})

	s.Ruta("POST /procesos/{procesoId}/salas/aprobar", acceso.AccionSalasAprobar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "SALAS_APROBAR", "proceso", id)
		var body struct {
			Fase       merito.Fase `json:"fase"`
			Resolucion string      `json:"resolucion"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		prog, err := svc.AprobarSalas(r.Context(), id, body.Fase, body.Resolucion, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, prog)
	})

	s.Ruta("POST /procesos/{procesoId}/salas/publicar", acceso.AccionSalasPublicar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "SALAS_PUBLICAR", "proceso", id)
		var body struct {
			Fase merito.Fase `json:"fase"`
		}
		if err := leerJSONMerito(r, &body); err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		prog, err := svc.PublicarSalas(r.Context(), id, body.Fase, acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, prog)
	})

	s.Ruta("GET /merito/conductores", acceso.AccionSalasConsultar, func(w http.ResponseWriter, r *http.Request) {
		entrada := EntradaDe(r, "CONDUCTORES_LISTAR", "conductor_sala", "")
		lista, err := svc.ListarConductores(r.Context())
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"conductores": lista})
	})

	s.Ruta("GET /procesos/{procesoId}/mi-merito", acceso.AccionMiMeritoConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, "MI_MERITO_CONSULTAR", "proceso", id)
		mi, err := svc.ObtenerMiMerito(r.Context(), id, merito.Fase(r.URL.Query().Get("fase")), acceso.SesionDe(r.Context()).Usuario)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		EscribirJSON(w, http.StatusOK, mi)
	})

	// Rutas públicas (FR-008, FR-013): DNI enmascarado, cero contactos, X-Robots-Tag: noindex, nofollow
	s.Mux.HandleFunc("GET "+Prefijo+"/merito/sorteos/{actaId}/verificar", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		actaID := r.PathValue("actaId")
		entrada := EntradaDe(r, "SORTEO_VERIFICAR", "acta_sorteo_merito", actaID)
		ver, err := svc.VerificarActa(r.Context(), actaID, false)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		EscribirJSON(w, http.StatusOK, ver)
	})

	cacheMeritoPublico := NuevoCachePublico(15*time.Second, 256)
	s.Mux.HandleFunc("GET "+Prefijo+"/publico/procesos/{procesoId}/merito", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		id := r.PathValue("procesoId")
		fase := r.URL.Query().Get("fase")
		profesion := r.URL.Query().Get("profesion")
		entrada := EntradaDe(r, "MERITO_PUBLICO_CONSULTAR", "proceso", id)
		clave := id + "|" + fase + "|" + profesion
		err := cacheMeritoPublico.ServirJSON(w, r, clave, func() (any, error) {
			return svc.ObtenerPublicacionPublica(r.Context(), id, merito.Fase(fase), profesion)
		})
		if err != nil {
			w.Header().Set("Cache-Control", "no-store")
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
	})
}
