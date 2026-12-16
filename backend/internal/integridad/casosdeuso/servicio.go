package casosdeuso

import (
	"slices"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
)

// Servicio reúne los casos de uso de la integridad.
type Servicio struct {
	UT             UnidadDeTrabajo
	Lectura        Lectura
	Turno          Turno
	Publico        CopiaPublica          // nil: solo se compara con lo guardado
	Firmante       *publicacion.Firmante // nil: no se encolan filas públicas
	Adjudicaciones Adjudicaciones        // nil: SinAdjudicaciones
}

func (s *Servicio) adjudicaciones() Adjudicaciones {
	if s.Adjudicaciones == nil {
		return SinAdjudicaciones{}
	}
	return s.Adjudicaciones
}

// publicadas lee de la copia pública las huellas de la última fila de cierre, corrección o
// resolución. Si la copia no responde o va atrasada, devuelve nil y lo registra como advertencia
// técnica, no como incidente (R-22). Un error de la base sí se devuelve: sin él se omitiría en
// silencio la comparación con lo publicado.
func (s *Servicio) publicadas(ctx context.Context, p *proceso.Proceso) (map[string]string, error) {
	if s.Publico == nil {
		return nil, nil
	}
	ultima, err := s.Lectura.UltimaSecuenciaPublicada(ctx, p.ID)
	if err != nil || ultima == 0 {
		return nil, err
	}
	b, err := s.Publico.Leer(ctx, publicacion.RutaProceso(p.Nombre()))
	if err != nil {
		slog.Warn("la copia pública no respondió; se verifica solo contra lo guardado", "proceso", p.Nombre(), "error", err)
		return nil, nil
	}
	h, err := integridad.HuellasPublicadas(b, ultima)
	if err != nil {
		slog.Warn("la copia pública no sirve para comparar; se verifica solo contra lo guardado", "proceso", p.Nombre(), "error", err)
		return nil, nil
	}
	return h, nil
}

// Verificar recalcula las huellas del último cierre y las compara con las guardadas y con las
// publicadas; si alguna no coincide abre un incidente (FR-029, FR-071, FR-073). Durante una
// corrección solo se verifican los elementos no desbloqueados (RN-052). solicitante es quien
// pidió la verificación (o el usuario sistema).
func (s *Servicio) Verificar(ctx context.Context, procesoID, origen string, solicitante auditoria.Entrada) ([]integridad.Resultado, *string, error) {
	p, err := s.Lectura.Proceso(ctx, procesoID)
	if err != nil {
		return nil, nil, err
	}
	comparaciones, err := s.Lectura.Recalcular(ctx, procesoID)
	if err != nil {
		return nil, nil, err
	}
	publicadas, err := s.publicadas(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	var resultados []integridad.Resultado
	var alterados []proceso.Elemento
	for _, c := range comparaciones {
		if p.Estado == proceso.EnCorreccion {
			desbloqueado, err := s.Lectura.Desbloqueado(ctx, p, c.Elemento)
			if err != nil {
				return nil, nil, err
			}
			if desbloqueado {
				continue
			}
		}
		r := integridad.ComparacionPublica(c, publicadas)
		if !r.Coincide {
			alterados = append(alterados, c.Elemento)
		}
		resultados = append(resultados, r)
	}
	if len(alterados) == 0 || p.Estado == proceso.IntegridadComprometida {
		return resultados, nil, nil
	}
	id, err := s.AbrirIncidente(ctx, procesoID, origen, alterados, solicitante)
	return resultados, id, err
}

// AbrirIncidente, en una sola unidad de trabajo: guarda el estado previo y pasa el proceso a
// INTEGRIDAD_COMPROMETIDA, crea el incidente con la evidencia cifrada y el informe de impacto,
// audita con el usuario sistema, avisa al Aprobador y al Auditor y encola la fila INCIDENTE
// (RN-045, FR-073, FR-074, FR-076). Si el proceso ya estaba comprometido devuelve su incidente.
func (s *Servicio) AbrirIncidente(ctx context.Context, procesoID, origen string, alterados []proceso.Elemento, solicitante auditoria.Entrada) (*string, error) {
	var id string
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		p, err := r.Procesos.Bloquear(ctx, procesoID)
		if err != nil {
			return err
		}
		if p.Estado == proceso.IntegridadComprometida {
			id, err = r.Incidentes.UltimoDe(ctx, procesoID)
			return err
		}
		_, huellas, err := r.Procesos.UltimoCierre(ctx, procesoID)
		if err != nil {
			return err
		}
		evidencia := map[string]string{}
		var informe integridad.InformeImpacto
		publicadas := map[string]string{}
		var nombres []string
		elementos := make([]string, len(alterados))
		for i, e := range alterados {
			h := huellas[e]
			actual, err := r.Elementos.Canonico(ctx, e, h.VersionID)
			if err != nil {
				return err
			}
			evidencia[string(e)] = actual
			if congelado, err := r.Elementos.LeerSnapshot(h.Snapshot); err == nil {
				informe.RegistrosAlterados = append(informe.RegistrosAlterados, proceso.DiferenciasCanonicas(e, congelado, actual)...)
			}
			clave := publicacion.ClaveElemento[e]
			publicadas[clave] = h.Valor
			nombres = append(nombres, clave)
			elementos[i] = string(e)
		}
		hay, err := s.adjudicaciones().HayAdjudicaciones(ctx, procesoID)
		if err != nil {
			return err
		}
		if hay {
			if informe.AdjudicacionesAfectadas, err = s.adjudicaciones().DependientesDe(ctx, procesoID, informe.RegistrosAlterados); err != nil {
				return err
			}
		}
		informe.Completar()
		textoEvidencia, err := json.Marshal(evidencia)
		if err != nil {
			return err
		}
		cifrada, err := r.Elementos.Snapshot(string(textoEvidencia))
		if err != nil {
			return err
		}
		if id, err = r.Incidentes.Insertar(ctx, procesoID, origen, elementos, p.Estado, hay, cifrada, informe); err != nil {
			return err
		}
		if err := r.Procesos.Comprometer(ctx, procesoID); err != nil {
			return err
		}
		texto := integridad.TextoAviso(p, nombres)
		for _, rol := range integridad.RolesAvisados {
			if err := r.Incidentes.Avisar(ctx, rol, procesoID, id, texto); err != nil {
				return err
			}
		}
		if s.Firmante != nil {
			if _, err := publicacioncu.Encolar(ctx, r.Cola, s.Firmante, p, publicacion.TipoIncidente, publicadas, nil,
				integridad.DescripcionIncidente(nombres), time.Now()); err != nil {
				return err
			}
		}
		return r.Auditoria.Registrar(ctx, auditoria.Entrada{Usuario: auditoria.UsuarioSistema, Rol: "-", IP: solicitante.IP,
			Accion: integridad.AccionDetectar, ElementoTipo: "incidente", ElementoID: id, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "origen": origen, "elementos": elementos,
				"solicitado_por": integridad.SolicitadoPor(solicitante)}})
	})
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// bloquear toma el incidente o devuelve NO_ENCONTRADO.
func bloquear(ctx context.Context, r Repositorios, id string) (*integridad.Bloqueado, error) {
	inc, err := r.Incidentes.Bloquear(ctx, id)
	if err == nil && inc == nil {
		err = integridad.NoEncontrado()
	}
	return inc, err
}

// leer devuelve el incidente o NO_ENCONTRADO.
func leer(ctx context.Context, r Repositorios, id string) (*integridad.Incidente, error) {
	inc, err := r.Incidentes.Obtener(ctx, id)
	if err == nil && inc == nil {
		err = integridad.NoEncontrado()
	}
	return inc, err
}

// fuenteValida busca la primera fuente cuya forma canónica dé la huella publicada: el snapshot y,
// si no, el archivo original de la carga aprobada (RN-046). Un error de la base se devuelve: no
// equivale a que no haya fuente, que dejaría el incidente esperando una resolución.
func fuenteValida(ctx context.Context, r Repositorios, e proceso.Elemento, h integridad.HuellaCierre) (string, string, bool, error) {
	if texto, err := r.Elementos.LeerSnapshot(h.Snapshot); err == nil && proceso.Huella(texto) == h.Valor {
		return texto, integridad.FuenteSnapshot, true, nil
	}
	texto, err := r.Elementos.CanonicoArchivo(ctx, e, h.VersionID)
	if err != nil && !errors.Is(err, proceso.ErrFuenteNoValida) {
		return "", "", false, err
	}
	if err == nil && proceso.Huella(texto) == h.Valor {
		return texto, integridad.FuenteArchivoOriginal, true, nil
	}
	return "", "", false, nil
}

// Restaurar recupera la última versión cuya huella coincide con la publicada (FR-075, RN-046). Con
// adjudicaciones no restaura (FR-077) y, sin una fuente válida, deja el incidente esperando una
// resolución; en ambos casos responde 409 después de guardar el nuevo estado del incidente.
func (s *Servicio) Restaurar(ctx context.Context, incidenteID string, e auditoria.Entrada) (*integridad.Incidente, error) {
	var posterior error
	var leido *integridad.Incidente
	err := s.UT.Ejecutar(ctx, func(r Repositorios) error {
		inc, err := bloquear(ctx, r, incidenteID)
		if err != nil {
			return err
		}
		if err := integridad.ExigirAbierto(inc.Estado); err != nil {
			return err
		}
		p, err := r.Procesos.Bloquear(ctx, inc.ProcesoID)
		if err != nil {
			return err
		}
		esperar := func(codigo, detalle string, hay bool) error {
			if err := r.Incidentes.Esperar(ctx, incidenteID, hay); err != nil {
				return err
			}
			posterior = proceso.Conflicto(codigo, detalle)
			e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado = integridad.AccionRestaurar, "incidente", incidenteID, auditoria.Rechazado
			e.Detalle = map[string]any{"proceso_id": inc.ProcesoID, "codigo": codigo}
			return r.Auditoria.Registrar(ctx, e)
		}
		hay, err := s.adjudicaciones().HayAdjudicaciones(ctx, inc.ProcesoID)
		if err != nil {
			return err
		}
		if hay {
			return esperar("HAY_ADJUDICACIONES", "Ya hay adjudicaciones: el sistema no restaura; la DIGEP resuelve por resolución", true)
		}
		cierre, huellas, err := r.Procesos.UltimoCierre(ctx, inc.ProcesoID)
		if err != nil {
			return err
		}
		textos := map[proceso.Elemento]string{}
		fuente := integridad.FuenteSnapshot
		for _, nombre := range inc.Elementos {
			el := proceso.Elemento(nombre)
			texto, f, ok, err := fuenteValida(ctx, r, el, huellas[el])
			if err != nil {
				return err
			}
			if !ok {
				return esperar("SIN_FUENTE_VALIDA", "Ninguna fuente reproduce la huella publicada de "+nombre+
					"; la restauración desde el respaldo cifrado es un procedimiento manual", false)
			}
			if f == integridad.FuenteArchivoOriginal {
				fuente = f
			}
			textos[el] = texto
		}
		versiones := map[string]any{}
		for el, texto := range textos {
			h := huellas[el]
			id, err := r.Elementos.Restaurar(ctx, el, p, h.VersionID, texto, incidenteID, e.Usuario)
			if err != nil {
				return err
			}
			versiones[string(el)] = id
			h.VersionID = id
			if h.Snapshot, err = r.Elementos.Snapshot(texto); err != nil {
				return err
			}
			huellas[el] = h
		}
		// Cierre nuevo con los mismos valores publicados, apuntando a las versiones restauradas.
		for _, el := range proceso.ElementosCierre {
			h, ok := huellas[el]
			if !ok {
				continue
			}
			if err := r.Procesos.InsertarHuella(ctx, inc.ProcesoID, cierre+1, el, h, incidenteID, e.Usuario); err != nil {
				return err
			}
		}
		if _, err := r.Procesos.VolverAlEstadoPrevio(ctx, inc.ProcesoID); err != nil {
			return err
		}
		if err := r.Incidentes.MarcarRestaurado(ctx, incidenteID, fuente, e.Usuario); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado = integridad.AccionRestaurar, "incidente", incidenteID, auditoria.Permitido
		e.Detalle = map[string]any{"proceso_id": inc.ProcesoID, "fuente": fuente, "versiones_restauradas": versiones,
			"cierre": cierre + 1, "ordenado_por": e.Usuario}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		leido, err = leer(ctx, r, incidenteID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if posterior != nil {
		return nil, posterior
	}
	return leido, nil
}

// Resolver registra la resolución de la DIGEP que cierra el incidente: lo pasa a RESUELTO,
// devuelve el proceso a su estado previo si seguía bloqueado y encola la fila INCIDENTE_RESUELTO
// (RN-047, FR-078).
func (s *Servicio) Resolver(ctx context.Context, incidenteID, numero, descripcion string, e auditoria.Entrada) (*integridad.Incidente, error) {
	numero, descripcion, err := integridad.ValidarResolucion(numero, descripcion)
	if err != nil {
		return nil, err
	}
	var leido *integridad.Incidente
	err = s.UT.Ejecutar(ctx, func(r Repositorios) error {
		inc, err := bloquear(ctx, r, incidenteID)
		if err != nil {
			return err
		}
		if err := integridad.ExigirResoluble(inc.Estado); err != nil {
			return err
		}
		p, err := r.Procesos.Bloquear(ctx, inc.ProcesoID)
		if err != nil {
			return err
		}
		if err := r.Incidentes.Resolver(ctx, incidenteID, numero, descripcion, e.Usuario); err != nil {
			return err
		}
		if p.Estado == proceso.IntegridadComprometida {
			if p.Estado, err = r.Procesos.VolverAlEstadoPrevio(ctx, inc.ProcesoID); err != nil {
				return err
			}
		}
		if s.Firmante != nil {
			_, huellas, err := r.Procesos.UltimoCierre(ctx, inc.ProcesoID)
			if err != nil {
				return err
			}
			valores := map[string]string{}
			for el, h := range huellas {
				valores[publicacion.ClaveElemento[el]] = h.Valor
			}
			if _, err := publicacioncu.Encolar(ctx, r.Cola, s.Firmante, p, publicacion.TipoIncidenteResuelto, valores, &numero,
				descripcion, time.Now()); err != nil {
				return err
			}
		}
		e.Accion, e.ElementoTipo, e.ElementoID = integridad.AccionResolver, "incidente", incidenteID
		e.Detalle = map[string]any{"proceso_id": inc.ProcesoID, "resolucion": numero}
		if err := r.Auditoria.Registrar(ctx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la unidad de trabajo: si falla, no queda nada a medias.
		leido, err = leer(ctx, r, incidenteID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

// VerificarAntesDe es el contrato que cumplen las funcionalidades 003 a 005 antes de cada paso de
// no retorno: recalcula las huellas del último cierre y las compara con las guardadas y las
// publicadas. Si alguna no coincide, abre el incidente (que bloquea el proceso) y devuelve
// 409 INTEGRIDAD_COMPROMETIDA: el paso NO debe abrirse. También lo devuelve si el proceso ya
// estaba comprometido. Solo un error nil autoriza continuar.
func (s *Servicio) VerificarAntesDe(ctx context.Context, procesoID, paso string) error {
	p, err := s.Lectura.Proceso(ctx, procesoID)
	if err != nil {
		return err
	}
	if p.Estado == proceso.IntegridadComprometida {
		return proceso.Conflicto("INTEGRIDAD_COMPROMETIDA",
			"El proceso está bloqueado por un incidente de integridad; el paso "+paso+" no puede abrirse")
	}
	_, incidente, err := s.Verificar(ctx, procesoID, "PASO:"+paso, auditoria.Entrada{Usuario: auditoria.UsuarioSistema})
	if err != nil {
		return err
	}
	if incidente != nil {
		r := proceso.Conflicto("INTEGRIDAD_COMPROMETIDA",
			"Las huellas no coinciden con las publicadas; el paso "+paso+" no se abrió y el proceso quedó bloqueado")
		r.Extra = map[string]any{"incidente_id": *incidente}
		return r
	}
	return nil
}

// VerificarTodos verifica cada proceso congelado si esta instancia obtiene el turno (R-22): con
// varias instancias de la API solo una verifica. Devuelve cuántos procesos verificó y si tenía el
// turno. Un proceso que no se pudo verificar no detiene a los demás, pero la pasada informa el error.
func (s *Servicio) VerificarTodos(ctx context.Context) (verificados int, obtenido bool, err error) {
	obtenido, err = s.Turno.Ejecutar(ctx, func(ids []string) error {
		verificados = len(ids)
		var errs []error
		for _, id := range ids {
			if _, incidente, err := s.Verificar(ctx, id, integridad.OrigenPeriodica, auditoria.Entrada{Usuario: auditoria.UsuarioSistema}); err != nil {
				errs = append(errs, fmt.Errorf("proceso %s: %w", id, err))
			} else if incidente != nil {
				slog.Warn("la verificación periódica abrió un incidente de integridad", "proceso", id, "incidente", *incidente)
			}
		}
		return errors.Join(errs...)
	})
	return verificados, obtenido, err
}

// Incidente devuelve un incidente o NO_ENCONTRADO.
func (s *Servicio) Incidente(ctx context.Context, id string) (*integridad.Incidente, error) {
	return s.Lectura.Incidente(ctx, id)
}

// Incidentes devuelve los incidentes del proceso (NO_ENCONTRADO si el proceso no existe).
func (s *Servicio) Incidentes(ctx context.Context, procesoID string) ([]*integridad.Incidente, error) {
	if _, err := s.Lectura.Proceso(ctx, procesoID); err != nil {
		return nil, err
	}
	return s.Lectura.Incidentes(ctx, procesoID)
}

// rolesDeAvisos agrega «auditor» al administrador funcional (002): los avisos se guardan para el
// aprobador y el auditor, y el administrador lee los del auditor. Cada lectura es por usuario, así
// que marcar uno como leído no lo marca para el auditor.
func rolesDeAvisos(roles []string) []string {
	if slices.Contains(roles, "administrador_funcional") && !slices.Contains(roles, "auditor") {
		return append(slices.Clone(roles), "auditor")
	}
	return roles
}

// Avisos devuelve los avisos de los roles del usuario, nunca nil.
func (s *Servicio) Avisos(ctx context.Context, usuario string, roles []string, soloNoLeidos bool) ([]integridad.Aviso, error) {
	as, err := s.Lectura.Avisos(ctx, usuario, rolesDeAvisos(roles), soloNoLeidos)
	if err == nil && as == nil {
		as = []integridad.Aviso{}
	}
	return as, err
}

// MarcarLeido registra que el usuario leyó un aviso dirigido a alguno de sus roles.
func (s *Servicio) MarcarLeido(ctx context.Context, avisoID, usuario string, roles []string) error {
	return s.Lectura.MarcarLeido(ctx, avisoID, usuario, rolesDeAvisos(roles))
}

// TareaPeriodica es la función que el proceso en segundo plano ejecuta cada intervalo.
func (s *Servicio) TareaPeriodica(ctx context.Context) error {
	_, _, err := s.VerificarTodos(ctx)
	return err
}
