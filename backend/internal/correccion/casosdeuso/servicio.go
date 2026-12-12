package casosdeuso

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	cargacu "serums/backend/internal/carga/casosdeuso"
	"serums/backend/internal/correccion"
	"serums/backend/internal/proceso"
)

// Servicio reúne los casos de uso de resoluciones y reaperturas.
type Servicio struct {
	UT        UnidadDeTrabajo
	Antivirus antivirus.Escaner
}

// validarDocumento exige un PDF de hasta 10 MB y lo analiza con el antivirus (FR-083). Devuelve el
// estado del análisis; un documento infectado se rechaza.
func (s *Servicio) validarDocumento(ctx context.Context, d *correccion.Documento) (string, error) {
	if err := correccion.ExigirPDF(d); err != nil {
		return "", err
	}
	estado, errA := cargacu.AnalizarAntivirus(ctx, s.Antivirus, d.Contenido)
	if errA != nil {
		return "", proceso.Invalido(errA.Codigo, errA.Motivo)
	}
	return estado, nil
}

func duplicada(err error, numero string) error {
	if errors.Is(err, ErrDuplicada) {
		return proceso.Conflicto("RESOLUCION_DUPLICADA",
			fmt.Sprintf("Ya hay una resolución registrada con el número %s", numero))
	}
	return err
}

func resolucion(ctx context.Context, r Repositorios, id string) (*correccion.Resolucion, error) {
	res, err := r.Resoluciones.Obtener(ctx, id)
	if err == nil && res == nil {
		err = correccion.NoExisteResolucion()
	}
	return res, err
}

// ObtenerResolucion devuelve la resolución con su alcance.
func (s *Servicio) ObtenerResolucion(ctx context.Context, id string) (res *correccion.Resolucion, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		res, err = resolucion(ctx, r, id)
		return err
	})
	return res, err
}

// ListarResoluciones devuelve las resoluciones del proceso, la más reciente primero.
func (s *Servicio) ListarResoluciones(ctx context.Context, procesoID string) (rs []*correccion.Resolucion, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Obtener(ctx, procesoID); err != nil {
			return err
		}
		rs, err = r.Resoluciones.Listar(ctx, procesoID)
		return err
	})
	if rs == nil && err == nil {
		rs = []*correccion.Resolucion{}
	}
	return rs, err
}

// Registrar guarda una resolución con su documento cifrado y su alcance (FR-048, FR-049, FR-058).
func (s *Servicio) Registrar(ctx context.Context, procesoID string, in correccion.EntradaResolucion, doc *correccion.Documento, e auditoria.Entrada) (*correccion.Resolucion, error) {
	if err := in.Validar(); err != nil {
		return nil, err
	}
	analisis, err := s.validarDocumento(ctx, doc)
	if err != nil {
		return nil, err
	}
	var leido *correccion.Resolucion
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Bloquear(ctx, procesoID, 0); err != nil {
			return err
		}
		id, err := r.Resoluciones.Insertar(ctx, procesoID, in, doc, analisis, e.Usuario)
		if err != nil {
			return duplicada(err, in.Numero)
		}
		e.Accion, e.ElementoTipo, e.ElementoID = correccion.AccionRegistrarResolucion, "resolucion", id
		e.Detalle = map[string]any{"proceso_id": procesoID, "numero": in.Numero, "cambios": len(in.Alcance),
			"documento_sha256": carga.SHA256(doc.Contenido)}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		leido, err = resolucion(ctx, r, id)
		return err
	})
	return leido, err
}

// Actualizar corrige una resolución mientras ninguna reapertura la haya confirmado (RN-038). doc
// puede ser nil para conservar el documento.
func (s *Servicio) Actualizar(ctx context.Context, id string, in correccion.EntradaResolucion, doc *correccion.Documento, e auditoria.Entrada) (*correccion.Resolucion, error) {
	actual, err := s.ObtenerResolucion(ctx, id)
	if err != nil {
		return nil, err
	}
	if actual.Inmutable {
		return nil, correccion.Inmutable()
	}
	if err := in.Validar(); err != nil {
		return nil, err
	}
	analisis := ""
	if doc != nil {
		if analisis, err = s.validarDocumento(ctx, doc); err != nil {
			return nil, err
		}
	}
	var leido *correccion.Resolucion
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		// Toma la resolución y comprueba de nuevo, ya bloqueada, que siga siendo modificable.
		usada, err := r.Resoluciones.Bloquear(ctx, id)
		if err != nil {
			return err
		}
		if usada {
			return correccion.Inmutable()
		}
		if err := r.Resoluciones.Actualizar(ctx, id, in); err != nil {
			return duplicada(err, in.Numero)
		}
		detalle := map[string]any{"numero": in.Numero, "cambios": len(in.Alcance)}
		if doc != nil {
			if err := r.Resoluciones.CambiarDocumento(ctx, id, doc, analisis); err != nil {
				return err
			}
			detalle["documento_sha256"] = carga.SHA256(doc.Contenido)
		}
		if err := r.Resoluciones.ReemplazarAlcance(ctx, id, in.Alcance); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Detalle = correccion.AccionActualizarResolucion, "resolucion", id, detalle
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		leido, err = resolucion(ctx, r, id)
		return err
	})
	return leido, err
}

// DescargarDocumento entrega el PDF de la resolución si el antivirus lo analizó y está limpio, y
// audita la descarga (FR-083).
func (s *Servicio) DescargarDocumento(ctx context.Context, id string, e auditoria.Entrada) (*carga.Archivo, error) {
	var a *carga.Archivo
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		d, err := r.Resoluciones.Documento(ctx, id)
		if err != nil {
			return err
		}
		if d == nil {
			return correccion.NoExisteResolucion()
		}
		switch d.Analisis {
		case antivirus.Infectado:
			return proceso.Conflicto("ARCHIVO_INFECTADO",
				"El antivirus encontró software malicioso en este documento: no se puede descargar")
		case antivirus.Pendiente:
			return proceso.Conflicto("ARCHIVO_SIN_ANALIZAR",
				"El antivirus aún no analizó este documento; inténtelo más tarde")
		}
		a = &carga.Archivo{Nombre: d.Nombre, Contenido: d.Contenido}
		e.Accion, e.ElementoTipo, e.ElementoID = carga.AccionDescargar, "resolucion", id
		e.Detalle = map[string]any{"proceso_id": d.ProcesoID, "nombre_archivo": d.Nombre}
		return r.Auditoria.Registrar(ctx, e)
	})
	return a, err
}

// reapertura lee la reapertura con sus elementos desbloqueados y sus huellas.
func reapertura(ctx context.Context, r Repositorios, id string, bloquear bool) (*correccion.Reapertura, error) {
	x, err := r.Reaperturas.Obtener(ctx, id, bloquear)
	if err != nil {
		return nil, err
	}
	if x == nil {
		return nil, correccion.NoExisteReapertura()
	}
	return x, completar(ctx, r, x)
}

func completar(ctx context.Context, r Repositorios, x *correccion.Reapertura) error {
	alcance, err := r.Resoluciones.Alcance(ctx, x.ResolucionID)
	if err != nil {
		return err
	}
	hs, err := r.Procesos.Huellas(ctx, x.ProcesoID)
	if err != nil {
		return err
	}
	x.Completar(alcance, hs)
	return nil
}

// ObtenerReapertura devuelve la reapertura completa.
func (s *Servicio) ObtenerReapertura(ctx context.Context, id string) (x *correccion.Reapertura, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		x, err = reapertura(ctx, r, id, false)
		return err
	})
	return x, err
}

// ListarReaperturas devuelve el historial de reaperturas del proceso, la más reciente primero (FR-057).
func (s *Servicio) ListarReaperturas(ctx context.Context, procesoID string) (xs []*correccion.Reapertura, err error) {
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		if _, err := r.Procesos.Obtener(ctx, procesoID); err != nil {
			return err
		}
		if xs, err = r.Reaperturas.Listar(ctx, procesoID); err != nil {
			return err
		}
		for _, x := range xs {
			if err := completar(ctx, r, x); err != nil {
				return err
			}
		}
		return nil
	})
	if xs == nil && err == nil {
		xs = []*correccion.Reapertura{}
	}
	return xs, err
}

// Solicitar pide reabrir un proceso listo para convocar con una resolución registrada (FR-050,
// RN-030, RN-033, RN-034, RN-050).
func (s *Servicio) Solicitar(ctx context.Context, procesoID, resolucionID string, e auditoria.Entrada) (*correccion.Reapertura, error) {
	if strings.TrimSpace(resolucionID) == "" {
		return nil, correccion.ResolucionRequerida("Para reabrir un proceso congelado se requiere una resolución registrada de la DIGEP")
	}
	var leido *correccion.Reapertura
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := r.Procesos.Bloquear(ctx, procesoID, 0)
		if err != nil {
			return err
		}
		res, err := r.Resoluciones.Obtener(ctx, resolucionID)
		if err != nil {
			return err
		}
		if res == nil || res.ProcesoID != procesoID {
			return correccion.ResolucionRequerida("La resolución indicada no está registrada para este proceso")
		}
		usada, pendiente, err := r.Reaperturas.Ocupacion(ctx, resolucionID, procesoID)
		if err != nil {
			return err
		}
		if err := correccion.ExigirSolicitable(p, res, usada, pendiente); err != nil {
			return err
		}
		id, err := r.Reaperturas.Insertar(ctx, procesoID, resolucionID, e.Usuario)
		if err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = correccion.AccionSolicitar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": procesoID, "resolucion": res.Numero}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		leido, err = reapertura(ctx, r, id, false)
		return err
	})
	return leido, err
}

// Confirmar desbloquea los elementos del alcance y pasa el proceso a EN_CORRECCION (FR-051,
// FR-052, RN-031). Quien la solicitó no puede confirmarla. El manejador verifica antes las huellas.
func (s *Servicio) Confirmar(ctx context.Context, id string, versionVista int, e auditoria.Entrada) (*correccion.Reapertura, error) {
	var leido *correccion.Reapertura
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		x, err := solicitadaPorOtro(ctx, r, id, e.Usuario, "confirmarla")
		if err != nil {
			return err
		}
		p, err := r.Procesos.Bloquear(ctx, x.ProcesoID, versionVista)
		if err != nil {
			return err
		}
		if err := correccion.ExigirReabrible(p); err != nil {
			return err
		}
		if err := r.Reaperturas.Confirmar(ctx, id, e.Usuario); err != nil {
			return err
		}
		if err := r.Procesos.CambiarEstado(ctx, x.ProcesoID, proceso.EnCorreccion); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = correccion.AccionConfirmar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": x.ProcesoID, "resolucion": x.ResolucionNumero}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		leido, err = reapertura(ctx, r, id, false)
		return err
	})
	return leido, err
}

func solicitadaPorOtro(ctx context.Context, r Repositorios, id, usuario, accion string) (*correccion.Reapertura, error) {
	x, err := r.Reaperturas.Obtener(ctx, id, true)
	if err != nil {
		return nil, err
	}
	if x == nil {
		return nil, correccion.NoExisteReapertura()
	}
	if err := correccion.ExigirEstado(x, correccion.Solicitada); err != nil {
		return nil, err
	}
	return x, correccion.ExigirOtroDecisor(x, usuario, accion)
}

// Rechazar rechaza una solicitud con su motivo; la resolución puede volver a presentarse.
func (s *Servicio) Rechazar(ctx context.Context, id, motivo string, e auditoria.Entrada) (*correccion.Reapertura, error) {
	motivo, err := correccion.ValidarMotivo(motivo)
	if err != nil {
		return nil, err
	}
	var leido *correccion.Reapertura
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		x, err := solicitadaPorOtro(ctx, r, id, e.Usuario, "decidirla")
		if err != nil {
			return err
		}
		if err := r.Reaperturas.Rechazar(ctx, id, e.Usuario, motivo); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = correccion.AccionRechazar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": x.ProcesoID, "resolucion": x.ResolucionNumero, "motivo": motivo}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		leido, err = reapertura(ctx, r, id, false)
		return err
	})
	return leido, err
}

// Cancelar descarta una corrección confirmada (RN-051, FR-079): lo vigente vuelve a ser lo
// congelado en el último cierre (desde su snapshot), las versiones y cargas en curso de la
// corrección se descartan, el proceso vuelve a LISTO_PARA_CONVOCAR con sus huellas vigentes y la
// resolución queda usada.
func (s *Servicio) Cancelar(ctx context.Context, id, motivo string, doc *correccion.Documento, e auditoria.Entrada) (*correccion.Reapertura, error) {
	motivo, err := correccion.ValidarMotivo(motivo)
	if err != nil {
		return nil, err
	}
	if _, err := s.validarDocumento(ctx, doc); err != nil {
		return nil, err
	}
	var leido *correccion.Reapertura
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		x, err := r.Reaperturas.Obtener(ctx, id, true)
		if err != nil {
			return err
		}
		if x == nil {
			return correccion.NoExisteReapertura()
		}
		if err := correccion.ExigirEstado(x, correccion.Confirmada); err != nil {
			return err
		}
		p, err := r.Procesos.Bloquear(ctx, x.ProcesoID, 0)
		if err != nil {
			return err
		}
		if p.Estado != proceso.EnCorreccion {
			return proceso.Conflicto("ESTADO_NO_PERMITIDO", "El proceso no está en corrección")
		}
		restaurados, err := restaurarCongelado(ctx, r, p, e.Usuario)
		if err != nil {
			return err
		}
		if err := r.Reaperturas.DescartarCorreccion(ctx, p.ID, id, e.Usuario); err != nil {
			return err
		}
		if err := r.Reaperturas.Cancelar(ctx, id, e.Usuario, motivo, doc); err != nil {
			return err
		}
		if err := r.Procesos.CambiarEstado(ctx, p.ID, proceso.ListoParaConvocar); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = correccion.AccionCancelar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": p.ID, "resolucion": x.ResolucionNumero, "motivo": motivo,
			"documento_sha256": carga.SHA256(doc.Contenido), "restaurados": restaurados}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		leido, err = reapertura(ctx, r, id, false)
		return err
	})
	return leido, err
}

// restaurarCongelado vuelve a hacer vigente, desde el snapshot verificado del último cierre, cada
// elemento cuya versión vigente ya no es la congelada.
func restaurarCongelado(ctx context.Context, r Repositorios, p *proceso.Proceso, usuario string) ([]string, error) {
	hs, err := r.Procesos.Huellas(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	restaurados := []string{}
	for _, h := range correccion.UltimoCierre(hs) {
		vigente, err := r.Elementos.Vigente(ctx, h.Elemento, p.ID)
		if err != nil {
			return nil, err
		}
		if vigente == h.VersionID {
			continue
		}
		texto, err := r.Procesos.Snapshot(ctx, p.ID, h)
		if err != nil {
			return nil, err
		}
		if proceso.Huella(texto) != h.Valor {
			return nil, proceso.Conflicto("SIN_FUENTE_VALIDA",
				fmt.Sprintf("El snapshot de %s no coincide con su huella; verifique la integridad del proceso", h.Elemento))
		}
		if err := r.Elementos.Restaurar(ctx, h.Elemento, p, h.VersionID, texto, usuario); err != nil {
			return nil, err
		}
		restaurados = append(restaurados, string(h.Elemento))
	}
	return restaurados, nil
}

// calcularInforme compara lo congelado en el último cierre con lo vigente y lo coteja con el alcance.
func calcularInforme(ctx context.Context, r Repositorios, procesoID string, alcance []proceso.Cambio) (*correccion.Informe, error) {
	hs, err := r.Procesos.Huellas(ctx, procesoID)
	if err != nil {
		return nil, err
	}
	var cambios []correccion.CambioDetallado
	for _, h := range correccion.UltimoCierre(hs) {
		antes, err := r.Elementos.Canonico(ctx, h.Elemento, h.VersionID)
		if err != nil {
			return nil, err
		}
		vigente, err := r.Elementos.Vigente(ctx, h.Elemento, procesoID)
		if err != nil {
			return nil, err
		}
		despues := ""
		if vigente != "" {
			if despues, err = r.Elementos.Canonico(ctx, h.Elemento, vigente); err != nil {
				return nil, err
			}
		}
		cambios = append(cambios, correccion.Detallar(h.Elemento, antes, despues)...)
	}
	return correccion.Cotejar(alcance, cambios), nil
}

// Recerrar, dentro de la transacción del cierre, exige que lo corregido coincida con el alcance
// (RN-037), guarda el informe de cambios y cierra la reapertura. Devuelve la reapertura y el número
// de su resolución.
func Recerrar(ctx context.Context, r Repositorios, p *proceso.Proceso) (string, string, error) {
	x, err := r.Reaperturas.Confirmada(ctx, p.ID)
	if err != nil {
		return "", "", err
	}
	if x == nil {
		return "", "", proceso.Conflicto("ESTADO_NO_PERMITIDO", "El proceso no tiene una reapertura confirmada")
	}
	alcance, err := r.Resoluciones.Alcance(ctx, x.ResolucionID)
	if err != nil {
		return "", "", err
	}
	inf, err := calcularInforme(ctx, r, p.ID, alcance)
	if err != nil {
		return "", "", err
	}
	if err := inf.Error(); err != nil {
		return "", "", err
	}
	if err := r.Reaperturas.GuardarInforme(ctx, x.ID, inf.Cambios); err != nil {
		return "", "", err
	}
	if err := r.Reaperturas.Cerrar(ctx, x.ID); err != nil {
		return "", "", err
	}
	return x.ID, x.ResolucionNumero, nil
}

// InformeDe devuelve el informe de cambios de la reapertura: la vista previa mientras está
// CONFIRMADA y el informe guardado cuando está CERRADA (FR-060, FR-062). Si enmascarar, el número de
// documento de los postulantes queda con sus tres últimos caracteres (Administrador funcional).
func (s *Servicio) InformeDe(ctx context.Context, reaperturaID string, enmascarar bool) (*correccion.Informe, error) {
	var inf *correccion.Informe
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		x, err := reapertura(ctx, r, reaperturaID, false)
		if err != nil {
			return err
		}
		switch x.Estado {
		case correccion.Confirmada:
			alcance, err := r.Resoluciones.Alcance(ctx, x.ResolucionID)
			if err != nil {
				return err
			}
			inf, err = calcularInforme(ctx, r, x.ProcesoID, alcance)
			return err
		case correccion.Cerrada:
			cambios, err := r.Reaperturas.InformeGuardado(ctx, x.ID)
			if cambios == nil {
				cambios = []correccion.CambioDetallado{}
			}
			inf = &correccion.Informe{CoincideConAlcance: true, Cambios: cambios, Faltantes: []proceso.Cambio{}}
			return err
		default:
			return proceso.Conflicto("ESTADO_NO_PERMITIDO",
				"El informe de cambios existe para una reapertura confirmada o cerrada")
		}
	})
	if err != nil {
		return nil, err
	}
	if enmascarar {
		correccion.EnmascararInforme(inf)
	}
	return inf, nil
}
