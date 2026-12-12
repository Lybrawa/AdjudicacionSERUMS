package httpapi

import (
	"net/http"
	"strings"

	"serums/backend/internal/acceso"
	"serums/backend/internal/carga"
	cargacu "serums/backend/internal/carga/casosdeuso"
)

// registrarCargas añade GET /cargas/{cargaId}/reporte (FR-012, FR-037).
func (s *Servidor) registrarCargas() {
	rech := s.Dep.Servicios.Rechazos

	s.Ruta("GET /cargas/{cargaId}/reporte", acceso.AccionReporteConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("cargaId")
		e := EntradaDe(r, string(acceso.AccionReporteConsultar), "carga", id)
		errores, err := s.Dep.Servicios.Cargas.ReporteErrores(r.Context(), id, quienDe(r))
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="reporte-`+id+`.csv"`)
		w.Header().Set("Cache-Control", "no-store")
		_ = carga.EscribirReporte(w, errores)
	})

	s.Ruta("GET /procesos/{procesoId}/cargas", acceso.AccionCargasConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionCargasConsultar), "proceso", id)
		pagina, tamano, ok := paginacion(w, r, s, e)
		if !ok {
			return
		}
		if _, err := s.Dep.Servicios.Procesos.Obtener(r.Context(), id); err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		q := r.URL.Query()
		cargas, total, err := s.Dep.Servicios.Cargas.Listar(r.Context(), cargacu.Filtro{ProcesoID: id, Tipo: q.Get("tipo"), Estado: q.Get("estado"),
			Pagina: pagina, Tamano: tamano}, quienDe(r))
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"total": total, "elementos": cargas})
	})

	s.Ruta("GET /cargas/{cargaId}/archivo", acceso.AccionArchivoDescargar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("cargaId")
		e := EntradaDe(r, carga.AccionDescargar, "carga", id)
		archivo, err := s.Dep.Servicios.Cargas.Descargar(r.Context(), id, quienDe(r), &e)
		if err != nil {
			ResponderError(w, r, rech, err, e)
			return
		}
		nombre := strings.Map(func(c rune) rune {
			if c == '"' || c == '\\' || c < 32 {
				return '_'
			}
			return c
		}, archivo.Nombre)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(archivo.Contenido) // #nosec G705 -- descarga attachment octet-stream con nosniff
	})
}
