package httpapi

import (
	"net/http"
	"strconv"

	"serums/backend/internal/acceso"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/proceso"
)

func RegistrarPostulantes(s *Servidor, postulantes casosdeuso.Postulantes) {
	s.Ruta("GET /inscripcion/mis-procesos", acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		lista, err := postulantes.Repo.MisProcesos(r.Context(), usuarioDeSesion(r))
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		EscribirJSON(w, http.StatusOK, lista)
	})
	const perfil = "/procesos/{procesoId}/inscripcion/perfil"
	const expediente = "/procesos/{procesoId}/mi-expediente"
	s.Ruta("GET "+perfil, acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		p, err := postulantes.Perfil(r.Context(), id, usuarioDeSesion(r))
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		EscribirJSON(w, http.StatusOK, p)
	})
	s.Ruta("GET "+expediente, acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		b, err := postulantes.Borrador(r.Context(), r.PathValue("procesoId"), usuarioDeSesion(r))
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		responderBorrador(w, b)
	})
	s.Ruta("PUT "+expediente, acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		var version int
		if r.Header.Get("If-None-Match") != "*" || r.Header.Get("If-Match") != "" {
			v, ok := numeroIfMatch(r)
			if !ok || v < 1 || r.Header.Get("If-None-Match") != "" {
				responderBorradorError(s, w, r, proceso.Precondicion("PRECONDICION_FALLIDA", "Indique If-None-Match al crear o If-Match para editar"))
				return
			}
			version = v
		}
		var d casosdeuso.Datos
		if err := LeerJSON(r, &d); err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		b, err := postulantes.Guardar(r.Context(), r.PathValue("procesoId"), usuarioDeSesion(r), d, version, r.Header.Get("Idempotency-Key"))
		if err != nil {
			responderBorradorError(s, w, r, err)
			return
		}
		responderBorrador(w, b)
	}, RutaIdempotenciaPropia)
}

func responderBorrador(w http.ResponseWriter, b casosdeuso.Borrador) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("ETag", strconv.Quote(strconv.Itoa(b.Version)))
	estado := "BORRADOR"
	archivos := b.Archivos
	if archivos == nil {
		archivos = []casosdeuso.Archivo{}
	}
	recibos := []casosdeuso.Recepcion{}
	pendientes := []string{}
	if b.Recepcion != nil {
		estado = "INSCRITO"
		recibos = append(recibos, *b.Recepcion)
		pendientes = append(pendientes, b.Pendientes...)
	}
	obs := b.Observaciones
	if obs == nil {
		obs = []casosdeuso.Revision{}
	}
	if len(obs) > 0 {
		estado = "OBSERVADO"
	}
	if b.Constancia != nil {
		estado = "SUBSANADO"
		recibos = append(recibos, *b.Constancia)
	}
	if b.Dictamen.Resultado != "" {
		estado = b.Dictamen.Resultado
	}
	respuesta := map[string]any{
		"expedienteId": b.ID, "profesion": b.Datos.Profesion, "estado": estado,
		"archivos": archivos, "pendientes": pendientes, "observaciones": obs,
		"recepciones": recibos, "contacto": b.Datos,
	}
	if b.Dictamen.Causal != "" {
		respuesta["causal"] = b.Dictamen.Causal
	}
	if b.Dictamen.PPP != "" {
		respuesta["ppp"] = b.Dictamen.PPP
	}
	if b.VentanaSubsanacion != nil {
		respuesta["ventanaSubsanacion"] = b.VentanaSubsanacion
		respuesta["puedeSubsanar"] = b.PuedeSubsanar
		if len(b.Reemplazos) > 0 {
			respuesta["reemplazos"] = b.Reemplazos
		}
	}
	EscribirJSON(w, http.StatusOK, respuesta)
}

func responderBorradorError(s *Servidor, w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Cache-Control", "no-store")
	e := EntradaDe(r, string(acceso.AccionBorradorInscripcion), "proceso", r.PathValue("procesoId"))
	ResponderError(w, r, s.Dep.Servicios.Rechazos, err, e)
}
