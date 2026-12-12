package casosdeuso

import (
	"context"
	"errors"
	"fmt"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
)

// Servicio reúne los casos de uso del proceso.
type Servicio struct {
	UT UnidadDeTrabajo
}

// Crear registra un proceso en EN_PREPARACION y lo audita en la misma transacción. Un segundo
// proceso con el mismo año y periodo se rechaza con PROCESO_DUPLICADO (RN-001).
func (s *Servicio) Crear(ctx context.Context, anio int, periodo string, e auditoria.Entrada) (*proceso.Proceso, error) {
	if anio < 2020 || anio > 2100 || periodo != "I" && periodo != "II" {
		return nil, proceso.Invalido("DATOS_INVALIDOS",
			"El año debe estar entre 2020 y 2100 y el periodo debe ser I o II")
	}
	var p *proceso.Proceso
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if p, err = r.Procesos.Insertar(ctx, anio, periodo, e.Usuario); errors.Is(err, ErrDuplicado) {
			return proceso.Conflicto("PROCESO_DUPLICADO",
				"Ya existe el proceso "+(&proceso.Proceso{Anio: anio, Periodo: periodo}).Nombre())
		} else if err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = proceso.AccionCrear, "proceso", p.ID
		e.Detalle = map[string]any{"nombre": p.Nombre()}
		return r.Auditoria.Registrar(ctx, e)
	})
	return p, err
}

// Obtener devuelve el proceso o NO_ENCONTRADO.
func (s *Servicio) Obtener(ctx context.Context, id string) (p *proceso.Proceso, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err = r.Procesos.Obtener(ctx, id)
		return err
	})
	return p, err
}

// Listar devuelve los procesos, el más reciente primero.
func (s *Servicio) Listar(ctx context.Context) (ps []*proceso.Proceso, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		ps, err = r.Procesos.Listar(ctx)
		return err
	})
	return ps, err
}

// ClavesRegla devuelve el catálogo de claves de regla.
func (s *Servicio) ClavesRegla(ctx context.Context) (cs []proceso.ClaveRegla, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		cs, err = r.Procesos.ClavesRegla(ctx)
		return err
	})
	return cs, err
}

// HitosCatalogo devuelve el catálogo de hitos del cronograma.
func (s *Servicio) HitosCatalogo(ctx context.Context) (hs []proceso.HitoCatalogo, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		hs, err = r.Procesos.Hitos(ctx)
		return err
	})
	return hs, err
}

// Huellas devuelve las huellas de todos los cierres del proceso, o NO_ENCONTRADO.
func (s *Servicio) Huellas(ctx context.Context, procesoID string) (hs []proceso.HuellaGuardada, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Obtener(ctx, procesoID); err != nil {
			return err
		}
		hs, err = r.Procesos.Huellas(ctx, procesoID)
		return err
	})
	return hs, err
}

// GuardarConfiguracion guarda la versión numeroVisto+1 de la configuración si el proceso admite
// cambios (R-18) y la audita. Nunca modifica una versión anterior (RN-015); si numeroVisto ya no es
// la vigente responde VERSION_DESACTUALIZADA.
func (s *Servicio) GuardarConfiguracion(ctx context.Context, procesoID string, entrada proceso.ConfiguracionEntrada,
	numeroVisto int, e auditoria.Entrada) (*proceso.Configuracion, error) {
	var c *proceso.Configuracion
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := r.Procesos.Bloquear(ctx, procesoID)
		if err != nil {
			return err
		}
		if err := r.Procesos.ExigirModificable(ctx, p, proceso.ElementoConfiguracion); err != nil {
			return err
		}
		cat, err := r.Procesos.Catalogo(ctx)
		if err != nil {
			return err
		}
		var reapertura *string
		if p.Estado == proceso.EnCorreccion {
			if reapertura, err = r.Procesos.ReaperturaActiva(ctx, procesoID); err != nil {
				return err
			}
		}
		actual, err := r.Procesos.NumeroVigente(ctx, procesoID)
		if err != nil {
			return err
		}
		if numeroVisto != actual {
			return proceso.Conflicto("VERSION_DESACTUALIZADA",
				fmt.Sprintf("La configuración cambió (versión vigente %d); vuelva a cargarla", actual))
		}
		if errs := proceso.Validar(cat, entrada, actual+1); len(errs) > 0 {
			return proceso.RechazoConfiguracion(errs)
		}
		c = &proceso.Configuracion{ConfiguracionEntrada: entrada, Numero: actual + 1,
			Origen: proceso.OrigenDe(p.Estado), CreadoPor: e.Usuario}
		if c.Reglas == nil {
			c.Reglas = []proceso.Regla{}
		}
		if c.Cronograma == nil {
			c.Cronograma = []proceso.Hito{}
		}
		if err := r.Procesos.InsertarVersion(ctx, procesoID, c, reapertura); err != nil {
			return err
		}
		if err := r.Procesos.IncrementarVersion(ctx, p); err != nil {
			return err
		}
		completar(cat, c)
		e.Accion, e.ElementoTipo, e.ElementoID = proceso.AccionGuardarConfiguracion, "proceso", procesoID
		e.Detalle = map[string]any{"numero": c.Numero, "motivo": c.Motivo, "completa": c.Completa}
		return r.Auditoria.Registrar(ctx, e)
	})
	return c, err
}

func completar(cat proceso.Catalogo, vs ...*proceso.Configuracion) {
	for _, v := range vs {
		v.Faltantes = proceso.Faltantes(cat, v.ConfiguracionEntrada)
		v.Completa = len(v.Faltantes) == 0
	}
}

// Configuracion devuelve la configuración vigente con lo que le falta, o NO_ENCONTRADO.
func (s *Servicio) Configuracion(ctx context.Context, procesoID string) (c *proceso.Configuracion, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Obtener(ctx, procesoID); err != nil {
			return err
		}
		if c, err = r.Procesos.Vigente(ctx, procesoID); err != nil {
			return err
		}
		if c == nil {
			return proceso.NoEncontrado("NO_ENCONTRADO", "El proceso aún no tiene configuración")
		}
		cat, err := r.Procesos.Catalogo(ctx)
		completar(cat, c)
		return err
	})
	return c, err
}

// Versiones devuelve las versiones de la configuración, la más reciente primero, con lo que le
// falta a cada una.
func (s *Servicio) Versiones(ctx context.Context, procesoID string) (vs []*proceso.Configuracion, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Obtener(ctx, procesoID); err != nil {
			return err
		}
		if vs, err = r.Procesos.Versiones(ctx, procesoID); err != nil {
			return err
		}
		cat, err := r.Procesos.Catalogo(ctx)
		completar(cat, vs...)
		return err
	})
	return vs, err
}

// Preparacion dice qué falta para marcar el proceso como listo para convocar (RN-016):
// configuración completa, oferta aprobada, padrón aprobado y coherencia con la configuración.
func (s *Servicio) Preparacion(ctx context.Context, procesoID string) (faltantes []string, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Obtener(ctx, procesoID); err != nil {
			return err
		}
		faltantes, err = preparacion(ctx, r, procesoID)
		return err
	})
	return faltantes, err
}

func preparacion(ctx context.Context, r Repositorios, procesoID string) ([]string, error) {
	faltantes := []string{}
	c, err := r.Procesos.Vigente(ctx, procesoID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		faltantes = append(faltantes, "Falta registrar la configuración del proceso")
	} else {
		cat, err := r.Procesos.Catalogo(ctx)
		if err != nil {
			return nil, err
		}
		completar(cat, c)
		faltantes = append(faltantes, c.Faltantes...)
	}
	for _, x := range []struct {
		e       proceso.Elemento
		mensaje string
	}{
		{proceso.ElementoOferta, "La oferta de plazas no está aprobada"},
		{proceso.ElementoPadron, "El padrón de postulantes no está aprobado"},
	} {
		ok, err := r.Elementos.Aprobado(ctx, x.e, procesoID)
		if err != nil {
			return nil, err
		}
		if !ok {
			faltantes = append(faltantes, x.mensaje)
		}
	}
	incoherencias, err := r.Elementos.Incoherencias(ctx, procesoID)
	if err != nil {
		return nil, err
	}
	return append(faltantes, incoherencias...), nil
}

// MarcarListo cierra la preparación (FR-026 a FR-028): comprueba que no falte nada, calcula y
// guarda las tres huellas con su snapshot, congela el proceso y audita, en una sola transacción.
func (s *Servicio) MarcarListo(ctx context.Context, procesoID string, versionVista int, e auditoria.Entrada) (*proceso.Proceso, []proceso.HuellaGuardada, error) {
	var p *proceso.Proceso
	var huellas []proceso.HuellaGuardada
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		var err error
		if p, err = r.Procesos.Bloquear(ctx, procesoID); err != nil {
			return err
		}
		if err := proceso.ExigirVersionVista(versionVista, p.Version); err != nil {
			return err
		}
		if p.Estado != proceso.EnPreparacion && p.Estado != proceso.EnCorreccion {
			return proceso.ExigirModificableCierre(p)
		}
		incoherencias, err := r.Elementos.Incoherencias(ctx, procesoID)
		if err != nil {
			return err
		}
		if len(incoherencias) > 0 {
			rz := proceso.Invalido("INCOHERENTE_CON_CONFIGURACION",
				"La oferta o el padrón aprobados no cumplen la configuración vigente; vuelva a cargarlos")
			rz.Faltantes = incoherencias
			return rz
		}
		faltantes, err := preparacion(ctx, r, procesoID)
		if err != nil {
			return err
		}
		if len(faltantes) > 0 {
			rz := proceso.Invalido("PROCESO_INCOMPLETO", "Al proceso le falta algo para marcarlo listo para convocar")
			rz.Faltantes = faltantes
			return rz
		}
		info := proceso.CierreInfo{}
		if info.Numero, err = r.Procesos.SiguienteCierre(ctx, procesoID); err != nil {
			return err
		}
		if p.Estado == proceso.EnCorreccion {
			rid, res, err := r.Cierre.Recerrar(ctx, p)
			if err != nil {
				return err
			}
			info.ReaperturaID, info.Resolucion = &rid, &res
		}
		for _, el := range proceso.ElementosCierre {
			versionID, err := r.Elementos.Vigente(ctx, el, procesoID)
			if err != nil {
				return err
			}
			texto, err := r.Elementos.Canonico(ctx, el, versionID)
			if err != nil {
				return err
			}
			h := proceso.HuellaGuardada{Cierre: info.Numero, Elemento: el, VersionID: versionID, Algoritmo: "SHA-256",
				Valor: proceso.Huella(texto), CalculadaPor: e.Usuario, ReaperturaID: info.ReaperturaID}
			if err := r.Procesos.GuardarHuella(ctx, procesoID, &h, texto); err != nil {
				return err
			}
			huellas = append(huellas, h)
		}
		if err := r.Procesos.MarcarListo(ctx, p); err != nil {
			return err
		}
		if err := r.Cierre.Publicar(ctx, p, info, huellas); err != nil {
			return err
		}
		detalle := map[string]any{"cierre": info.Numero}
		if info.ReaperturaID != nil {
			detalle["reapertura_id"], detalle["resolucion"] = *info.ReaperturaID, *info.Resolucion
		}
		for _, h := range huellas {
			detalle[string(h.Elemento)] = h.Valor
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Detalle = proceso.AccionMarcarListo, "proceso", procesoID, detalle
		return r.Auditoria.Registrar(ctx, e)
	})
	return p, huellas, err
}
