package httpapi

import (
	"net/http"
	"strconv"

	"serums/backend/internal/acceso"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/proceso"
)

func RegistrarAperturaInscripcion(s *Servidor, aperturas casosdeuso.Aperturas) {
	s.Ruta("GET /procesos/{procesoId}/inscripcion/apertura", acceso.AccionMarcarListo, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		fecha, err := aperturas.FechaApertura(r.Context(), id)
		if err != nil {
			entrada := EntradaDe(r, "CONSULTAR_APERTURA_INSCRIPCION", "proceso", id)
			ResponderError(w, r, s.Dep.Servicios.Rechazos, err, entrada)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		EscribirJSON(w, http.StatusOK, map[string]any{"abiertaEn": fecha})
	})
	s.Ruta("POST /procesos/{procesoId}/inscripcion/apertura", acceso.AccionMarcarListo, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		entrada := EntradaDe(r, casosdeuso.AccionAbrir, "proceso", id)
		rechazos := s.Dep.Servicios.Rechazos
		version, ok := numeroIfMatch(r)
		if !ok || version < 1 {
			ResponderError(w, r, rechazos, proceso.Precondicion("PRECONDICION_FALLIDA", "Indique la versión del proceso en If-Match"), entrada)
			return
		}
		if r.Header.Get("Idempotency-Key") == "" {
			ResponderError(w, r, rechazos, proceso.PeticionInvalida("IDEMPOTENCIA_REQUERIDA", "Indique Idempotency-Key al abrir la inscripción"), entrada)
			return
		}
		apertura, err := aperturas.Abrir(r.Context(), id, version, entrada)
		if err != nil {
			ResponderError(w, r, rechazos, err, entrada)
			return
		}
		w.Header().Set("ETag", strconv.Quote(strconv.Itoa(apertura.Version)))
		EscribirJSON(w, http.StatusOK, apertura)
	})
}
