package httpapi

import (
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"serums/backend/internal/acceso"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/httpapi/problema"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/proceso"
)

func RegistrarDocumentosInscripcion(s *Servidor, d casosdeuso.Documentos) {
	const ruta = "/procesos/{procesoId}/expedientes/{expedienteId}"
	s.Ruta("GET "+ruta+"/archivos/{documentoId}", acceso.AccionLeerPDFInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, _ := accionDocumental(s, w, r, "DESCARGAR_PDF_INSCRIPCION", false)
		roles := acceso.SesionDe(r.Context()).Roles
		pdf, err := d.Repo.Archivo(r.Context(), a, r.PathValue("documentoId"), acceso.TieneRol(roles, acceso.RolPostulante), acceso.TieneRol(roles, acceso.RolRevisor))
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=serums-documento.pdf")
		_, _ = w.Write(pdf) // #nosec G705 -- descarga attachment application/pdf; nosniff y CSP default-src 'none' globales
	})
	s.Ruta("PUT "+ruta+"/documentos/{tipo}", acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "ADJUNTAR_PDF_INSCRIPCION", true)
		if !ok {
			return
		}
		tipo, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || tipo != "application/pdf" {
			problema.Simple(w, http.StatusUnsupportedMediaType, "TIPO_INVALIDO", "Envíe un archivo application/pdf")
			return
		}
		archivo, version, err := d.Adjuntar(r.Context(), a, r.PathValue("tipo"), r.Body)
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("ETag", strconv.Quote(strconv.Itoa(version)))
		EscribirJSON(w, http.StatusOK, archivo)
	}, RutaArchivo, RutaIdempotenciaPropia)
	s.Ruta("POST "+ruta+"/confirmacion", acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "CONFIRMAR_INSCRIPCION", true)
		if !ok {
			return
		}
		var c casosdeuso.Confirmacion
		if err := LeerJSON(r, &c); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		recibo, version, err := d.Confirmar(r.Context(), a, c)
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("ETag", strconv.Quote(strconv.Itoa(version)))
		EscribirJSON(w, http.StatusOK, recibo)
	}, RutaIdempotenciaPropia)
	s.Ruta("POST "+ruta+"/subsanacion", acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "SUBSANAR_INSCRIPCION", true)
		if !ok {
			return
		}
		var envio struct {
			Documentos []string `json:"documentos"`
		}
		if err := LeerJSON(r, &envio); err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		recibo, version, err := d.Repo.Subsanar(r.Context(), a, envio.Documentos)
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("ETag", strconv.Quote(strconv.Itoa(version)))
		EscribirJSON(w, http.StatusOK, recibo)
	}, RutaIdempotenciaPropia)
	s.Ruta("GET "+ruta+"/cargos/{recepcionId}", acceso.AccionBorradorInscripcion, func(w http.ResponseWriter, r *http.Request) {
		a, ok := accionDocumental(s, w, r, "DESCARGAR_CARGO_INSCRIPCION", false)
		if !ok {
			return
		}
		b, err := d.Repo.Cargo(r.Context(), a, r.PathValue("recepcionId"))
		if err != nil {
			errorDocumental(s, w, r, err, a)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="cargo-serums.pdf"`)
		_, _ = w.Write(b) // #nosec G705 -- descarga attachment application/pdf generado por el servidor; nosniff y CSP default-src 'none' globales
	})
}

func accionDocumental(s *Servidor, w http.ResponseWriter, r *http.Request, accion string, escritura bool) (casosdeuso.AccionExpediente, bool) {
	w.Header().Set("Cache-Control", "no-store")
	id := r.PathValue("expedienteId")
	a := casosdeuso.AccionExpediente{Proceso: r.PathValue("procesoId"), Expediente: id,
		Actor: EntradaDe(r, accion, "expediente", id)}
	if !escritura {
		return a, true
	}
	version, ok := numeroIfMatch(r)
	if !ok || version < 1 {
		errorDocumental(s, w, r, proceso.Precondicion("PRECONDICION_FALLIDA", "Indique la versión del expediente"), a)
		return a, false
	}
	a.Clave = r.Header.Get("Idempotency-Key")
	if strings.TrimSpace(a.Clave) == "" || len(a.Clave) > 100 {
		errorDocumental(s, w, r, proceso.PeticionInvalida("IDEMPOTENCIA_INVALIDA", "Indique una Idempotency-Key de hasta 100 caracteres"), a)
		return a, false
	}
	a.Version = version
	return a, true
}

func errorDocumental(s *Servidor, w http.ResponseWriter, r *http.Request, err error, a casosdeuso.AccionExpediente) {
	switch {
	case errors.Is(err, antivirus.ErrNoDisponible):
		problema.Simple(w, http.StatusServiceUnavailable, "ANTIVIRUS_NO_DISPONIBLE", "El antivirus no respondió. Reintente la carga.")
	case errors.Is(err, casosdeuso.ErrCustodia):
		problema.Simple(w, http.StatusServiceUnavailable, "CUSTODIA_NO_DISPONIBLE", "Falta confirmar una de las copias. Reintente.")
	case errors.Is(err, casosdeuso.ErrFirma):
		problema.Simple(w, http.StatusServiceUnavailable, "FIRMA_NO_DISPONIBLE", "El cargo aún no está disponible. Reintente.")
	default:
		ResponderError(w, r, s.Dep.Servicios.Rechazos, err, a.Actor)
	}
}
