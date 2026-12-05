package httpapi

import (
	"net/http"

	"serums/backend/internal/acceso"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/padron"
	"serums/backend/internal/proceso"
)

// quienDe devuelve la identidad de la sesión para las reglas que dependen del rol.
func quienDe(r *http.Request) carga.Quien {
	if s := acceso.SesionDe(r.Context()); s != nil {
		return carga.Quien{Usuario: s.Usuario, Roles: s.Roles, InstitucionID: s.InstitucionID}
	}
	return carga.Quien{}
}

// paginacion lee pagina y tamano; si son inválidos responde 400 y devuelve ok = false.
func paginacion(w http.ResponseWriter, r *http.Request, s *Servidor, e auditoria.Entrada) (int, int, bool) {
	pagina, ok1 := entero(r, "pagina", 1, 1, 1_000_000)
	tamano, ok2 := entero(r, "tamano", 50, 1, 200)
	if !ok1 || !ok2 {
		ResponderError(w, r, s.Dep.Pool, proceso.NuevoRechazo(http.StatusBadRequest, "DATOS_INVALIDOS",
			"pagina debe ser ≥ 1 y tamano entre 1 y 200"), e)
		return 0, 0, false
	}
	return pagina, tamano, true
}

// registrarPadron añade las rutas de la historia 3 (T093).
func (s *Servidor) registrarPadron() {
	pool := s.Dep.Pool
	servicio := padron.Servicio{Pool: pool, Cifrador: s.Dep.Cifrador, Antivirus: s.Dep.Antivirus}

	s.Ruta("POST /procesos/{procesoId}/padron/cargas", acceso.AccionPadronCargar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, padron.AccionCargar, "proceso", id)
		visto, ok := numeroIfMatch(r)
		if !ok {
			ResponderError(w, r, pool, proceso.NuevoRechazo(http.StatusPreconditionFailed, "PRECONDICION_FALLIDA",
				"Falta la cabecera If-Match con la versión del proceso que se estaba viendo"), e)
			return
		}
		archivo, err := LeerArchivo(w, r)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		res, err := servicio.Cargar(r.Context(), padron.Entrada{ProcesoID: id, VersionVista: visto,
			NombreArchivo: archivo.Nombre, Contenido: archivo.Contenido, Tamano: archivo.Tamano,
			SHA256Declarado: archivo.Campos["sha256_declarado"], Auditoria: e, Quien: quienDe(r)})
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		status := http.StatusCreated
		if !res.Aceptada() {
			status = http.StatusUnprocessableEntity
		}
		EscribirJSON(w, status, res)
	}, RutaArchivo)

	s.Ruta("GET /procesos/{procesoId}/padron", acceso.AccionPadronConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionPadronConsultar), "proceso", id)
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		v, err := padron.Vigente(r.Context(), pool, id, quienDe(r))
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, v)
	})

	s.Ruta("GET /procesos/{procesoId}/padron/versiones", acceso.AccionPadronConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionPadronConsultar), "proceso", id)
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		vs, err := padron.Versiones(r.Context(), pool, id, quienDe(r))
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, vs)
	})

	s.Ruta("GET /procesos/{procesoId}/padron/versiones/{versionId}/comparacion", acceso.AccionPadronConsultar, func(w http.ResponseWriter, r *http.Request) {
		id, versionID := r.PathValue("procesoId"), r.PathValue("versionId")
		e := EntradaDe(r, string(acceso.AccionPadronConsultar), "padron_version", versionID)
		pagina, tamano, ok := paginacion(w, r, s, e)
		if !ok {
			return
		}
		v, err := padron.VersionDe(r.Context(), pool, id, versionID, false)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		// El Administrador funcional ve el documento enmascarado; el Aprobador y el Auditor, completo.
		roles := quienDe(r).Roles
		enmascarar := !acceso.TieneRol(roles, acceso.RolAprobador) && !acceso.TieneRol(roles, acceso.RolAuditor)
		difs, total, err := padron.Diferencias(r.Context(), pool, v, pagina, tamano, enmascarar)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		huellaA, huellaB, err := padron.HuellasCargas(r.Context(), pool, v)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		out := map[string]any{"coinciden": v.Coinciden != nil && *v.Coinciden, "total": total, "elementos": difs,
			"huella_carga_a": huellaA}
		if huellaB != "" {
			out["huella_carga_b"] = huellaB
		}
		EscribirJSON(w, http.StatusOK, out)
	})

	s.Ruta("POST /procesos/{procesoId}/padron/versiones/{versionId}/aprobar", acceso.AccionPadronDecidir, func(w http.ResponseWriter, r *http.Request) {
		id, versionID := r.PathValue("procesoId"), r.PathValue("versionId")
		e := EntradaDe(r, padron.AccionAprobar, "padron_version", versionID)
		e.Detalle = map[string]any{"proceso_id": id}
		v, err := servicio.Aprobar(r.Context(), id, versionID, e, quienDe(r))
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, v)
	})

	s.Ruta("POST /procesos/{procesoId}/padron/versiones/{versionId}/rechazar", acceso.AccionPadronDecidir, func(w http.ResponseWriter, r *http.Request) {
		id, versionID := r.PathValue("procesoId"), r.PathValue("versionId")
		e := EntradaDe(r, padron.AccionRechazar, "padron_version", versionID)
		e.Detalle = map[string]any{"proceso_id": id}
		var cuerpo struct {
			Motivo string `json:"motivo"`
		}
		if err := LeerJSON(r, &cuerpo); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		v, err := servicio.Rechazar(r.Context(), id, versionID, cuerpo.Motivo, e, quienDe(r))
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, v)
	})

	s.Ruta("GET /procesos/{procesoId}/auditoria", acceso.AccionAuditoriaConsultar, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("procesoId")
		e := EntradaDe(r, string(acceso.AccionAuditoriaConsultar), "proceso", id)
		pagina, tamano, ok := paginacion(w, r, s, e)
		if !ok {
			return
		}
		if _, err := proceso.Obtener(r.Context(), pool, id); err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		q := r.URL.Query()
		entradas, total, err := auditoria.Consultar(r.Context(), pool, id, q.Get("accion"), q.Get("resultado"), pagina, tamano)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		_, integra, err := auditoria.VerificarCadena(r.Context(), pool)
		if err != nil {
			ResponderError(w, r, pool, err, e)
			return
		}
		EscribirJSON(w, http.StatusOK, map[string]any{"total": total, "cadena_integra": integra, "elementos": entradas})
	})
}
