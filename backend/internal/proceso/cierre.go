package proceso

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
)

// AccionMarcarListo es la acción de auditoría del cierre.
const AccionMarcarListo = "PROCESO_MARCAR_LISTO"

// CierreInfo describe un cierre: su número y, si cierra una corrección, su reapertura y resolución.
type CierreInfo struct {
	Numero       int
	ReaperturaID *string
	Resolucion   *string
}

// DespuesDeCerrar, si no es nil, se llama dentro de la transacción del cierre con las huellas
// recién calculadas. La publicación (historia 8) lo usa para encolar la fila CIERRE o CORRECCION.
var DespuesDeCerrar func(ctx context.Context, tx pgx.Tx, p *Proceso, info CierreInfo, huellas []HuellaGuardada) error

// AntesDeRecerrar lo provee el paquete de corrección (historia 7): con el proceso EN_CORRECCION
// compara lo congelado con lo corregido, exige que coincida con el alcance de la resolución
// (RN-037), guarda el informe de cambios y cierra la reapertura. Devuelve la reapertura y el número
// de la resolución.
var AntesDeRecerrar func(ctx context.Context, tx pgx.Tx, p *Proceso) (reaperturaID, resolucion string, err error)

// ReaperturaActiva devuelve la reapertura CONFIRMADA del proceso, si la hay.
func ReaperturaActiva(ctx context.Context, q plataforma.Consultor, procesoID string) (*string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id FROM reapertura WHERE proceso_id = $1 AND estado = 'CONFIRMADA'`, procesoID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// Incoherencias reúne lo que de la oferta y el padrón aprobados no cumple la configuración
// vigente (RN-016).
func Incoherencias(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error) {
	var out []string
	for _, e := range ElementosCierre {
		f := Fuentes[e]
		if f.Incoherencias == nil {
			continue
		}
		xs, err := f.Incoherencias(ctx, q, procesoID)
		if err != nil {
			return nil, err
		}
		out = append(out, xs...)
	}
	return out, nil
}

// MarcarListo cierra la preparación (FR-026 a FR-028): comprueba que no falte nada, calcula y
// guarda las tres huellas con su snapshot, congela el proceso y audita, en una sola transacción.
func MarcarListo(ctx context.Context, pool *pgxpool.Pool, cif *plataforma.Cifrador, procesoID string, versionVista int, e auditoria.Entrada) (*Proceso, []HuellaGuardada, error) {
	var p *Proceso
	var huellas []HuellaGuardada
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		var err error
		if p, err = BloquearProceso(ctx, tx, procesoID, 0); err != nil {
			return err
		}
		if versionVista != p.Version {
			return NuevoRechazo(http.StatusConflict, "VERSION_DESACTUALIZADA",
				fmt.Sprintf("El proceso cambió (versión %d); vuelva a cargar los datos", p.Version))
		}
		if p.Estado != EnPreparacion && p.Estado != EnCorreccion {
			return ExigirModificableCierre(p)
		}
		incoherencias, err := Incoherencias(ctx, tx, procesoID)
		if err != nil {
			return err
		}
		if len(incoherencias) > 0 {
			r := NuevoRechazo(http.StatusUnprocessableEntity, "INCOHERENTE_CON_CONFIGURACION",
				"La oferta o el padrón aprobados no cumplen la configuración vigente; vuelva a cargarlos")
			r.Faltantes = incoherencias
			return r
		}
		faltantes, err := Preparacion(ctx, tx, procesoID)
		if err != nil {
			return err
		}
		if len(faltantes) > 0 {
			r := NuevoRechazo(http.StatusUnprocessableEntity, "PROCESO_INCOMPLETO",
				"Al proceso le falta algo para marcarlo listo para convocar")
			r.Faltantes = faltantes
			return r
		}
		info := CierreInfo{}
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(cierre), 0) + 1 FROM huella WHERE proceso_id = $1`, procesoID).Scan(&info.Numero); err != nil {
			return err
		}
		cierre := info.Numero
		if p.Estado == EnCorreccion {
			if AntesDeRecerrar == nil {
				return NuevoRechazo(http.StatusConflict, "ESTADO_NO_PERMITIDO", "La corrección no está disponible")
			}
			rid, res, err := AntesDeRecerrar(ctx, tx, p)
			if err != nil {
				return err
			}
			info.ReaperturaID, info.Resolucion = &rid, &res
		}
		for _, el := range ElementosCierre {
			f := Fuentes[el]
			versionID, err := f.Vigente(ctx, tx, procesoID)
			if err != nil {
				return err
			}
			texto, err := f.Canonico(ctx, tx, versionID)
			if err != nil {
				return err
			}
			snap, err := Snapshot(cif, texto)
			if err != nil {
				return err
			}
			h := HuellaGuardada{Cierre: cierre, Elemento: el, VersionID: versionID, Algoritmo: "SHA-256", Valor: Huella(texto),
				CalculadaPor: e.Usuario, ReaperturaID: info.ReaperturaID}
			if err := tx.QueryRow(ctx, `INSERT INTO huella (proceso_id, cierre, elemento, version_id, valor, snapshot, calculada_por, reapertura_id)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING calculada_en`,
				procesoID, cierre, string(el), versionID, h.Valor, snap, e.Usuario, info.ReaperturaID).Scan(&h.CalculadaEn); err != nil {
				return err
			}
			h.CalculadaEn = h.CalculadaEn.UTC()
			huellas = append(huellas, h)
		}
		if err := tx.QueryRow(ctx, `UPDATE proceso SET estado = 'LISTO_PARA_CONVOCAR', version = version + 1
			WHERE id = $1 RETURNING `+columnas, procesoID).Scan(&p.ID, &p.Anio, &p.Periodo, &p.Estado, &p.EstadoPrevio,
			&p.Version, &p.CreadoPor, &p.CreadoEn); err != nil {
			return err
		}
		if DespuesDeCerrar != nil {
			if err := DespuesDeCerrar(ctx, tx, p, info, huellas); err != nil {
				return err
			}
		}
		detalle := map[string]any{"cierre": cierre}
		if info.ReaperturaID != nil {
			detalle["reapertura_id"], detalle["resolucion"] = *info.ReaperturaID, *info.Resolucion
		}
		for _, h := range huellas {
			detalle[string(h.Elemento)] = h.Valor
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Detalle = AccionMarcarListo, "proceso", procesoID, detalle
		return auditoria.Registrar(ctx, tx, e)
	})
	return p, huellas, err
}

// ExigirModificableCierre explica por qué un proceso que no está en preparación no se cierra en
// esta historia (el cierre desde EN_CORRECCION llega con la historia 7).
func ExigirModificableCierre(p *Proceso) error {
	switch p.Estado {
	case ListoParaConvocar:
		return NuevoRechazo(http.StatusConflict, "PROCESO_CONGELADO", "El proceso ya está listo para convocar")
	case IntegridadComprometida:
		return NuevoRechazo(http.StatusConflict, "INTEGRIDAD_COMPROMETIDA", "El proceso está bloqueado por un incidente de integridad")
	default:
		return NuevoRechazo(http.StatusConflict, "ESTADO_NO_PERMITIDO", "El proceso no se puede cerrar en su estado actual")
	}
}
