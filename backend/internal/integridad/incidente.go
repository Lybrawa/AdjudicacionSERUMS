package integridad

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

// AccionDetectar es la acción de auditoría de un incidente detectado.
const AccionDetectar = "INCIDENTE_DETECTAR"

// InformeImpacto son los registros alterados y las adjudicaciones que dependen de ellos (RN-047).
type InformeImpacto struct {
	RegistrosAlterados      []proceso.Cambio `json:"registros_alterados"`
	AdjudicacionesAfectadas []string         `json:"adjudicaciones_afectadas"`
}

// ultimoCierre devuelve el número del último cierre y sus huellas con su snapshot.
func ultimoCierre(ctx context.Context, q plataforma.Consultor, procesoID string) (int, map[proceso.Elemento]huellaCierre, error) {
	filas, err := q.Query(ctx, `SELECT cierre, elemento, version_id, valor, snapshot FROM huella
		WHERE proceso_id = $1 AND cierre = (SELECT max(cierre) FROM huella WHERE proceso_id = $1)`, procesoID)
	if err != nil {
		return 0, nil, err
	}
	defer filas.Close()
	cierre := 0
	out := map[proceso.Elemento]huellaCierre{}
	for filas.Next() {
		var h huellaCierre
		var e string
		if err := filas.Scan(&cierre, &e, &h.versionID, &h.valor, &h.snapshot); err != nil {
			return 0, nil, err
		}
		out[proceso.Elemento(e)] = h
	}
	return cierre, out, filas.Err()
}

type huellaCierre struct {
	versionID, valor string
	snapshot         []byte
}

// AbrirIncidente, en una sola transacción: guarda el estado previo y pasa el proceso a
// INTEGRIDAD_COMPROMETIDA, crea el incidente con la evidencia cifrada y el informe de impacto,
// audita con el usuario sistema, avisa al Aprobador y al Auditor y encola la fila INCIDENTE
// (RN-045, FR-073, FR-074, FR-076).
func (s *Servicio) AbrirIncidente(ctx context.Context, procesoID, origen string, alterados []proceso.Elemento, solicitante auditoria.Entrada) (*string, error) {
	var id string
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := proceso.BloquearProceso(ctx, tx, procesoID, 0)
		if err != nil {
			return err
		}
		if p.Estado == proceso.IntegridadComprometida {
			return tx.QueryRow(ctx, `SELECT id FROM incidente WHERE proceso_id = $1 ORDER BY detectado_en DESC LIMIT 1`, procesoID).Scan(&id)
		}
		_, huellas, err := ultimoCierre(ctx, tx, procesoID)
		if err != nil {
			return err
		}
		evidencia := map[string]string{}
		var informe InformeImpacto
		var publicadas = map[string]string{}
		var nombres []string
		for _, e := range alterados {
			h := huellas[e]
			actual, err := proceso.Fuentes[e].Canonico(ctx, tx, h.versionID)
			if err != nil {
				return err
			}
			evidencia[string(e)] = actual
			congelado, err := proceso.LeerSnapshot(s.Cifrador, h.snapshot)
			if err == nil {
				informe.RegistrosAlterados = append(informe.RegistrosAlterados, proceso.DiferenciasCanonicas(e, congelado, actual)...)
			}
			publicadas[claveElemento[e]] = h.valor
			nombres = append(nombres, claveElemento[e])
		}
		if informe.RegistrosAlterados == nil {
			informe.RegistrosAlterados = []proceso.Cambio{}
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
		if informe.AdjudicacionesAfectadas == nil {
			informe.AdjudicacionesAfectadas = []string{}
		}
		textoEvidencia, err := json.Marshal(evidencia)
		if err != nil {
			return err
		}
		cifrada, err := proceso.Snapshot(s.Cifrador, string(textoEvidencia))
		if err != nil {
			return err
		}
		elementos := make([]string, len(alterados))
		for i, e := range alterados {
			elementos[i] = string(e)
		}
		if err := tx.QueryRow(ctx, `INSERT INTO incidente (proceso_id, origen, elementos, estado_proceso_previo, hay_adjudicaciones,
			evidencia, informe_impacto) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			procesoID, origen, elementos, p.Estado, hay, cifrada, informe).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE proceso SET estado_previo = estado, estado = 'INTEGRIDAD_COMPROMETIDA',
			version = version + 1 WHERE id = $1`, procesoID); err != nil {
			return err
		}
		texto := fmt.Sprintf("Incidente de integridad en el proceso %s: no coincide la huella de %s. El proceso quedó bloqueado.",
			p.Nombre(), strings.Join(nombres, ", "))
		for _, rol := range []string{"aprobador_digep", "auditor"} {
			if _, err := tx.Exec(ctx, `INSERT INTO aviso (rol_destino, proceso_id, incidente_id, texto) VALUES ($1, $2, $3, $4)`,
				rol, procesoID, id, texto); err != nil {
				return err
			}
		}
		if s.Firmante != nil {
			descripcion := "Se detectó una alteración en: " + strings.Join(nombres, ", ") + ". El proceso está bloqueado."
			if _, err := s.Firmante.Encolar(ctx, tx, p, publicacion.TipoIncidente, publicadas, nil, descripcion); err != nil {
				return err
			}
		}
		return auditoria.Registrar(ctx, tx, auditoria.Entrada{Usuario: auditoria.UsuarioSistema, Rol: "-", IP: solicitante.IP,
			Accion: AccionDetectar, ElementoTipo: "incidente", ElementoID: id, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "origen": origen, "elementos": elementos, "solicitado_por": solicitadoPor(solicitante)}})
	})
	if err != nil {
		return nil, err
	}
	return &id, nil
}
