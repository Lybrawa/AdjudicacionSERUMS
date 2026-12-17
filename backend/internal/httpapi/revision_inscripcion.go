package httpapi

import (
	"net/http"
	"strconv"

	"serums/backend/internal/acceso"
	"serums/backend/internal/inscripcion/casosdeuso"
)

func RegistrarRevisionInscripcion(s *Servidor, revisores casosdeuso.Revisores) {
	s.Ruta("GET /procesos/{procesoId}/inscripcion/cierre-revision", acceso.AccionMarcarListo, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		resumen, err := revisores.Repo.Resumen(r.Context(), r.PathValue("procesoId"))
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		EscribirJSON(w, http.StatusOK, resumen)
	})
	s.Ruta("POST /procesos/{procesoId}/inscripcion/cierre-revision", acceso.AccionMarcarListo, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "CERRAR_REVISION_INSCRIPCION", true)
		if !ok {
			return
		}
		a.Actor = EntradaDe(r, "CERRAR_REVISION_INSCRIPCION", "proceso", a.Proceso)
		c, err := revisores.Repo.Cerrar(r.Context(), a)
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("ETag", strconv.Quote(strconv.Itoa(c.Version)))
		EscribirJSON(w, http.StatusOK, c)
	}, RutaIdempotenciaPropia)
	const bandeja = "/procesos/{procesoId}/expedientes"
	s.Ruta("GET /inscripcion/revision/mis-procesos", acceso.AccionRevisarInscripcion, func(w http.ResponseWriter, r *http.Request) {
		lista, err := revisores.Repo.MisProcesos(r.Context(), usuarioDeSesion(r))
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		EscribirJSON(w, http.StatusOK, lista)
	})
	const detalle = bandeja + "/{expedienteId}"
	s.Ruta("GET "+bandeja, acceso.AccionBandejaInscripcion, func(w http.ResponseWriter, r *http.Request) {
		sesion := acceso.SesionDe(r.Context())
		adm := acceso.TieneRol(sesion.Roles, acceso.RolAdministrador)
		q := r.URL.Query()
		b, err := revisores.Repo.Bandeja(r.Context(), r.PathValue("procesoId"), sesion.Usuario, adm, q.Get("estado"), q.Get("cursor"))
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		EscribirJSON(w, http.StatusOK, b)
	})
	detalleAsignado := func(w http.ResponseWriter, r *http.Request, a casosdeuso.AccionExpediente) {
		d, err := revisores.Repo.Detalle(r.Context(), a)
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("ETag", strconv.Quote(strconv.Itoa(d.Version)))
		EscribirJSON(w, http.StatusOK, d)
	}
	s.Ruta("GET "+detalle, acceso.AccionRevisarInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, _ := accionDocumental(s, w, r, "CONSULTAR_REVISION_INSCRIPCION", false)
		detalleAsignado(w, r, a)
	})
	s.Ruta("PUT "+detalle+"/revision", acceso.AccionRevisarInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "REVISAR_PDF_INSCRIPCION", true)
		if !ok {
			return
		}
		var v casosdeuso.Revision
		if err := LeerJSON(r, &v); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		if err := revisores.Registrar(r.Context(), a, v); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		detalleAsignado(w, r, a)
	}, RutaIdempotenciaPropia)
	s.Ruta("POST "+detalle+"/devolucion", acceso.AccionRevisarInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "DEVOLVER_INSCRIPCION", true)
		if !ok {
			return
		}
		if err := revisores.Repo.Devolver(r.Context(), a); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		detalleAsignado(w, r, a)
	}, RutaIdempotenciaPropia)
	s.Ruta("POST "+detalle+"/dictamen", acceso.AccionRevisarInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "DICTAMINAR_INSCRIPCION", true)
		if !ok {
			return
		}
		var v casosdeuso.Decision
		if err := LeerJSON(r, &v); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		if err := revisores.Dictaminar(r.Context(), a, v); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		detalleAsignado(w, r, a)
	}, RutaIdempotenciaPropia)
	s.Ruta("POST "+detalle+"/reasignacion", acceso.AccionReasignarInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "REASIGNAR_REVISION_INSCRIPCION", true)
		if !ok {
			return
		}
		var v casosdeuso.Reasignacion
		if err := LeerJSON(r, &v); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		item, err := revisores.Reasignar(r.Context(), a, v)
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("ETag", strconv.Quote(item.Version))
		EscribirJSON(w, http.StatusOK, casosdeuso.Bandeja{Items: []casosdeuso.EntradaBandeja{item}})
	}, RutaIdempotenciaPropia)
}
