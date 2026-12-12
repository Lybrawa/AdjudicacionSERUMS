package casosdeuso

import (
	"context"
	"fmt"
	"strings"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	cargacu "serums/backend/internal/carga/casosdeuso"
	"serums/backend/internal/padron"
	"serums/backend/internal/proceso"
)

// Servicio reúne los casos de uso del padrón.
type Servicio struct {
	UT UnidadDeTrabajo
	// Antivirus analiza cada archivo antes de procesarlo (FR-083); nil: queda pendiente.
	Antivirus antivirus.Escaner
}

func nuevaCarga(in Entrada) *carga.Carga {
	return &carga.Carga{ProcesoID: in.ProcesoID, Tipo: "PADRON", NombreArchivo: in.NombreArchivo, TamanoBytes: in.Tamano,
		Contenido: in.Contenido, SubidoPor: in.Auditoria.Usuario, SHA256Declarado: strings.ToLower(in.SHA256Declarado)}
}

func entradaAuditoria(base auditoria.Entrada, accion, resultado string, detalle map[string]any) auditoria.Entrada {
	e := base
	e.Accion, e.Resultado, e.Detalle = accion, resultado, detalle
	return e
}

// controlPrevio bloquea el proceso, compara la versión vista, exige que el padrón pueda cambiar y
// aplica la doble carga. Devuelve el proceso y la versión en curso, si la hay.
func controlPrevio(ctx context.Context, r Repositorios, in Entrada) (*proceso.Proceso, *padron.Version, error) {
	p, err := r.Procesos.Bloquear(ctx, in.ProcesoID)
	if err != nil {
		return nil, nil, err
	}
	if err := proceso.ExigirVersionVista(in.VersionVista, p.Version); err != nil {
		return nil, nil, err
	}
	if err := r.Procesos.ExigirModificable(ctx, p); err != nil {
		return nil, nil, err
	}
	v, autorA, err := r.Padron.EnCurso(ctx, in.ProcesoID)
	if err != nil {
		return nil, nil, err
	}
	return p, v, padron.ExigirDobleCarga(v, autorA, in.Auditoria.Usuario)
}

// conFichas completa la versión con sus totales, sus diferencias y las fichas de sus cargas.
func conFichas(ctx context.Context, r Repositorios, q carga.Quien, v *padron.Version) (*VersionJSON, error) {
	if err := r.Padron.Completar(ctx, v); err != nil {
		return nil, err
	}
	out := &VersionJSON{Version: v}
	var err error
	if out.CargaA, err = r.Cargas.Ficha(ctx, v.CargaAID, q); err != nil {
		return nil, err
	}
	if v.CargaBID != nil {
		if out.CargaB, err = r.Cargas.Ficha(ctx, *v.CargaBID, q); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Cargar sigue el orden de R-18 (como la oferta) y la doble carga de R-17.
func (s *Servicio) Cargar(ctx context.Context, in Entrada) (*cargacu.Resultado, error) {
	in.Auditoria.ElementoTipo, in.Auditoria.ElementoID = "proceso", in.ProcesoID
	// Un rechazo del control (salvo que el proceso no exista) se registra como carga RECHAZADA en
	// su propia transacción (RN-029).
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

	// 1. Control previo y configuración.
	var p *proceso.Proceso
	var admitidas []string
	var notaMin, notaMax string
	var profesiones map[string]string
	if err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if p, _, err = controlPrevio(ctx, r, in); err != nil {
			return err
		}
		if admitidas, err = r.Procesos.ProfesionesAdmitidas(ctx, in.ProcesoID); err != nil {
			return err
		}
		if notaMin, notaMax, err = r.Procesos.RangoNotas(ctx, in.ProcesoID); err != nil {
			return err
		}
		profesiones, err = r.Padron.Profesiones(ctx)
		return err
	}); err != nil {
		return rechazar(err)
	}
	if err := padron.ExigirConfiguracion(admitidas, notaMin, notaMax); err != nil {
		return rechazar(err)
	}
	if in.Contenido == nil {
		e := carga.ErrorTamano()
		return rechazar(proceso.MuyGrande(e.Codigo, e.Motivo))
	}

	// 2. Huella declarada, antivirus, lectura segura y validación, fuera de toda transacción.
	k := nuevaCarga(in)
	k.SHA256Archivo = carga.SHA256(in.Contenido)
	var errs []carga.ErrorFila
	var registros []padron.Postulante
	estadoAnalisis, infectado := cargacu.AnalizarAntivirus(ctx, s.Antivirus, in.Contenido)
	k.AnalisisAntivirus = estadoAnalisis
	switch {
	case infectado != nil: // FR-083: antivirus antes de procesar
		k.Estado, k.MotivoEstado = carga.EstadoRechazada, infectado.Codigo+": "+infectado.Motivo
		errs = []carga.ErrorFila{{Codigo: infectado.Codigo, Motivo: infectado.Motivo}}
	case k.SHA256Declarado != "" && k.SHA256Declarado != k.SHA256Archivo:
		motivo := "El SHA-256 del archivo no coincide con el declarado: el archivo pudo alterarse"
		k.Estado, k.MotivoEstado = carga.EstadoRechazada, "HASH_NO_COINCIDE: "+motivo
		errs = []carga.ErrorFila{{Codigo: "HASH_NO_COINCIDE", Motivo: motivo}}
	default:
		tabla, errArchivo := carga.Leer(in.NombreArchivo, in.Contenido, padron.Columnas)
		if errArchivo != nil {
			k.Estado, k.MotivoEstado = carga.EstadoRechazada, errArchivo.Codigo+": "+errArchivo.Motivo
			errs = []carga.ErrorFila{{Codigo: errArchivo.Codigo, Motivo: errArchivo.Motivo}}
			break
		}
		k.FilasTotales, k.Formato = len(tabla.Filas), tabla.Formato
		cat := padron.NuevoCatalogo(notaMin, notaMax)
		for codigo, nombre := range profesiones {
			cat.AgregarProfesion(codigo, nombre)
		}
		cat.Admitir(admitidas...)
		registros, errs = padron.Validar(cat, p.Nombre(), tabla.Filas)
		if len(errs) > 0 {
			k.Estado, k.MotivoEstado = carga.EstadoConErrores, fmt.Sprintf("%d errores de validación", len(errs))
		}
	}

	// 3. Con errores o rechazada por el contenido: se registra y no cuenta como carga (RN-053).
	if len(errs) > 0 {
		err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
			if err := r.Cargas.Registrar(ctx, k, errs); err != nil {
				return err
			}
			return r.Auditoria.Registrar(ctx, entradaAuditoria(in.Auditoria, padron.AccionCargar, auditoria.Rechazado,
				map[string]any{"codigo": errs[0].Codigo, "estado": k.Estado, "carga_id": k.ID, "errores": len(errs), "sha256": k.SHA256Archivo}))
		})
		if err != nil {
			return nil, err
		}
		return cargacu.ResultadoConErrores(k, errs), nil
	}

	// 4. Transacción principal: repite los controles, registra la carga y crea o completa la versión.
	var vj *VersionJSON
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, curso, err := controlPrevio(ctx, r, in)
		if err != nil {
			return err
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
		if err := r.Padron.InsertarPostulantes(ctx, k.ID, registros); err != nil {
			return err
		}
		var v *padron.Version
		if curso == nil {
			v, err = r.Padron.CrearVersion(ctx, in.ProcesoID, proceso.OrigenDe(p.Estado), k.ID, reapertura)
		} else {
			v, err = comparar(ctx, r, curso, k.ID, registros)
		}
		if err != nil {
			return err
		}
		if err := r.Procesos.IncrementarVersion(ctx, p); err != nil {
			return err
		}
		if vj, err = conFichas(ctx, r, in.Quien, v); err != nil {
			return err
		}
		return r.Auditoria.Registrar(ctx, entradaAuditoria(in.Auditoria, padron.AccionCargar, auditoria.Permitido, map[string]any{
			"carga_id": k.ID, "padron_version_id": v.ID, "estado_version": v.Estado, "filas": k.FilasTotales, "sha256": k.SHA256Archivo}))
	})
	if err != nil {
		return rechazar(err)
	}
	return &cargacu.Resultado{CargaID: k.ID, Estado: k.Estado, FilasTotales: k.FilasTotales, SHA256: k.SHA256Archivo,
		VersionID: &vj.ID, PadronVersion: vj, Totales: padron.TotalesDe(registros), Errores: []cargacu.ErrorJSON{}}, nil
}

// comparar completa la versión con la carga B y compara ambas (R-17): si las formas canónicas
// coinciden, la versión coincide; si no, se guarda cada diferencia.
func comparar(ctx context.Context, r Repositorios, v *padron.Version, cargaB string, b []padron.Postulante) (*padron.Version, error) {
	a, err := r.Padron.Postulantes(ctx, v.CargaAID)
	if err != nil {
		return nil, err
	}
	coinciden, err := padron.Coinciden(a, b)
	if err != nil {
		return nil, err
	}
	if !coinciden {
		if err := r.Padron.GuardarDiferencias(ctx, v.ID, v.CargaAID, cargaB); err != nil {
			return nil, err
		}
	}
	return r.Padron.CompletarConB(ctx, v.ID, cargaB, coinciden)
}

// decidir bloquea el proceso y la versión, aplica las reglas de la decisión y la guarda.
func (s *Servicio) decidir(ctx context.Context, procesoID, versionID string, e auditoria.Entrada, q carga.Quien,
	accion string, fn func(r Repositorios, v *padron.Version) (*padron.Version, map[string]any, error)) (*VersionJSON, error) {
	var vj *VersionJSON
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := r.Procesos.Bloquear(ctx, procesoID)
		if err != nil {
			return err
		}
		if err := r.Procesos.ExigirModificable(ctx, p); err != nil {
			return err
		}
		v, err := versionDe(ctx, r, procesoID, versionID, true)
		if err != nil {
			return err
		}
		if err := padron.ExigirPendiente(v, accion); err != nil {
			return err
		}
		v, detalle, err := fn(r, v)
		if err != nil {
			return err
		}
		if err := r.Procesos.IncrementarVersion(ctx, p); err != nil {
			return err
		}
		if vj, err = conFichas(ctx, r, q, v); err != nil {
			return err
		}
		detalle["proceso_id"], detalle["numero"] = procesoID, v.Numero
		return r.Auditoria.Registrar(ctx, entradaAuditoria(e, accion, auditoria.Permitido, detalle))
	})
	return vj, err
}

// Aprobar aprueba un padrón pendiente cuyas cargas coinciden, por un Aprobador que no hizo ninguna
// de ellas (RN-027, RN-056). El aprobado anterior pasa a REEMPLAZADO.
func (s *Servicio) Aprobar(ctx context.Context, procesoID, versionID string, e auditoria.Entrada, q carga.Quien) (*VersionJSON, error) {
	return s.decidir(ctx, procesoID, versionID, e, q, padron.AccionAprobar,
		func(r Repositorios, v *padron.Version) (*padron.Version, map[string]any, error) {
			autores, err := r.Cargas.CuantasDe(ctx, v.Cargas(), e.Usuario)
			if err != nil {
				return nil, nil, err
			}
			if err := padron.ExigirAprobable(v, autores); err != nil {
				return nil, nil, err
			}
			if err := r.Padron.ReemplazarAprobado(ctx, procesoID); err != nil {
				return nil, nil, err
			}
			if v, err = r.Padron.Decidir(ctx, versionID, padron.Aprobado, e.Usuario, nil); err != nil {
				return nil, nil, err
			}
			return v, map[string]any{}, r.Cargas.FijarEstado(ctx, v.Cargas(), carga.EstadoAprobada, "")
		})
}

// Rechazar deja la versión y sus dos cargas no aprobadas, con el motivo (RN-028).
func (s *Servicio) Rechazar(ctx context.Context, procesoID, versionID, motivo string, e auditoria.Entrada, q carga.Quien) (*VersionJSON, error) {
	motivo, err := padron.MotivoRechazo(motivo)
	if err != nil {
		return nil, err
	}
	return s.decidir(ctx, procesoID, versionID, e, q, padron.AccionRechazar,
		func(r Repositorios, v *padron.Version) (*padron.Version, map[string]any, error) {
			v, err := r.Padron.Decidir(ctx, versionID, padron.NoAprobado, e.Usuario, &motivo)
			if err != nil {
				return nil, nil, err
			}
			return v, map[string]any{"motivo": motivo},
				r.Cargas.FijarEstado(ctx, v.Cargas(), carga.EstadoNoAprobada, "Padrón rechazado: "+motivo)
		})
}

func errNoExiste() error {
	return proceso.NoEncontrado("NO_ENCONTRADO", "La versión del padrón no existe")
}

func versionDe(ctx context.Context, r Repositorios, procesoID, versionID string, bloquear bool) (*padron.Version, error) {
	if !proceso.EsUUID(procesoID) || !proceso.EsUUID(versionID) {
		return nil, errNoExiste()
	}
	v, err := r.Padron.Version(ctx, procesoID, versionID, bloquear)
	if err == nil && v == nil {
		return nil, errNoExiste()
	}
	return v, err
}

// Versiones devuelve el historial del padrón, la más reciente primero (FR-025).
func (s *Servicio) Versiones(ctx context.Context, procesoID string, q carga.Quien) ([]*VersionJSON, error) {
	var out []*VersionJSON
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		vs, err := r.Padron.Versiones(ctx, procesoID)
		if err != nil {
			return err
		}
		out = make([]*VersionJSON, 0, len(vs))
		for _, v := range vs {
			vj, err := conFichas(ctx, r, q, v)
			if err != nil {
				return err
			}
			out = append(out, vj)
		}
		return nil
	})
	return out, err
}

// Vigente devuelve el padrón aprobado vigente o NO_ENCONTRADO (RN-016).
func (s *Servicio) Vigente(ctx context.Context, procesoID string, q carga.Quien) (*VersionJSON, error) {
	var vj *VersionJSON
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		v, err := r.Padron.Vigente(ctx, procesoID)
		if err != nil {
			return err
		}
		if v == nil {
			return proceso.NoEncontrado("NO_ENCONTRADO", "El proceso aún no tiene padrón aprobado")
		}
		vj, err = conFichas(ctx, r, q, v)
		return err
	})
	return vj, err
}

// Comparacion es la comparación de las dos cargas de una versión (FR-040).
type Comparacion struct {
	Version     *padron.Version
	Diferencias []padron.Diferencia
	Total       int
	HuellaA     string
	HuellaB     string
}

// Comparar devuelve una página de las diferencias de la versión, con los documentos enmascarados
// si se pide, y la huella canónica de cada carga.
func (s *Servicio) Comparar(ctx context.Context, procesoID, versionID string, pagina, tamano int, enmascarar bool) (*Comparacion, error) {
	c := &Comparacion{}
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if c.Version, err = versionDe(ctx, r, procesoID, versionID, false); err != nil {
			return err
		}
		if c.Diferencias, c.Total, err = r.Padron.Diferencias(ctx, c.Version, pagina, tamano); err != nil {
			return err
		}
		if enmascarar {
			for i := range c.Diferencias {
				c.Diferencias[i].NumeroDocumento = padron.Enmascarar(c.Diferencias[i].NumeroDocumento)
			}
		}
		huella := func(id string) (string, error) {
			ps, err := r.Padron.Postulantes(ctx, id)
			if err != nil {
				return "", err
			}
			return padron.HuellaDe(ps)
		}
		if c.HuellaA, err = huella(c.Version.CargaAID); err != nil || c.Version.CargaBID == nil {
			return err
		}
		c.HuellaB, err = huella(*c.Version.CargaBID)
		return err
	})
	return c, err
}
