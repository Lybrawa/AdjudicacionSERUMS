package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/adjudicacion"
	"serums/backend/internal/adjudicacion/casosdeuso"
	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Cerrar cierra la sala cuando 0 turnos quedan pendientes y emite el acta inmutable verificable (FR-009).
func (a Almacen) Cerrar(ctx context.Context, salaID, conductor string) (acta casosdeuso.ActaSalaVista, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, _, _, _, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estado string
		if err := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estado); err != nil {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala no ha sido abierta")
		}
		if estado == "CERRADA" {
			return proceso.Conflicto("SALA_YA_CERRADA", "La sala ya fue cerrada")
		}

		var total, pendientes, adj, des, aus int
		if err := tx.QueryRow(ctx, `SELECT count(*),
			count(*) FILTER (WHERE estado IN ('PENDIENTE','EN_CURSO')),
			count(*) FILTER (WHERE estado = 'ADJUDICADO'),
			count(*) FILTER (WHERE estado = 'DESISTIDO'),
			count(*) FILTER (WHERE estado = 'AUSENTE')
			FROM estado_turno_sala WHERE sala_id = $1`, salaID).Scan(&total, &pendientes, &adj, &des, &aus); err != nil {
			return err
		}
		if pendientes > 0 {
			return proceso.Conflicto("TURNOS_PENDIENTES", "Aún existen turnos pendientes o en curso; resuélvalos antes de cerrar la sala")
		}

		evCierre, err := a.registrarEvento(ctx, tx, salaID, "SALA_CERRADA", conductor, "conductor_sala", map[string]any{
			"totalTurnos": total, "adjudicados": adj, "desistidos": des, "ausentes": aus,
		})
		if err != nil {
			return err
		}

		firmantes := []string{conductor, "representante_digep"}
		huellaActa := adjudicacion.HuellaObjeto(map[string]any{
			"salaId": salaID, "totalTurnos": total, "adjudicados": adj,
			"desistidos": des, "ausentes": aus, "hashBitacoraFinal": evCierre.Hash,
		})

		_, e1 := tx.Exec(ctx, `UPDATE sala_viva SET estado = 'CERRADA', cerrada_en = clock_timestamp() WHERE sala_id = $1`, salaID)
		e2 := tx.QueryRow(ctx, `INSERT INTO acta_sala
			(sala_id, total_turnos, adjudicados, desistidos, ausentes, hash_bitacora_final, huella_acta, rotulo_firma, firmantes, cerrada_por)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, emitida_en`,
			salaID, total, adj, des, aus, evCierre.Hash, huellaActa, adjudicacion.RotuloFirmaNoCualificada, aJSON(firmantes), conductor).Scan(&acta.ID, &acta.EmitidaEn)
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: conductor, Rol: "conductor_sala", Accion: "SALA_CERRAR",
			ElementoTipo: "acta_sala", ElementoID: acta.ID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "sala_id": salaID, "huella_acta": huellaActa},
		})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return acta, err
	}
	return a.ObtenerActa(ctx, salaID)
}

// ObtenerActa devuelve el acta inmutable de la sala y verifica la cadena de hashes de evento_sala (FR-009).
func (a Almacen) ObtenerActa(ctx context.Context, salaID string) (acta casosdeuso.ActaSalaVista, err error) {
	var firmantesRaw []byte
	err = a.Pool.QueryRow(ctx, `SELECT id, sala_id, total_turnos, adjudicados, desistidos, ausentes,
		hash_bitacora_final, huella_acta, rotulo_firma, firmantes, cerrada_por, emitida_en
		FROM acta_sala WHERE sala_id = $1`, salaID).Scan(
		&acta.ID, &acta.SalaID, &acta.TotalTurnos, &acta.Adjudicados, &acta.Desistidos, &acta.Ausentes,
		&acta.HashBitacoraFinal, &acta.HuellaActa, &acta.RotuloFirma, &firmantesRaw, &acta.CerradaPor, &acta.EmitidaEn,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return acta, proceso.NoEncontrado("ACTA_NO_ENCONTRADA", "La sala aún no tiene acta de cierre")
	}
	if err != nil {
		return
	}
	_ = json.Unmarshal(firmantesRaw, &acta.Firmantes)
	acta.Eventos, err = a.EventosDesde(ctx, salaID, 0)
	if err != nil {
		return
	}
	acta.CadenaValida = adjudicacion.VerificarCadena(acta.Eventos) && len(acta.Eventos) > 0 && acta.Eventos[len(acta.Eventos)-1].Hash == acta.HashBitacoraFinal
	return acta, nil
}

// AnularAdjudicacion declara NULA una adjudicación por control posterior sin alterar la bitácora (FR-011).
func (a Almacen) AnularAdjudicacion(ctx context.Context, adjID, resolucion, motivo, actor string) (res casosdeuso.ControlPosteriorResultado, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		var estado, usuario, procesoID string
		err := tx.QueryRow(ctx, `SELECT adj.estado, adj.usuario, sv.proceso_id
			FROM adjudicacion adj JOIN sala_viva sv ON sv.sala_id = adj.sala_id
			WHERE adj.id = $1 FOR UPDATE OF adj`, adjID).Scan(&estado, &usuario, &procesoID)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("ADJUDICACION_NO_ENCONTRADA", "No se encontró la adjudicación indicada")
		}
		if err != nil {
			return err
		}
		if estado != "VIGENTE" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se puede anular una adjudicación vigente")
		}
		_, e1 := tx.Exec(ctx, `UPDATE adjudicacion SET estado = 'NULA' WHERE id = $1`, adjID)
		e2 := tx.QueryRow(ctx, `INSERT INTO control_posterior_adjudicacion
			(adjudicacion_id, tipo, resolucion, motivo, registrado_por, rol)
			VALUES ($1,'NULIDAD',$2,$3,$4,'comite_central') RETURNING id`,
			adjID, resolucion, motivo, actor).Scan(&res.ControlID)
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: actor, Rol: "comite_central", Accion: "ADJUDICACION_ANULAR",
			ElementoTipo: "adjudicacion", ElementoID: adjID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "resolucion": resolucion, "motivo": motivo},
		})
		res.AdjudicacionID = adjID
		res.Tipo = "NULIDAD"
		res.EstadoAdjudicacion = "NULA"
		return primeroErr(e1, e2, e3)
	})
	return
}

// RegistrarIncidencia registra ABANDONO (3 procesos) o RENUNCIA_INJUSTIFICADA (2 procesos) (FR-012).
func (a Almacen) RegistrarIncidencia(ctx context.Context, adjID, tipo, resolucion, motivo, actor string) (res casosdeuso.ControlPosteriorResultado, err error) {
	procesosInhab, err := adjudicacion.ProcesosInhabilitacion(tipo)
	if err != nil {
		return res, err
	}
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		var estado, usuario, procesoID, tipoDoc, numDoc string
		err := tx.QueryRow(ctx, `SELECT adj.estado, adj.usuario, sv.proceso_id, i.tipo_documento, i.numero_documento
			FROM adjudicacion adj
			JOIN sala_viva sv ON sv.sala_id = adj.sala_id
			JOIN identidad_postulante i ON i.usuario = adj.usuario
			WHERE adj.id = $1 FOR UPDATE OF adj`, adjID).Scan(&estado, &usuario, &procesoID, &tipoDoc, &numDoc)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("ADJUDICACION_NO_ENCONTRADA", "No se encontró la adjudicación indicada")
		}
		if err != nil {
			return err
		}
		if estado != "VIGENTE" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se puede registrar incidencia sobre una adjudicación vigente")
		}
		_, e1 := tx.Exec(ctx, `UPDATE adjudicacion SET estado = $2 WHERE id = $1`, adjID, tipo)
		e2 := tx.QueryRow(ctx, `INSERT INTO control_posterior_adjudicacion
			(adjudicacion_id, tipo, resolucion, motivo, registrado_por, rol)
			VALUES ($1,$2,$3,$4,$5,'coordinador_regional') RETURNING id`,
			adjID, tipo, resolucion, motivo, actor).Scan(&res.ControlID)
		_, e3 := tx.Exec(ctx, `INSERT INTO inhabilitacion_serums
			(usuario, tipo_documento, numero_documento, proceso_origen_id, causal, procesos_inhabilitacion, control_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			usuario, tipoDoc, numDoc, procesoID, tipo, procesosInhab, res.ControlID)
		e4 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: actor, Rol: "coordinador_regional", Accion: "ADJUDICACION_INCIDENCIA",
			ElementoTipo: "adjudicacion", ElementoID: adjID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "tipo": tipo, "procesos_inhabilitacion": procesosInhab},
		})
		res.AdjudicacionID = adjID
		res.Tipo = tipo
		res.EstadoAdjudicacion = tipo
		res.ProcesosInhabilitacion = procesosInhab
		return primeroErr(e1, e2, e3, e4)
	})
	return
}
