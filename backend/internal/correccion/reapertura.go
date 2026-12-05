package correccion

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Estados de la reapertura.
const (
	Solicitada = "SOLICITADA"
	Confirmada = "CONFIRMADA"
	Rechazada  = "RECHAZADA"
	Cancelada  = "CANCELADA"
	Cerrada    = "CERRADA"
)

// Reapertura es una reapertura con su resolución y sus huellas (esquema Reapertura).
type Reapertura struct {
	ID                     string                   `json:"id"`
	ProcesoID              string                   `json:"proceso_id"`
	ResolucionID           string                   `json:"resolucion_id"`
	ResolucionNumero       string                   `json:"resolucion_numero"`
	Estado                 string                   `json:"estado"`
	ElementosDesbloqueados []proceso.Elemento       `json:"elementos_desbloqueados"`
	SolicitadaPor          string                   `json:"solicitada_por"`
	SolicitadaEn           time.Time                `json:"solicitada_en"`
	DecididaPor            *string                  `json:"decidida_por"`
	DecididaEn             *time.Time               `json:"decidida_en"`
	MotivoRechazo          *string                  `json:"motivo_rechazo"`
	CerradaEn              *time.Time               `json:"cerrada_en"`
	CanceladaPor           *string                  `json:"cancelada_por"`
	CanceladaEn            *time.Time               `json:"cancelada_en"`
	MotivoCancelacion      *string                  `json:"motivo_cancelacion"`
	HuellasAnteriores      []proceso.HuellaGuardada `json:"huellas_anteriores"`
	HuellasNuevas          []proceso.HuellaGuardada `json:"huellas_nuevas"`
}

const columnasReapertura = `x.id, x.proceso_id, x.resolucion_id, r.numero, x.estado, x.solicitada_por, x.solicitada_en,
	x.decidida_por, x.decidida_en, x.motivo_rechazo, x.cerrada_en, x.cancelada_por, x.cancelada_en, x.motivo_cancelacion
	FROM reapertura x JOIN resolucion r ON r.id = x.resolucion_id`

func escanearReapertura(f pgx.Row) (*Reapertura, error) {
	var x Reapertura
	err := f.Scan(&x.ID, &x.ProcesoID, &x.ResolucionID, &x.ResolucionNumero, &x.Estado, &x.SolicitadaPor, &x.SolicitadaEn,
		&x.DecididaPor, &x.DecididaEn, &x.MotivoRechazo, &x.CerradaEn, &x.CanceladaPor, &x.CanceladaEn, &x.MotivoCancelacion)
	x.SolicitadaEn = x.SolicitadaEn.UTC()
	for _, t := range []*time.Time{x.DecididaEn, x.CerradaEn, x.CanceladaEn} {
		if t != nil {
			*t = t.UTC()
		}
	}
	return &x, err
}

func noExisteReapertura() error {
	return proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La reapertura no existe")
}

// completar añade los elementos desbloqueados y las huellas de antes y después.
func completar(ctx context.Context, q plataforma.Consultor, x *Reapertura) error {
	alcance, err := alcanceDe(ctx, q, x.ResolucionID)
	if err != nil {
		return err
	}
	x.ElementosDesbloqueados = ElementosDesbloqueados(alcance)
	if x.ElementosDesbloqueados == nil {
		x.ElementosDesbloqueados = []proceso.Elemento{}
	}
	hs, err := proceso.Huellas(ctx, q, x.ProcesoID)
	if err != nil {
		return err
	}
	x.HuellasAnteriores, x.HuellasNuevas = []proceso.HuellaGuardada{}, []proceso.HuellaGuardada{}
	// Anteriores: las del último cierre previo a la solicitud. Nuevas: las del cierre de esta reapertura.
	anterior := 0
	for _, h := range hs {
		if h.ReaperturaID != nil && *h.ReaperturaID == x.ID {
			x.HuellasNuevas = append(x.HuellasNuevas, h)
		} else if anterior == 0 && h.CalculadaEn.Before(x.SolicitadaEn) {
			anterior = h.Cierre
		}
	}
	for _, h := range hs {
		if h.Cierre == anterior {
			x.HuellasAnteriores = append(x.HuellasAnteriores, h)
		}
	}
	return nil
}

// ObtenerReapertura devuelve la reapertura completa.
func ObtenerReapertura(ctx context.Context, q plataforma.Consultor, id string) (*Reapertura, error) {
	if !proceso.EsUUID(id) {
		return nil, noExisteReapertura()
	}
	x, err := escanearReapertura(q.QueryRow(ctx, `SELECT `+columnasReapertura+` WHERE x.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, noExisteReapertura()
	}
	if err != nil {
		return nil, err
	}
	return x, completar(ctx, q, x)
}

// ListarReaperturas devuelve el historial de reaperturas del proceso, la más reciente primero (FR-057).
func ListarReaperturas(ctx context.Context, q plataforma.Consultor, procesoID string) ([]*Reapertura, error) {
	filas, err := q.Query(ctx, `SELECT `+columnasReapertura+` WHERE x.proceso_id = $1 ORDER BY x.solicitada_en DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	xs, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (*Reapertura, error) { return escanearReapertura(f) })
	if err != nil {
		return nil, err
	}
	for _, x := range xs {
		if err := completar(ctx, q, x); err != nil {
			return nil, err
		}
	}
	return xs, nil
}

func bloquearReapertura(ctx context.Context, tx pgx.Tx, id string) (*Reapertura, error) {
	if !proceso.EsUUID(id) {
		return nil, noExisteReapertura()
	}
	x, err := escanearReapertura(tx.QueryRow(ctx, `SELECT `+columnasReapertura+` WHERE x.id = $1 FOR UPDATE OF x`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, noExisteReapertura()
	}
	return x, err
}

func exigirEstado(x *Reapertura, estado string) error {
	if x.Estado != estado {
		return proceso.NuevoRechazo(http.StatusConflict, "ESTADO_NO_PERMITIDO",
			fmt.Sprintf("La reapertura está %s; esta acción requiere que esté %s", x.Estado, estado))
	}
	return nil
}

// Solicitar pide reabrir un proceso listo para convocar con una resolución registrada (FR-050,
// RN-030, RN-033, RN-034, RN-050).
func (s *Servicio) Solicitar(ctx context.Context, procesoID, resolucionID string, e auditoria.Entrada) (*Reapertura, error) {
	if strings.TrimSpace(resolucionID) == "" {
		return nil, proceso.NuevoRechazo(http.StatusUnprocessableEntity, "RESOLUCION_REQUERIDA",
			"Para reabrir un proceso congelado se requiere una resolución registrada de la DIGEP")
	}
	var id string
	var leido *Reapertura
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := proceso.BloquearProceso(ctx, tx, procesoID, 0)
		if err != nil {
			return err
		}
		res, err := ObtenerResolucion(ctx, tx, resolucionID)
		if r, ok := proceso.ComoRechazo(err); ok && r.Status == http.StatusNotFound || err == nil && res.ProcesoID != procesoID {
			return proceso.NuevoRechazo(http.StatusUnprocessableEntity, "RESOLUCION_REQUERIDA",
				"La resolución indicada no está registrada para este proceso")
		}
		if err != nil {
			return err
		}
		var usada, pendiente bool
		if err := tx.QueryRow(ctx, `SELECT
			EXISTS (SELECT 1 FROM reapertura WHERE resolucion_id = $1 AND estado <> 'RECHAZADA'),
			EXISTS (SELECT 1 FROM reapertura WHERE proceso_id = $2 AND estado IN ('SOLICITADA', 'CONFIRMADA'))`,
			resolucionID, procesoID).Scan(&usada, &pendiente); err != nil {
			return err
		}
		switch {
		case usada:
			return proceso.NuevoRechazo(http.StatusConflict, "RESOLUCION_YA_USADA",
				fmt.Sprintf("La resolución %s ya sustentó una reapertura (RN-034)", res.Numero))
		case pendiente:
			return proceso.NuevoRechazo(http.StatusConflict, "REAPERTURA_PENDIENTE",
				"El proceso ya tiene una reapertura solicitada o en curso (RN-050)")
		case p.Estado != proceso.ListoParaConvocar:
			return proceso.NuevoRechazo(http.StatusConflict, "PROCESO_NO_REABRIBLE",
				"Solo se reabre un proceso listo para convocar (RN-033)")
		}
		if err := tx.QueryRow(ctx, `INSERT INTO reapertura (proceso_id, resolucion_id, solicitada_por) VALUES ($1, $2, $3)
			RETURNING id`, procesoID, resolucionID, e.Usuario).Scan(&id); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionSolicitar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": procesoID, "resolucion": res.Numero}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = ObtenerReapertura(ctx, tx, id)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

// Confirmar desbloquea los elementos del alcance y pasa el proceso a EN_CORRECCION (FR-051,
// FR-052, RN-031). Quien la solicitó no puede confirmarla. El manejador verifica antes las huellas.
func (s *Servicio) Confirmar(ctx context.Context, id string, versionVista int, e auditoria.Entrada) (*Reapertura, error) {
	var leido *Reapertura
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		x, err := bloquearReapertura(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := exigirEstado(x, Solicitada); err != nil {
			return err
		}
		if x.SolicitadaPor == e.Usuario {
			return proceso.NuevoRechazo(http.StatusForbidden, "SOLICITANTE_NO_PUEDE_CONFIRMAR",
				"Quien solicitó la reapertura no puede confirmarla (RN-031)")
		}
		p, err := proceso.BloquearProceso(ctx, tx, x.ProcesoID, versionVista)
		if err != nil {
			return err
		}
		if p.Estado != proceso.ListoParaConvocar {
			return proceso.NuevoRechazo(http.StatusConflict, "PROCESO_NO_REABRIBLE",
				"Solo se reabre un proceso listo para convocar (RN-033)")
		}
		if _, err := tx.Exec(ctx, `UPDATE reapertura SET estado = 'CONFIRMADA', decidida_por = $2, decidida_en = now() WHERE id = $1`,
			id, e.Usuario); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE proceso SET estado = 'EN_CORRECCION', version = version + 1 WHERE id = $1`, x.ProcesoID); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionConfirmar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": x.ProcesoID, "resolucion": x.ResolucionNumero}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = ObtenerReapertura(ctx, tx, id)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

func validarMotivo(motivo string) (string, error) {
	motivo = strings.TrimSpace(motivo)
	if n := utf8.RuneCountInString(motivo); n < 5 || n > 4000 {
		return "", proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS", "El motivo debe tener de 5 a 4000 caracteres")
	}
	return motivo, nil
}

// Rechazar rechaza una solicitud con su motivo; la resolución puede volver a presentarse.
func (s *Servicio) Rechazar(ctx context.Context, id, motivo string, e auditoria.Entrada) (*Reapertura, error) {
	motivo, err := validarMotivo(motivo)
	if err != nil {
		return nil, err
	}
	var leido *Reapertura
	err = plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		x, err := bloquearReapertura(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := exigirEstado(x, Solicitada); err != nil {
			return err
		}
		if x.SolicitadaPor == e.Usuario {
			return proceso.NuevoRechazo(http.StatusForbidden, "SOLICITANTE_NO_PUEDE_CONFIRMAR",
				"Quien solicitó la reapertura no puede decidirla (RN-031)")
		}
		if _, err := tx.Exec(ctx, `UPDATE reapertura SET estado = 'RECHAZADA', decidida_por = $2, decidida_en = now(),
			motivo_rechazo = $3 WHERE id = $1`, id, e.Usuario, motivo); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionRechazar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": x.ProcesoID, "resolucion": x.ResolucionNumero, "motivo": motivo}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = ObtenerReapertura(ctx, tx, id)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

// ultimoCierre devuelve las huellas del último cierre del proceso.
func ultimoCierre(ctx context.Context, q plataforma.Consultor, procesoID string) ([]proceso.HuellaGuardada, error) {
	hs, err := proceso.Huellas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	var out []proceso.HuellaGuardada
	for _, h := range hs {
		if h.Cierre == hs[0].Cierre {
			out = append(out, h)
		}
	}
	return out, nil
}

// Cancelar descarta una corrección confirmada (RN-051, FR-079): lo vigente vuelve a ser lo
// congelado en el último cierre (desde su snapshot), las versiones y cargas en curso de la
// corrección se descartan, el proceso vuelve a LISTO_PARA_CONVOCAR con sus huellas vigentes y la
// resolución queda usada.
func (s *Servicio) Cancelar(ctx context.Context, id, motivo string, doc *Documento, e auditoria.Entrada) (*Reapertura, error) {
	motivo, err := validarMotivo(motivo)
	if err != nil {
		return nil, err
	}
	if _, err := s.validarDocumento(ctx, doc); err != nil {
		return nil, err
	}
	var leido *Reapertura
	err = plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		x, err := bloquearReapertura(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := exigirEstado(x, Confirmada); err != nil {
			return err
		}
		p, err := proceso.BloquearProceso(ctx, tx, x.ProcesoID, 0)
		if err != nil {
			return err
		}
		if p.Estado != proceso.EnCorreccion {
			return proceso.NuevoRechazo(http.StatusConflict, "ESTADO_NO_PERMITIDO", "El proceso no está en corrección")
		}
		restaurados, err := s.restaurarCongelado(ctx, tx, p, e.Usuario)
		if err != nil {
			return err
		}
		const descarte = "Corrección cancelada por resolución de la DIGEP"
		if _, err := tx.Exec(ctx, `UPDATE padron_version SET estado = 'NO_APROBADO', motivo_rechazo = $2, decidido_por = $3,
			decidido_en = now() WHERE proceso_id = $1 AND estado IN ('ESPERANDO_SEGUNDA_CARGA', 'PENDIENTE_APROBACION')`,
			p.ID, descarte, e.Usuario); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE carga SET estado = 'NO_APROBADA', motivo_estado = $2
			WHERE reapertura_id = $1 AND estado = 'ACEPTADA'`, id, descarte); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reapertura SET estado = 'CANCELADA', cancelada_por = $2, cancelada_en = now(),
			motivo_cancelacion = $3, documento_cancelacion = $4, documento_cancelacion_sha256 = $5 WHERE id = $1`,
			id, e.Usuario, motivo, s.Cifrador.Cifrar(doc.Contenido), carga.SHA256(doc.Contenido)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE proceso SET estado = 'LISTO_PARA_CONVOCAR', version = version + 1 WHERE id = $1`, p.ID); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionCancelar, "reapertura", id
		e.Detalle = map[string]any{"proceso_id": p.ID, "resolucion": x.ResolucionNumero, "motivo": motivo,
			"documento_sha256": carga.SHA256(doc.Contenido), "restaurados": restaurados}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = ObtenerReapertura(ctx, tx, id)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

// restaurarCongelado vuelve a hacer vigente, desde el snapshot verificado del último cierre, cada
// elemento cuya versión vigente ya no es la congelada.
func (s *Servicio) restaurarCongelado(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, usuario string) ([]string, error) {
	hs, err := ultimoCierre(ctx, tx, p.ID)
	if err != nil {
		return nil, err
	}
	restaurados := []string{}
	for _, h := range hs {
		f := proceso.Fuentes[h.Elemento]
		vigente, err := f.Vigente(ctx, tx, p.ID)
		if err != nil {
			return nil, err
		}
		if vigente == h.VersionID {
			continue
		}
		var snap []byte
		if err := tx.QueryRow(ctx, `SELECT snapshot FROM huella WHERE proceso_id = $1 AND cierre = $2 AND elemento = $3`,
			p.ID, h.Cierre, string(h.Elemento)).Scan(&snap); err != nil {
			return nil, err
		}
		texto, err := proceso.LeerSnapshot(s.Cifrador, snap)
		if err != nil {
			return nil, err
		}
		if proceso.Huella(texto) != h.Valor {
			return nil, proceso.NuevoRechazo(http.StatusConflict, "SIN_FUENTE_VALIDA",
				fmt.Sprintf("El snapshot de %s no coincide con su huella; verifique la integridad del proceso", h.Elemento))
		}
		if _, err := f.Restaurar(ctx, tx, proceso.Restauracion{Proceso: p, VersionCongelada: h.VersionID, Canonico: texto,
			OrdenadaPor: usuario, Cifrador: s.Cifrador}); err != nil {
			return nil, err
		}
		restaurados = append(restaurados, string(h.Elemento))
	}
	return restaurados, nil
}
