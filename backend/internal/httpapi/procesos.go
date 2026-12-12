package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"serums/backend/internal/acceso"
	"serums/backend/internal/proceso"
)

// ProcesoJSON es el esquema Proceso del contrato.
type ProcesoJSON struct {
	ID        string    `json:"id"`
	Anio      int       `json:"anio"`
	Periodo   string    `json:"periodo"`
	Nombre    string    `json:"nombre"`
	Estado    string    `json:"estado"`
	Version   int       `json:"version"`
	CreadoPor string    `json:"creado_por"`
	CreadoEn  time.Time `json:"creado_en"`
}

func procesoJSON(p *proceso.Proceso) ProcesoJSON {
	return ProcesoJSON{ID: p.ID, Anio: p.Anio, Periodo: p.Periodo, Nombre: p.Nombre(), Estado: p.Estado,
		Version: p.Version, CreadoPor: p.CreadoPor, CreadoEn: p.CreadoEn.UTC()}
}

// registrarProcesos añade las rutas de la historia 1 (T061).
func (s *Servidor) registrarProcesos() {
	rech := s.Dep.Servicios.Rechazos

	s.Ruta("GET /procesos", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		lista, err := s.Dep.Servicios.Procesos.Listar(r.Context())
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionProcesoConsultar), "proceso", ""))
			return
		}
		out := make([]ProcesoJSON, 0, len(lista))
		for _, p := range lista {
			out = append(out, procesoJSON(p))
		}
		EscribirJSON(w, http.StatusOK, out)
	})

	s.Ruta("POST /procesos", acceso.AccionProcesoCrear, func(w http.ResponseWriter, r *http.Request) {
		e := EntradaDe(r, proceso.AccionCrear, "proceso", "")
		var cuerpo struct {
			Anio    int    `json:"anio"`
			Periodo string `json:"periodo"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		e.Detalle = map[string]any{"anio": cuerpo.Anio, "periodo": cuerpo.Periodo}
		p, err := s.Dep.Servicios.Procesos.Crear(r.Context(), cuerpo.Anio, cuerpo.Periodo, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusCreated, procesoJSON(p))
	})

	s.Ruta("GET /procesos/{procesoId}", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Dep.Servicios.Procesos.Obtener(r.Context(), r.PathValue("procesoId"))
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionProcesoConsultar), "proceso", r.PathValue("procesoId")))
			return
		}
		EscribirJSON(w, http.StatusOK, procesoJSON(p))
	})

	s.Ruta("GET /procesos/{procesoId}/preparacion", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		faltantes, err := s.Dep.Servicios.Procesos.Preparacion(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionProcesoConsultar), "proceso", id))
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"puede_cerrarse": len(faltantes) == 0, "faltantes": faltantes})
	})

	s.Ruta("GET /claves-regla", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		claves, err := s.Dep.Servicios.Procesos.ClavesRegla(r.Context())
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionProcesoConsultar), "clave_regla", ""))
			return
		}
		EscribirJSON(w, http.StatusOK, claves)
	})

	s.Ruta("GET /hitos-cronograma", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		hitos, err := s.Dep.Servicios.Procesos.HitosCatalogo(r.Context())
		if err != nil {
			ResponderError(w, r, rech, err, EntradaDe(r, string(acceso.AccionProcesoConsultar), "hito_catalogo", ""))
			return
		}
		EscribirJSON(w, http.StatusOK, hitos)
	})

	s.Ruta("GET /procesos/{procesoId}/configuracion", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionProcesoConsultar), "proceso", id)
		c, err := s.Dep.Servicios.Procesos.Configuracion(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, c)
	})

	s.Ruta("PUT /procesos/{procesoId}/configuracion", acceso.AccionConfiguracionGuardar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, proceso.AccionGuardarConfiguracion, "proceso", id)
		visto, ok := numeroIfMatch(r)
		if !ok {
			ResponderError(w, r, rech, proceso.Precondicion("PRECONDICION_FALLIDA",
				"Falta la cabecera If-Match con el número de la versión que se estaba viendo (0 si no hay ninguna)"), e)
			return
		}
		var entrada proceso.ConfiguracionEntrada
		if err := LeerJSON(r, &entrada); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		c, err := s.Dep.Servicios.Procesos.GuardarConfiguracion(r.Context(), id, entrada, visto, e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusCreated, c)
	})

	s.Ruta("GET /procesos/{procesoId}/configuracion/versiones", acceso.AccionProcesoConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionProcesoConsultar), "proceso", id)
		vs, err := s.Dep.Servicios.Procesos.Versiones(r.Context(), id)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, vs)
	})
}

// numeroIfMatch lee If-Match como número de versión; acepta "3", 3 y W/"3".
func numeroIfMatch(r *http.Request) (int, bool) {
	v := strings.TrimSpace(r.Header.Get("If-Match"))
	v = strings.Trim(strings.TrimPrefix(v, "W/"), `"`)
	n, err := strconv.Atoi(v)
	return n, err == nil && n >= 0
}
