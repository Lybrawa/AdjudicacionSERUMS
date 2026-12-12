package casosdeuso

import (
	"context"
	"fmt"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	cargacu "serums/backend/internal/carga/casosdeuso"
	"serums/backend/internal/oferta"
	"serums/backend/internal/proceso"
)

// GanchoAntesDeInsertar, si no es nil, se llama dentro de la transacción principal justo antes de
// insertar. Solo lo usan las pruebas para simular un corte a mitad de la carga (T068).
var GanchoAntesDeInsertar func()

// Servicio reúne los casos de uso de la oferta.
type Servicio struct {
	UT UnidadDeTrabajo
	// Antivirus analiza cada archivo antes de procesarlo (FR-083); nil: queda pendiente.
	Antivirus antivirus.Escaner
}

func nuevaCarga(in Entrada) *carga.Carga {
	return &carga.Carga{ProcesoID: in.ProcesoID, Tipo: "OFERTA", InstitucionID: in.Institucion, NombreArchivo: in.NombreArchivo,
		TamanoBytes: in.Tamano, Contenido: in.Contenido, SubidoPor: in.Auditoria.Usuario}
}

func entradaCarga(in Entrada, resultado string, detalle map[string]any) auditoria.Entrada {
	e := in.Auditoria
	e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado, e.Detalle = oferta.AccionCargar, "proceso", in.ProcesoID, resultado, detalle
	return e
}

// controlPrevio bloquea el proceso, compara la versión vista y exige que la oferta pueda cambiar
// (R-18 paso 1).
func controlPrevio(ctx context.Context, r Repositorios, procesoID string, vista int) (*proceso.Proceso, error) {
	p, err := r.Procesos.Bloquear(ctx, procesoID)
	if err != nil {
		return nil, err
	}
	if err := proceso.ExigirVersionVista(vista, p.Version); err != nil {
		return nil, err
	}
	return p, r.Procesos.ExigirModificable(ctx, p)
}

// Cargar sigue el orden de R-18: control previo, lectura y validación fuera de toda transacción,
// registro de la carga con errores o, sin errores, transacción principal que repite el control,
// registra la carga, crea la versión BORRADOR con sus plazas y reemplaza la anterior.
func (s *Servicio) Cargar(ctx context.Context, in Entrada) (*cargacu.Resultado, error) {
	// Un rechazo del control (salvo que el proceso no exista) se registra como carga RECHAZADA en
	// su propia transacción (RN-029); su auditoría la hace quien responde.
	rechazar := func(err error) (*cargacu.Resultado, error) {
		if r, ok := proceso.ComoRechazo(err); ok && !r.EsNoEncontrado() {
			k := nuevaCarga(in)
			k.Estado, k.MotivoEstado = carga.EstadoRechazada, r.Codigo+": "+r.Detalle
			if errReg := s.UT.Ejecutar(ctx, func(rs Repositorios) error {
				return rs.Cargas.Registrar(ctx, k, nil)
			}); errReg != nil {
				return nil, errReg
			}
		}
		return nil, err
	}

	// 1. Control previo y catálogo, en una transacción corta.
	var p *proceso.Proceso
	var admitidas []string
	var cat *oferta.Catalogo
	if err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if p, err = controlPrevio(ctx, r, in.ProcesoID, in.VersionVista); err != nil {
			return err
		}
		if admitidas, err = r.Procesos.ProfesionesAdmitidas(ctx, in.ProcesoID); err != nil {
			return err
		}
		cat, err = r.Oferta.Catalogo(ctx)
		return err
	}); err != nil {
		return rechazar(err)
	}
	if err := oferta.ExigirAdmitidas(admitidas); err != nil {
		return rechazar(err)
	}
	if in.Contenido == nil {
		e := carga.ErrorTamano()
		return rechazar(proceso.MuyGrande(e.Codigo, e.Motivo))
	}
	cat.Admitir(admitidas...)

	// 2. Antivirus, lectura segura y validación, fuera de toda transacción.
	k := nuevaCarga(in)
	k.SHA256Archivo = carga.SHA256(in.Contenido)
	var tabla *carga.Tabla
	var errArchivo *carga.ErrorArchivo
	k.AnalisisAntivirus, errArchivo = cargacu.AnalizarAntivirus(ctx, s.Antivirus, in.Contenido) // FR-083
	if errArchivo == nil {
		tabla, errArchivo = carga.Leer(in.NombreArchivo, in.Contenido, oferta.Columnas)
	}
	var errs []carga.ErrorFila
	var plazas []oferta.Plaza
	if errArchivo != nil {
		k.Estado, k.MotivoEstado = carga.EstadoRechazada, errArchivo.Codigo+": "+errArchivo.Motivo
		errs = []carga.ErrorFila{{Codigo: errArchivo.Codigo, Motivo: errArchivo.Motivo}}
	} else {
		k.FilasTotales, k.Formato = len(tabla.Filas), tabla.Formato
		plazas, errs = oferta.Validar(cat, p.Nombre(), tabla.Filas)
		if in.Institucion != "" {
			errs = oferta.UnirErrores(errs, oferta.ValidarInstitucion(cat, tabla.Filas, in.Institucion))
		}
		if len(errs) > 0 {
			k.Estado, k.MotivoEstado = carga.EstadoConErrores, fmt.Sprintf("%d errores de validación", len(errs))
		}
	}

	// 3. Con errores: se registra la carga y su auditoría; no se incorpora nada (RN-014).
	if len(errs) > 0 {
		err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
			if err := r.Cargas.Registrar(ctx, k, errs); err != nil {
				return err
			}
			return r.Auditoria.Registrar(ctx, entradaCarga(in, auditoria.Rechazado, map[string]any{
				"codigo": k.Estado, "carga_id": k.ID, "errores": len(errs), "sha256": k.SHA256Archivo}))
		})
		if err != nil {
			return nil, err
		}
		return cargacu.ResultadoConErrores(k, errs), nil
	}

	// 4. Sin errores: transacción principal.
	var v *oferta.Version
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := controlPrevio(ctx, r, in.ProcesoID, in.VersionVista)
		if err != nil {
			return err
		}
		if GanchoAntesDeInsertar != nil {
			GanchoAntesDeInsertar()
		}
		var reapertura *string
		if p.Estado == proceso.EnCorreccion {
			if reapertura, err = r.Procesos.ReaperturaActiva(ctx, in.ProcesoID); err != nil {
				return err
			}
			if reapertura != nil {
				k.ReaperturaID = *reapertura
			}
		}
		k.Estado = carga.EstadoAceptada
		if err := r.Cargas.Registrar(ctx, k, nil); err != nil {
			return err
		}
		if v, err = r.Oferta.Insertar(ctx, NuevaVersion{ProcesoID: in.ProcesoID, Ambito: oferta.AmbitoDe(in.Institucion),
			Origen: proceso.OrigenDe(p.Estado), CargaID: k.ID, Usuario: in.Auditoria.Usuario, Reapertura: reapertura}, plazas); err != nil {
			return err
		}
		if err := r.Procesos.IncrementarVersion(ctx, p); err != nil {
			return err
		}
		return r.Auditoria.Registrar(ctx, entradaCarga(in, auditoria.Permitido, map[string]any{
			"carga_id": k.ID, "version": v.Numero, "ambito": v.Ambito, "filas": k.FilasTotales, "sha256": k.SHA256Archivo}))
	})
	if err != nil {
		return rechazar(err)
	}
	return &cargacu.Resultado{CargaID: k.ID, Estado: k.Estado, FilasTotales: k.FilasTotales, SHA256: k.SHA256Archivo,
		VersionID: &v.ID, Totales: &v.Totales, Errores: []cargacu.ErrorJSON{}}, nil
}

// decidir bloquea el proceso y la versión, exige que sea la nacional en borrador, aplica fn, sube
// la versión del proceso, audita y arma la respuesta dentro de la misma transacción.
func (s *Servicio) decidir(ctx context.Context, procesoID, versionID string, e auditoria.Entrada, accion string,
	fn func(r Repositorios, v *oferta.Version) (*oferta.Version, map[string]any, error)) (*oferta.Version, error) {
	var v *oferta.Version
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := r.Procesos.Bloquear(ctx, procesoID)
		if err != nil {
			return err
		}
		if err := r.Procesos.ExigirModificable(ctx, p); err != nil {
			return err
		}
		actual, err := versionDe(ctx, r, procesoID, versionID, true)
		if err != nil {
			return err
		}
		if err := oferta.ExigirDecidible(actual); err != nil {
			return err
		}
		var detalle map[string]any
		if v, detalle, err = fn(r, actual); err != nil {
			return err
		}
		if err := r.Procesos.IncrementarVersion(ctx, p); err != nil {
			return err
		}
		detalle["proceso_id"], detalle["numero"] = procesoID, v.Numero
		e.Accion, e.Detalle = accion, detalle
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		// La respuesta se arma dentro de la transacción: si algo falla, no queda nada decidido.
		return r.Oferta.Totales(ctx, []*oferta.Version{v})
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

// Aprobar aprueba la oferta nacional en borrador con el número de resolución (RN-009), por un
// Aprobador que no la cargó (RN-010, RN-056). La carga pasa a APROBADA.
func (s *Servicio) Aprobar(ctx context.Context, procesoID, versionID, resolucion string, e auditoria.Entrada) (*oferta.Version, error) {
	resolucion, err := oferta.Resolucion(resolucion)
	if err != nil {
		return nil, err
	}
	return s.decidir(ctx, procesoID, versionID, e, oferta.AccionAprobar,
		func(r Repositorios, actual *oferta.Version) (*oferta.Version, map[string]any, error) {
			if err := oferta.ExigirAprobador(actual, e.Usuario); err != nil {
				return nil, nil, err
			}
			v, err := r.Oferta.Aprobar(ctx, versionID, e.Usuario, resolucion)
			if err != nil {
				return nil, nil, err
			}
			if v.CargaID != nil {
				if err := r.Cargas.Aprobar(ctx, *v.CargaID); err != nil {
					return nil, nil, err
				}
			}
			return v, map[string]any{"resolucion": resolucion}, nil
		})
}

// Devolver devuelve la oferta en borrador con observaciones (FR-015); se corrige con una carga nueva.
func (s *Servicio) Devolver(ctx context.Context, procesoID, versionID, observaciones string, e auditoria.Entrada) (*oferta.Version, error) {
	observaciones, err := oferta.Observaciones(observaciones)
	if err != nil {
		return nil, err
	}
	return s.decidir(ctx, procesoID, versionID, e, oferta.AccionDevolver,
		func(r Repositorios, _ *oferta.Version) (*oferta.Version, map[string]any, error) {
			v, err := r.Oferta.Devolver(ctx, versionID, observaciones)
			return v, map[string]any{}, err
		})
}

// Consolidar crea, en una sola transacción, la versión NACIONAL en BORRADOR con las plazas de la
// carga parcial vigente de cada institución; reemplaza la nacional anterior, deja las cargas
// parciales como están, sube la versión del proceso y audita OFERTA_CONSOLIDAR (FR-034, T156).
// La versión consolidada no tiene carga de origen y la aprueba un Aprobador como cualquier otra.
func (s *Servicio) Consolidar(ctx context.Context, procesoID string, visto int, e auditoria.Entrada) (*oferta.Consolidada, error) {
	var out *oferta.Consolidada
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := controlPrevio(ctx, r, procesoID, visto)
		if err != nil {
			return err
		}
		plazas, err := r.Oferta.PlazasParciales(ctx, procesoID)
		if err != nil {
			return err
		}
		incluidas, err := oferta.Consolidacion(plazas)
		if err != nil {
			return err
		}
		var reapertura *string
		if p.Estado == proceso.EnCorreccion {
			if reapertura, err = r.Procesos.ReaperturaActiva(ctx, procesoID); err != nil {
				return err
			}
		}
		v, err := r.Oferta.Insertar(ctx, NuevaVersion{ProcesoID: procesoID, Ambito: oferta.AmbitoNacional,
			Origen: proceso.OrigenDe(p.Estado), Usuario: e.Usuario, Reapertura: reapertura}, plazas)
		if err != nil {
			return err
		}
		sin, err := r.Oferta.InstitucionesFuera(ctx, incluidas)
		if err != nil {
			return err
		}
		if err := r.Procesos.IncrementarVersion(ctx, p); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado = oferta.AccionConsolidar, "proceso", procesoID, auditoria.Permitido
		e.Detalle = map[string]any{"version_id": v.ID, "version": v.Numero, "instituciones": incluidas,
			"instituciones_sin_carga": len(sin), "total": v.Totales.Total}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return fmt.Errorf("auditar la consolidación: %w", err)
		}
		out = &oferta.Consolidada{Version: v, InstitucionesSinCarga: sin}
		return nil
	})
	return out, err
}

func versionDe(ctx context.Context, r Repositorios, procesoID, versionID string, bloquear bool) (*oferta.Version, error) {
	noExiste := proceso.NoEncontrado("NO_ENCONTRADO", "La versión no existe")
	if !proceso.EsUUID(versionID) || !proceso.EsUUID(procesoID) {
		return nil, noExiste
	}
	v, err := r.Oferta.Version(ctx, procesoID, versionID, bloquear)
	if err == nil && v == nil {
		return nil, noExiste
	}
	return v, err
}

// Vigente devuelve la versión no reemplazada del ámbito, con sus totales, o NO_ENCONTRADO.
func (s *Servicio) Vigente(ctx context.Context, procesoID, ambito string) (*oferta.Version, error) {
	var v *oferta.Version
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if v, err = r.Oferta.Vigente(ctx, procesoID, ambito); err != nil {
			return err
		}
		if v == nil {
			return proceso.NoEncontrado("NO_ENCONTRADO", "El proceso aún no tiene oferta")
		}
		return r.Oferta.Totales(ctx, []*oferta.Version{v})
	})
	return v, err
}

// Versiones devuelve el historial de un ámbito, la más reciente primero (FR-017).
func (s *Servicio) Versiones(ctx context.Context, procesoID, ambito string) ([]*oferta.Version, error) {
	var vs []*oferta.Version
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if vs, err = r.Oferta.Versiones(ctx, procesoID, ambito); err != nil {
			return err
		}
		return r.Oferta.Totales(ctx, vs)
	})
	return vs, err
}

// FiltroPlazas acota la consulta de plazas de una versión.
type FiltroPlazas struct {
	Profesion   string
	Institucion string // filtro pedido por un rol interno
	// Propia es la institución de quien consulta; vacía para un rol interno. Si la hay, solo ve
	// las versiones y las plazas de su institución (FR-033).
	Propia string
	Pagina int
	Tamano int
}

// Plazas devuelve una página de plazas de la versión y el total que cumple el filtro.
func (s *Servicio) Plazas(ctx context.Context, procesoID, versionID string, f FiltroPlazas) ([]oferta.PlazaDetalle, int, error) {
	var ps []oferta.PlazaDetalle
	var total int
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		v, err := versionDe(ctx, r, procesoID, versionID, false)
		if err != nil {
			return err
		}
		if err := oferta.ExigirVisible(v, f.Propia); err != nil {
			return err
		}
		institucion := f.Institucion
		if f.Propia != "" {
			institucion = f.Propia
		}
		ps, total, err = r.Oferta.Plazas(ctx, versionID, f.Profesion, institucion, f.Pagina, f.Tamano)
		return err
	})
	return ps, total, err
}

// Avance devuelve, por cada institución del catálogo, si tiene una carga parcial vigente y cuántas
// plazas suma.
func (s *Servicio) Avance(ctx context.Context, procesoID string) ([]oferta.AvanceInstitucion, error) {
	var out []oferta.AvanceInstitucion
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		out, err = r.Oferta.Avance(ctx, procesoID)
		return err
	})
	return out, err
}
