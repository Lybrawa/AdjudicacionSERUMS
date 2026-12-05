package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"serums/backend/internal/acceso"
	"serums/backend/internal/carga"
	"serums/backend/internal/correccion"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
)

// LimiteCampoDocumento es el tamaño máximo de cada campo de texto de un multipart con documento
// (los datos de una resolución pueden traer hasta 5000 cambios).
const LimiteCampoDocumento = 1 << 20

// leerDocumento lee un multipart/form-data con un PDF en el campo dado (hasta 10 MB) y sus campos
// de texto. El documento es nil si el campo no vino.
func leerDocumento(w http.ResponseWriter, r *http.Request, campoArchivo string) (*correccion.Documento, map[string]string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, correccion.TamanoMaximoDocumento+8*LimiteCampoDocumento)
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, nil, proceso.NuevoRechazo(http.StatusBadRequest, "DATOS_INVALIDOS", "Envíe el formulario como multipart/form-data")
	}
	var doc *correccion.Documento
	campos := map[string]string{}
	for {
		parte, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		if parte.FormName() != campoArchivo {
			valor, excede, err := carga.LeerLimitado(parte, LimiteCampoDocumento)
			if err != nil {
				return nil, nil, err
			}
			if excede {
				return nil, nil, proceso.NuevoRechazo(http.StatusBadRequest, "DATOS_INVALIDOS",
					"El campo "+parte.FormName()+" supera el tamaño máximo")
			}
			campos[parte.FormName()] = string(valor)
			continue
		}
		if doc != nil {
			_, _ = io.Copy(io.Discard, parte)
			continue
		}
		doc = &correccion.Documento{Nombre: parte.FileName()}
		contenido, excede, err := carga.LeerLimitado(parte, correccion.TamanoMaximoDocumento)
		if err != nil {
			return nil, nil, err
		}
		if excede {
			resto, err := io.Copy(io.Discard, parte)
			if err != nil {
				return nil, nil, err
			}
			doc.Tamano = correccion.TamanoMaximoDocumento + 1 + resto
			continue
		}
		doc.Contenido, doc.Tamano = contenido, int64(len(contenido))
	}
	return doc, campos, nil
}

func datosResolucion(campos map[string]string) (correccion.EntradaResolucion, error) {
	var in correccion.EntradaResolucion
	dec := json.NewDecoder(strings.NewReader(campos["datos"]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return in, proceso.NuevoRechazo(http.StatusBadRequest, "DATOS_INVALIDOS",
			"El campo datos debe ser el JSON de la resolución: "+err.Error())
	}
	return in, nil
}

// enmascarar indica si la sesión ve el número de documento enmascarado (Administrador funcional).
func enmascarar(r *http.Request) bool {
	roles := quienDe(r).Roles
	return !acceso.TieneRol(roles, acceso.RolAprobador) && !acceso.TieneRol(roles, acceso.RolAuditor)
}

// registrarCorreccion añade las rutas de la historia 7 (T146 a T148).
func (s *Servidor) registrarCorreccion() {
	pool := s.Dep.Pool
	svc := &correccion.Servicio{Pool: pool, Cifrador: s.Dep.Cifrador, Antivirus: s.Dep.Antivirus}

	s.Ruta("GET /procesos/{procesoId}/resoluciones", acceso.AccionResolucionConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionResolucionConsultar), "proceso", id)
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		rs, err := correccion.ListarResoluciones(r.Context(), pool, id)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		if rs == nil {
			rs = []*correccion.Resolucion{}
		}
		EscribirJSON(w, http.StatusOK, rs)
	})

	s.Ruta("POST /procesos/{procesoId}/resoluciones", acceso.AccionResolucionRegistrar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, correccion.AccionRegistrarResolucion, "proceso", id)
		doc, campos, err := leerDocumento(w, r, "documento")
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		in, err := datosResolucion(campos)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		res, err := svc.Registrar(r.Context(), id, in, doc, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusCreated, res)
	}, RutaDocumento)

	s.Ruta("GET /resoluciones/{resolucionId}", acceso.AccionResolucionConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("resolucionId")
		res, err := correccion.ObtenerResolucion(r.Context(), pool, id)
		if err != nil {
			ResponderError(w, r, pool, err, EntradaDe(r, string(acceso.AccionResolucionConsultar), "resolucion", id))
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	})

	s.Ruta("PUT /resoluciones/{resolucionId}", acceso.AccionResolucionRegistrar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("resolucionId")
		e := EntradaDe(r, correccion.AccionActualizarResolucion, "resolucion", id)
		doc, campos, err := leerDocumento(w, r, "documento")
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		in, err := datosResolucion(campos)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		res, err := svc.Actualizar(r.Context(), id, in, doc, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, res)
	}, RutaDocumento)

	s.Ruta("GET /resoluciones/{resolucionId}/documento", acceso.AccionResolucionConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("resolucionId")
		e := EntradaDe(r, carga.AccionDescargar, "resolucion", id)
		a, err := svc.DescargarDocumento(r.Context(), id, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		nombre := strings.Map(func(c rune) rune {
			if c == '"' || c == '\\' || c < 32 {
				return '_'
			}
			return c
		}, a.Nombre)
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(a.Contenido) // #nosec G705 -- descarga attachment application/pdf; nosniff y CSP default-src 'none' globales
	})

	s.Ruta("GET /procesos/{procesoId}/reaperturas", acceso.AccionReaperturaConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionReaperturaConsultar), "proceso", id)
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		xs, err := correccion.ListarReaperturas(r.Context(), pool, id)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		if xs == nil {
			xs = []*correccion.Reapertura{}
		}
		EscribirJSON(w, http.StatusOK, xs)
	})

	s.Ruta("POST /procesos/{procesoId}/reaperturas", acceso.AccionReaperturaSolicitar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, correccion.AccionSolicitar, "proceso", id)
		var cuerpo struct {
			ResolucionID string `json:"resolucion_id"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		x, err := svc.Solicitar(r.Context(), id, cuerpo.ResolucionID, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusCreated, x)
	})

	s.Ruta("POST /reaperturas/{reaperturaId}/confirmar", acceso.AccionReaperturaDecidir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("reaperturaId")
		e := EntradaDe(r, correccion.AccionConfirmar, "reapertura", id)
		x, err := correccion.ObtenerReapertura(r.Context(), pool, id)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		visto, ok := numeroIfMatch(r)
		if !ok {
			ResponderError(w, r, pool, proceso.NuevoRechazo(http.StatusPreconditionFailed, "PRECONDICION_FALLIDA",
				"Falta la cabecera If-Match con la versión del proceso que se estaba viendo"), e)
			return
		}
		// FR-072: antes de reabrir se verifican las huellas vigentes.
		if x.Estado == correccion.Solicitada {
			if err := s.Integridad.VerificarAntesDe(r.Context(), x.ProcesoID, integridad.PasoConfirmarReapertura); err != nil {
				ResponderError(w, r, pool, err, e)
				return
			}
		}
		x, err = svc.Confirmar(r.Context(), id, visto, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, x)
	})

	s.Ruta("POST /reaperturas/{reaperturaId}/rechazar", acceso.AccionReaperturaDecidir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("reaperturaId")
		e := EntradaDe(r, correccion.AccionRechazar, "reapertura", id)
		var cuerpo struct {
			Motivo string `json:"motivo"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		x, err := svc.Rechazar(r.Context(), id, cuerpo.Motivo, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, x)
	})

	s.Ruta("POST /reaperturas/{reaperturaId}/cancelar", acceso.AccionReaperturaDecidir, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("reaperturaId")
		e := EntradaDe(r, correccion.AccionCancelar, "reapertura", id)
		doc, campos, err := leerDocumento(w, r, "documento")
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		x, err := svc.Cancelar(r.Context(), id, campos["motivo"], doc, e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, x)
	}, RutaDocumento)

	s.Ruta("GET /reaperturas/{reaperturaId}/informe-cambios", acceso.AccionReaperturaConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("reaperturaId")
		inf, err := correccion.InformeDe(r.Context(), pool, id, enmascarar(r))
		if err != nil {
			ResponderError(w, r, pool, err, EntradaDe(r, string(acceso.AccionReaperturaConsultar), "reapertura", id))
			return
		}
		EscribirJSON(w, http.StatusOK, inf)
	})
}
