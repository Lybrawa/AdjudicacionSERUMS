package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/acceso"
	"serums/backend/internal/carga"
	"serums/backend/internal/proceso"
)

// registrarCargas añade GET /cargas/{cargaId}/reporte (FR-012, FR-037).
func (s *Servidor) registrarCargas() {
	pool := s.Dep.Pool

	s.Ruta("GET /cargas/{cargaId}/reporte", acceso.AccionReporteConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("cargaId")
		e := EntradaDe(r, string(acceso.AccionReporteConsultar), "carga", id)
		noExiste := proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La carga no existe")
		if !proceso.EsUUID(id) {
			ResponderError(w, r, pool, noExiste, e)
			return
		}
		var institucion *string
		err := pool.QueryRow(r.Context(), "SELECT institucion_id FROM carga WHERE id = $1", id).Scan(&institucion)
		if errors.Is(err, pgx.ErrNoRows) {
			ResponderError(w, r, pool, noExiste, e)
			return
		}
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		// Una institución ofertante solo ve los reportes de sus propias cargas (R-11).
		if ses := acceso.SesionDe(r.Context()); ses != nil && acceso.TieneRol(ses.Roles, acceso.RolInstitucion) &&
			!acceso.TieneRol(ses.Roles, acceso.RolAdministrador) && (institucion == nil || *institucion != ses.InstitucionID) {
			ResponderError(w, r, pool, proceso.NuevoRechazo(http.StatusForbidden, "PERMISO_DENEGADO",
				"Solo puede ver los reportes de las cargas de su institución"), e)
			return
		}
		filas, err := pool.Query(r.Context(), `SELECT fila, columna, valor, codigo_motivo, motivo FROM carga_error
			WHERE carga_id = $1 ORDER BY fila NULLS FIRST, id`, id)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		errores, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (carga.ErrorFila, error) {
			var x carga.ErrorFila
			err := f.Scan(&x.Fila, &x.Columna, &x.Valor, &x.Codigo, &x.Motivo)
			return x, err
		})
		if err != nil {
			ResponderError(w, r, pool, err, e)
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
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		q := r.URL.Query()
		cargas, total, err := carga.ListarCargas(r.Context(), pool, id, q.Get("tipo"), q.Get("estado"), pagina, tamano, quienDe(r))
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"total": total, "elementos": cargas})
	})

	s.Ruta("GET /cargas/{cargaId}/archivo", acceso.AccionArchivoDescargar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("cargaId")
		e := EntradaDe(r, carga.AccionDescargar, "carga", id)
		archivo, err := carga.DescargarArchivo(r.Context(), pool, s.Dep.Cifrador, id, quienDe(r), &e)
		if err != nil {
			ResponderError(w, r, pool, err, e)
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
