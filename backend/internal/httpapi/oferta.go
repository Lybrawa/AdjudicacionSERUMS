package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"serums/backend/internal/acceso"
	"serums/backend/internal/carga"
	"serums/backend/internal/oferta"
	ofertacu "serums/backend/internal/oferta/casosdeuso"
	"serums/backend/internal/proceso"
)

// LimiteCuerpoArchivo corta peticiones de archivo desproporcionadas; hasta aquí se lee el archivo
// para registrar su tamaño aunque supere los 20 MB.
const LimiteCuerpoArchivo = 100 << 20

// ArchivoSubido es el campo "archivo" de un multipart/form-data y sus campos de texto.
type ArchivoSubido struct {
	Nombre    string
	Contenido []byte // nil si supera carga.TamanoMaximo
	Tamano    int64
	Campos    map[string]string
}

// LeerArchivo lee el campo "archivo" sin cargar en memoria más de 20 MB (RN-024) y los campos de
// texto del formulario (hasta 1 KB cada uno), vengan antes o después del archivo.
func LeerArchivo(w http.ResponseWriter, r *http.Request) (*ArchivoSubido, error) {
	r.Body = http.MaxBytesReader(w, r.Body, LimiteCuerpoArchivo)
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, proceso.PeticionInvalida("DATOS_INVALIDOS", "Envíe el archivo como multipart/form-data")
	}
	var a *ArchivoSubido
	campos := map[string]string{}
	for {
		parte, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if parte.FormName() != "archivo" {
			valor, excede, err := carga.LeerLimitado(parte, 1024)
			if err != nil {
				return nil, err
			}
			if !excede {
				campos[parte.FormName()] = string(valor)
			}
			_, _ = io.Copy(io.Discard, parte)
			continue
		}
		if a != nil {
			_, _ = io.Copy(io.Discard, parte)
			continue
		}
		a = &ArchivoSubido{Nombre: parte.FileName()}
		contenido, excede, err := carga.LeerLimitado(parte, carga.TamanoMaximo)
		if err != nil {
			return nil, err
		}
		if excede {
			resto, err := io.Copy(io.Discard, parte)
			if err != nil {
				return nil, err
			}
			a.Tamano = carga.TamanoMaximo + 1 + resto
			continue
		}
		a.Contenido, a.Tamano = contenido, int64(len(contenido))
		if a.Contenido == nil {
			a.Contenido = []byte{}
		}
	}
	if a == nil {
		return nil, proceso.PeticionInvalida("DATOS_INVALIDOS", "Falta el campo archivo")
	}
	a.Campos = campos
	return a, nil
}

// maxPlazasPorPagina es el tope de filas de una página de plazas (toda la oferta de una vez).
const maxPlazasPorPagina = 50_000

func entero(r *http.Request, nombre string, defecto, min, max int) (int, bool) {
	v := r.URL.Query().Get(nombre)
	if v == "" {
		return defecto, true
	}
	n, err := strconv.Atoi(v)
	return n, err == nil && n >= min && n <= max
}

// registrarOferta añade las rutas de la historia 2 (T075).
func (s *Servidor) registrarOferta() {
	rech := s.Dep.Servicios.Rechazos
	servicio := s.Dep.Servicios.Oferta

	s.Ruta("POST /procesos/{procesoId}/oferta/cargas", acceso.AccionOfertaCargar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, oferta.AccionCargar, "proceso", id)
		visto, ok := numeroIfMatch(r)
		if !ok {
			ResponderError(w, r, rech, proceso.Precondicion("PRECONDICION_FALLIDA",
				"Falta la cabecera If-Match con la versión del proceso que se estaba viendo"), e)
			return
		}
		institucion, ok := institucionPropia(r)
		if !ok {
			ResponderError(w, r, rech, sinInstitucion(), e)
			return
		}
		archivo, err := LeerArchivo(w, r)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		res, err := servicio.Cargar(r.Context(), ofertacu.Entrada{ProcesoID: id, VersionVista: visto,
			NombreArchivo: archivo.Nombre, Contenido: archivo.Contenido, Tamano: archivo.Tamano, Auditoria: e,
			Institucion: institucion})
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		status := http.StatusCreated
		if !res.Aceptada() {
			status = http.StatusUnprocessableEntity
		}
		EscribirJSON(w, status, res)
	}, RutaArchivo)

	s.Ruta("GET /procesos/{procesoId}/oferta", acceso.AccionOfertaConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionOfertaConsultar), "proceso", id)
		if _, err := s.Dep.Servicios.Procesos.Obtener(r.Context(), id); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		ambito := oferta.AmbitoNacional
		if institucion, ok := institucionPropia(r); !ok {
			ResponderError(w, r, rech, sinInstitucion(), e)
			return
		} else if institucion != "" {
			ambito = institucion // una institución ve su carga parcial, nunca la nacional (FR-033)
		}
		v, err := servicio.Vigente(r.Context(), id, ambito)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, v)
	})

	s.Ruta("GET /procesos/{procesoId}/oferta/versiones", acceso.AccionOfertaConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionOfertaConsultar), "proceso", id)
		if _, err := s.Dep.Servicios.Procesos.Obtener(r.Context(), id); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		ambito := r.URL.Query().Get("ambito")
		institucion, ok := institucionPropia(r)
		switch {
		case !ok:
			ResponderError(w, r, rech, sinInstitucion(), e)
			return
		case institucion != "" && ambito == "":
			ambito = institucion
		case institucion != "" && ambito != institucion:
			ResponderError(w, r, rech, proceso.Prohibido("PERMISO_DENEGADO",
				"Solo puede consultar las versiones de la oferta de su institución"), e)
			return
		case ambito == "":
			ambito = oferta.AmbitoNacional
		}
		vs, err := servicio.Versiones(r.Context(), id, ambito)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, vs)
	})

	s.Ruta("POST /procesos/{procesoId}/oferta/versiones/{versionId}/aprobar", acceso.AccionOfertaDecidir, func(w http.ResponseWriter, r *http.Request) {
		id, versionID := r.PathValue("procesoId"), r.PathValue("versionId")
		e := EntradaDe(r, oferta.AccionAprobar, "oferta_version", versionID)
		e.Detalle = map[string]any{"proceso_id": id}
		var cuerpo struct {
			Resolucion string `json:"resolucion"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		v, err := servicio.Aprobar(r.Context(), id, versionID, cuerpo.Resolucion, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, v)
	})

	s.Ruta("POST /procesos/{procesoId}/oferta/versiones/{versionId}/devolver", acceso.AccionOfertaDecidir, func(w http.ResponseWriter, r *http.Request) {
		id, versionID := r.PathValue("procesoId"), r.PathValue("versionId")
		e := EntradaDe(r, oferta.AccionDevolver, "oferta_version", versionID)
		e.Detalle = map[string]any{"proceso_id": id}
		var cuerpo struct {
			Observaciones string `json:"observaciones"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		v, err := servicio.Devolver(r.Context(), id, versionID, cuerpo.Observaciones, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, v)
	})

	s.Ruta("GET /procesos/{procesoId}/oferta/versiones/{versionId}/plazas", acceso.AccionOfertaConsultar, func(w http.ResponseWriter, r *http.Request) {
		id, versionID := r.PathValue("procesoId"), r.PathValue("versionId")
		e := EntradaDe(r, string(acceso.AccionOfertaConsultar), "oferta_version", versionID)
		pagina, ok1 := entero(r, "pagina", 1, 1, 1_000_000)
		// 002: la oferta se pide entera para buscar, filtrar y ordenar en el navegador (FR-021a,
		// FR-022); de ahí el tope de 50 000 filas, por encima de las 40 000 de la tabla más grande.
		tamano, ok2 := entero(r, "tamano", 50, 1, maxPlazasPorPagina)
		if !ok1 || !ok2 {
			ResponderError(w, r, rech, proceso.PeticionInvalida("DATOS_INVALIDOS",
				"pagina debe ser ≥ 1 y tamano entre 1 y 50000"), e)
			return
		}
		institucion, ok := institucionPropia(r)
		if !ok {
			ResponderError(w, r, rech, sinInstitucion(), e)
			return
		}
		q := r.URL.Query()
		plazas, total, err := servicio.Plazas(r.Context(), id, versionID, ofertacu.FiltroPlazas{Profesion: q.Get("profesion"),
			Institucion: q.Get("institucion"), Propia: institucion, Pagina: pagina, Tamano: tamano})
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"total": total, "elementos": plazas})
	})

	s.Ruta("GET /procesos/{procesoId}/oferta/instituciones", acceso.AccionOfertaAvance, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionOfertaAvance), "proceso", id)
		if _, err := s.Dep.Servicios.Procesos.Obtener(r.Context(), id); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		avance, err := servicio.Avance(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, avance)
	})

	s.Ruta("POST /procesos/{procesoId}/oferta/consolidar", acceso.AccionOfertaConsolidar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, oferta.AccionConsolidar, "proceso", id)
		visto, ok := numeroIfMatch(r)
		if !ok {
			ResponderError(w, r, rech, proceso.Precondicion("PRECONDICION_FALLIDA",
				"Falta la cabecera If-Match con la versión del proceso que se estaba viendo"), e)
			return
		}
		c, err := servicio.Consolidar(r.Context(), id, visto, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusCreated, c)
	})
}

// institucionPropia devuelve la institución a la que se acota la sesión ("" si actúa con un rol
// interno). ok es false si es una institución ofertante sin institución asignada.
func institucionPropia(r *http.Request) (string, bool) {
	s := acceso.SesionDe(r.Context())
	if s == nil || !acceso.AcotadoAInstitucion(s.Roles) {
		return "", true
	}
	return s.InstitucionID, s.InstitucionID != ""
}

func sinInstitucion() error {
	return proceso.Prohibido("PERMISO_DENEGADO",
		"Su usuario de institución ofertante no tiene una institución asignada")
}
