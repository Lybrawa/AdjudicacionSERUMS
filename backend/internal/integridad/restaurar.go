package integridad

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Acciones de auditoría de la respuesta a un incidente.
const (
	AccionRestaurar = "INCIDENTE_RESTAURAR"
	AccionResolver  = "INCIDENTE_RESOLVER"
)

// Fuentes de restauración.
const (
	FuenteSnapshot        = "SNAPSHOT"
	FuenteArchivoOriginal = "ARCHIVO_ORIGINAL"
)

type incidenteFila struct {
	id, procesoID, estado, estadoPrevio string
	elementos                           []string
}

func bloquearIncidente(ctx context.Context, tx pgx.Tx, id string) (*incidenteFila, error) {
	if !proceso.EsUUID(id) {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El incidente no existe")
	}
	var f incidenteFila
	err := tx.QueryRow(ctx, `SELECT id, proceso_id, estado, estado_proceso_previo, elementos FROM incidente WHERE id = $1 FOR UPDATE`,
		id).Scan(&f.id, &f.procesoID, &f.estado, &f.estadoPrevio, &f.elementos)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "El incidente no existe")
	}
	return &f, err
}

// fuenteValida busca la primera fuente cuya forma canónica dé la huella publicada: el snapshot y,
// si no, el archivo original de la carga aprobada (RN-046). Un error de la base se devuelve: no
// equivale a que no haya fuente, que dejaría el incidente esperando una resolución.
func (s *Servicio) fuenteValida(ctx context.Context, q plataforma.Consultor, e proceso.Elemento, h huellaCierre) (string, string, bool, error) {
	if texto, err := proceso.LeerSnapshot(s.Cifrador, h.snapshot); err == nil && proceso.Huella(texto) == h.valor {
		return texto, FuenteSnapshot, true, nil
	}
	if f := proceso.Fuentes[e]; f.CanonicoArchivo != nil {
		texto, err := f.CanonicoArchivo(ctx, q, s.Cifrador, h.versionID)
		if err != nil && !errors.Is(err, proceso.ErrFuenteNoValida) {
			return "", "", false, err
		}
		if err == nil && proceso.Huella(texto) == h.valor {
			return texto, FuenteArchivoOriginal, true, nil
		}
	}
	return "", "", false, nil
}

// Restaurar recupera la última versión cuya huella coincide con la publicada (FR-075, RN-046). Con
// adjudicaciones no restaura (FR-077) y, sin una fuente válida, deja el incidente esperando una
// resolución; en ambos casos responde 409 después de guardar el nuevo estado del incidente.
func (s *Servicio) Restaurar(ctx context.Context, incidenteID string, e auditoria.Entrada) (*Incidente, error) {
	var posterior error
	var leido *Incidente
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		inc, err := bloquearIncidente(ctx, tx, incidenteID)
		if err != nil {
			return err
		}
		if inc.estado != "ABIERTO" {
			return proceso.NuevoRechazo(http.StatusConflict, "INCIDENTE_NO_ABIERTO", "Solo se restaura un incidente abierto")
		}
		p, err := proceso.BloquearProceso(ctx, tx, inc.procesoID, 0)
		if err != nil {
			return err
		}
		esperar := func(codigo, detalle string, hay bool) error {
			if _, err := tx.Exec(ctx, `UPDATE incidente SET estado = 'ESPERANDO_RESOLUCION', hay_adjudicaciones = hay_adjudicaciones OR $2
				WHERE id = $1`, incidenteID, hay); err != nil {
				return err
			}
			posterior = proceso.NuevoRechazo(http.StatusConflict, codigo, detalle)
			e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado = AccionRestaurar, "incidente", incidenteID, auditoria.Rechazado
			e.Detalle = map[string]any{"proceso_id": inc.procesoID, "codigo": codigo}
			return auditoria.Registrar(ctx, tx, e)
		}
		hay, err := s.adjudicaciones().HayAdjudicaciones(ctx, inc.procesoID)
		if err != nil {
			return err
		}
		if hay {
			return esperar("HAY_ADJUDICACIONES", "Ya hay adjudicaciones: el sistema no restaura; la DIGEP resuelve por resolución", true)
		}
		cierre, huellas, err := ultimoCierre(ctx, tx, inc.procesoID)
		if err != nil {
			return err
		}
		textos := map[proceso.Elemento]string{}
		fuente := FuenteSnapshot
		for _, nombre := range inc.elementos {
			el := proceso.Elemento(nombre)
			texto, f, ok, err := s.fuenteValida(ctx, tx, el, huellas[el])
			if err != nil {
				return err
			}
			if !ok {
				return esperar("SIN_FUENTE_VALIDA", "Ninguna fuente reproduce la huella publicada de "+nombre+
					"; la restauración desde el respaldo cifrado es un procedimiento manual", false)
			}
			if f == FuenteArchivoOriginal {
				fuente = f
			}
			textos[el] = texto
		}
		versiones := map[string]any{}
		for el, texto := range textos {
			id, err := proceso.Fuentes[el].Restaurar(ctx, tx, proceso.Restauracion{Proceso: p, VersionCongelada: huellas[el].versionID,
				Canonico: texto, IncidenteID: incidenteID, OrdenadaPor: e.Usuario, Cifrador: s.Cifrador})
			if err != nil {
				return err
			}
			versiones[string(el)] = id
			h := huellas[el]
			h.versionID = id
			if h.snapshot, err = proceso.Snapshot(s.Cifrador, texto); err != nil {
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
			if _, err := tx.Exec(ctx, `INSERT INTO huella (proceso_id, cierre, elemento, version_id, valor, snapshot, incidente_id, calculada_por)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, inc.procesoID, cierre+1, string(el), h.versionID, h.valor, h.snapshot,
				incidenteID, e.Usuario); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE proceso SET estado = estado_previo, estado_previo = NULL, version = version + 1
			WHERE id = $1`, inc.procesoID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE incidente SET estado = 'RESTAURADO', fuente_restauracion = $2, restaurado_por = $3,
			restaurado_en = now() WHERE id = $1`, incidenteID, fuente, e.Usuario); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado = AccionRestaurar, "incidente", incidenteID, auditoria.Permitido
		e.Detalle = map[string]any{"proceso_id": inc.procesoID, "fuente": fuente, "versiones_restauradas": versiones,
			"cierre": cierre + 1, "ordenado_por": e.Usuario}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		leido, err = Obtener(ctx, tx, incidenteID)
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
