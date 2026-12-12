package casosdeuso

import (
	"context"
	"errors"
	"log/slog"

	"serums/backend/internal/acceso"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/proceso"
)

// Servicio reúne los casos de uso del registro de archivos.
type Servicio struct {
	UT       UnidadDeTrabajo
	Cifrador Cifrador
	Escaner  antivirus.Escaner // nil: sin antivirus configurado
}

func noExiste() error { return proceso.NoEncontrado("NO_ENCONTRADO", "La carga no existe") }

// Listar devuelve una página del registro de archivos del proceso (FR-046, RN-029); a una
// institución ofertante, solo sus cargas (R-11, FR-033).
func (s *Servicio) Listar(ctx context.Context, f Filtro, q carga.Quien) ([]CargaJSON, int, error) {
	f.Acotada, f.Institucion = acceso.AcotadoAInstitucion(q.Roles), q.InstitucionID
	var cargas []CargaJSON
	var total int
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		cargas, total, err = r.Cargas.Listar(ctx, f)
		return err
	})
	for i := range cargas {
		cargas[i].PuedeDescargar = carga.PuedeDescargar(cargas[i].Tipo, cargas[i].InstitucionID, q)
	}
	return cargas, total, err
}

// rechazoPorMotivo traduce el motivo de carga.Almacenado.MotivoNoEntregable al rechazo que ve el
// usuario.
func rechazoPorMotivo(m string) error {
	switch m {
	case "ARCHIVO_INFECTADO":
		return proceso.Conflicto(m, "El antivirus encontró software malicioso en este archivo: no se puede descargar")
	case "ARCHIVO_SIN_ANALIZAR":
		return proceso.Conflicto(m, "El antivirus aún no analizó este archivo; inténtelo más tarde")
	}
	return proceso.NoEncontrado("NO_ENCONTRADO", "El archivo no se conservó porque superó el tamaño máximo")
}

// Descargar devuelve el archivo original si el rol lo permite (RN-039) y audita la descarga en la
// misma transacción que la lectura (RN-041). Un intento no permitido se devuelve como rechazo con e
// ya completada, para que quien responde lo audite con su propia transacción.
func (s *Servicio) Descargar(ctx context.Context, cargaID string, q carga.Quien, e *auditoria.Entrada) (*carga.Archivo, error) {
	if !proceso.EsUUID(cargaID) {
		return nil, noExiste()
	}
	var a *carga.Archivo
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		al, err := r.Cargas.Almacenado(ctx, cargaID)
		if err != nil {
			return err
		}
		if al == nil {
			return noExiste()
		}
		e.Accion, e.ElementoTipo, e.ElementoID = carga.AccionDescargar, "carga", cargaID
		e.Detalle = map[string]any{"proceso_id": al.ProcesoID, "tipo": al.Tipo, "nombre_archivo": al.Nombre}
		if !carga.PuedeDescargar(al.Tipo, al.InstitucionID, q) {
			return proceso.Prohibido("PERMISO_DENEGADO", "Su rol no puede descargar los archivos de este tipo de carga")
		}
		// FR-083: solo se entrega un archivo que el antivirus analizó y encontró limpio.
		if m := al.MotivoNoEntregable(); m != "" {
			return rechazoPorMotivo(m)
		}
		claro, err := s.Cifrador.Descifrar(al.Cifrado)
		if err != nil {
			return err
		}
		a = &carga.Archivo{Nombre: al.Nombre, Contenido: claro}
		return r.Auditoria.Registrar(ctx, *e)
	})
	return a, err
}

// ReporteErrores devuelve todos los errores de una carga para el reporte CSV (FR-012, FR-037). Una
// institución ofertante solo ve los de sus propias cargas (R-11).
func (s *Servicio) ReporteErrores(ctx context.Context, cargaID string, q carga.Quien) ([]carga.ErrorFila, error) {
	if !proceso.EsUUID(cargaID) {
		return nil, noExiste()
	}
	var errores []carga.ErrorFila
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		institucion, existe, err := r.Cargas.Institucion(ctx, cargaID)
		if err != nil {
			return err
		}
		if !existe {
			return noExiste()
		}
		if !carga.PuedeVerReporte(institucion, q) {
			return proceso.Prohibido("PERMISO_DENEGADO", "Solo puede ver los reportes de las cargas de su institución")
		}
		errores, err = r.Cargas.Errores(ctx, cargaID)
		return err
	})
	return errores, err
}

// AnalizarAntivirus analiza el archivo antes de procesarlo (FR-083, R-07). Devuelve el estado del
// análisis y, si está infectado, el error que rechaza el archivo completo. Si el antivirus no
// responde, el archivo sigue su curso y queda PENDIENTE: el antivirus no entra en la ruta crítica.
func AnalizarAntivirus(ctx context.Context, esc antivirus.Escaner, contenido []byte) (string, *carga.ErrorArchivo) {
	if esc == nil {
		return carga.AnalisisPendiente, nil
	}
	r, err := esc.Analizar(ctx, contenido)
	if err != nil {
		slog.Warn("el antivirus no respondió; el archivo queda pendiente de análisis", "error", err)
		return carga.AnalisisPendiente, nil
	}
	if r.Infectado {
		return carga.AnalisisInfectado, &carga.ErrorArchivo{Codigo: "ARCHIVO_INFECTADO",
			Motivo: "El archivo contiene software malicioso (" + r.Firma + ") y no se procesa"}
	}
	return carga.AnalisisLimpio, nil
}

// Reanalizar vuelve a analizar hasta lote cargas pendientes (T181). Se detiene en cuanto el
// antivirus no responde. Devuelve cuántas resolvió. El análisis ocurre fuera de toda transacción.
func (s *Servicio) Reanalizar(ctx context.Context, lote int) (int, error) {
	if s.Escaner == nil {
		return 0, nil
	}
	var ps []Pendiente
	if err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		ps, err = r.Cargas.PendientesDeAnalisis(ctx, lote)
		return err
	}); err != nil {
		return 0, err
	}
	resueltas := 0
	for _, p := range ps {
		claro, err := s.Cifrador.Descifrar(p.Cifrado)
		if err != nil {
			return resueltas, err
		}
		res, err := s.Escaner.Analizar(ctx, claro)
		if errors.Is(err, antivirus.ErrNoDisponible) {
			return resueltas, nil
		}
		if err != nil {
			return resueltas, err
		}
		estado := carga.AnalisisLimpio
		if res.Infectado {
			estado = carga.AnalisisInfectado
			slog.Warn("un archivo ya cargado resultó infectado; no se podrá descargar", "carga", p.ID, "firma", res.Firma)
		}
		if err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
			return r.Cargas.FijarAnalisis(ctx, p.ID, estado)
		}); err != nil {
			return resueltas, err
		}
		resueltas++
	}
	return resueltas, nil
}
