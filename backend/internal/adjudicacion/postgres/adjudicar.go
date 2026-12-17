package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/adjudicacion"
	"serums/backend/internal/adjudicacion/casosdeuso"
	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Adjudicar ejecuta la adjudicación atómica e idempotente de una plaza (Principio I, FR-004 a FR-007).
// Bloquea en orden fijo (sala_viva -> estado_turno_sala -> cupo_plaza) evitando deadlocks y duplicados.
func (a Almacen) Adjudicar(ctx context.Context, salaID, cupoID, claveIdem, actor string, esRegistrador bool, motivoContingencia string) (constancia casosdeuso.ConstanciaAdjudicacion, err error) {
	modo := "AUTONOMO"
	rolActor := "postulante"
	if esRegistrador {
		modo = "CONTINGENCIA"
		rolActor = "registrador"
	}

	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		// 1. Bloquear sala_viva
		var programaID, procesoID, fase, profesion, estadoSala string
		var turnoActual int
		if err := tx.QueryRow(ctx, `SELECT programa_id, proceso_id, fase, profesion, estado, turno_actual
			FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&programaID, &procesoID, &fase, &profesion, &estadoSala, &turnoActual); err != nil {
			return proceso.NoEncontrado("SALA_NO_ENCONTRADA", "La sala no está abierta")
		}

		// 2. Idempotencia: si ya existe una adjudicación en esta sala con esa clave_idempotencia, devolverla
		var prev casosdeuso.ConstanciaAdjudicacion
		errPrev := tx.QueryRow(ctx, `SELECT adj.id, adj.sala_id, adj.turno_id, c.codigo_renipress, est.nombre,
			adj.modo, COALESCE(adj.registrador_usuario,''), adj.estado, adj.huella_constancia, adj.adjudicado_en
			FROM adjudicacion adj
			JOIN cupo_plaza c ON c.id = adj.cupo_id
			JOIN establecimiento est ON est.codigo_renipress = c.codigo_renipress
			WHERE adj.sala_id = $1 AND adj.clave_idempotencia = $2`, salaID, claveIdem).Scan(
			&prev.ID, &prev.SalaID, &prev.TurnoID, &prev.CodigoRenipress, &prev.Establecimiento,
			&prev.Modo, &prev.RegistradorUsuario, &prev.Estado, &prev.HuellaConstancia, &prev.AdjudicadoEn,
		)
		if errPrev == nil {
			prev.RotuloFirma = adjudicacion.RotuloFirmaNoCualificada
			constancia = prev
			return nil
		}

		// 3. Bloquear turno EN_CURSO
		var turnoID, expedienteID, titularUsuario, turnoEstado string
		var numTurno, intentos int
		var venceEn time.Time
		var ahora time.Time
		errT := tx.QueryRow(ctx, `SELECT et.turno_id, t.expediente_id, t.usuario, et.estado, et.numero_turno, et.intentos, et.vence_en, clock_timestamp()
			FROM estado_turno_sala et
			JOIN turno_adjudicacion t ON t.id = et.turno_id
			WHERE et.sala_id = $1 AND et.estado = 'EN_CURSO' FOR UPDATE OF et`, salaID).Scan(
			&turnoID, &expedienteID, &titularUsuario, &turnoEstado, &numTurno, &intentos, &venceEn, &ahora,
		)
		if errors.Is(errT, pgx.ErrNoRows) {
			return proceso.Conflicto("TURNO_NO_ACTIVO", "No hay un turno activo en la sala")
		}
		if errT != nil {
			return errT
		}
		if !esRegistrador && titularUsuario != actor {
			return proceso.Prohibido("FUERA_DE_TURNO", "Solo el postulante en turno actual puede adjudicar")
		}

		// Consultar si el postulante nació en el extranjero (Instructivo 10.1.8)
		var nacioExtranjero bool
		_ = tx.QueryRow(ctx, `SELECT COALESCE(h.nacio_en_extranjero, false)
			FROM expediente_inscripcion e
			JOIN apertura_inscripcion ap ON ap.proceso_id = e.proceso_id
			JOIN padron_version pv ON pv.id = ap.padron_id
			JOIN identidad_postulante i ON i.usuario = e.usuario
			JOIN postulante_habilitado h ON h.carga_id = pv.carga_a_id
				AND h.tipo_documento = i.tipo_documento
				AND h.numero_documento = i.numero_documento
				AND h.profesion_codigo = e.profesion
			WHERE e.id = $1`, expedienteID).Scan(&nacioExtranjero)

		// 4. Bloquear cupo_plaza
		var renipress, estNombre, profPlaza string
		var esFfaaPnp bool
		var disponibles int
		errC := tx.QueryRow(ctx, `SELECT c.codigo_renipress, est.nombre, c.profesion_codigo, c.es_ffaa_pnp, c.disponibles
			FROM cupo_plaza c
			JOIN establecimiento est ON est.codigo_renipress = c.codigo_renipress
			WHERE c.id = $1 AND c.proceso_id = $2 AND c.fase = $3 FOR UPDATE OF c`, cupoID, procesoID, fase).Scan(
			&renipress, &estNombre, &profPlaza, &esFfaaPnp, &disponibles,
		)
		if errors.Is(errC, pgx.ErrNoRows) {
			return proceso.NoEncontrado("PLAZA_NO_ENCONTRADA", "La plaza seleccionada no pertenece a esta fase")
		}
		if errC != nil {
			return errC
		}
		if profPlaza != profesion {
			return proceso.Prohibido("PROFESION_DISTINTA", "La plaza seleccionada corresponde a otra profesión")
		}

		reglas := leerReglasSala(ctx, tx, procesoID)
		if err := adjudicacion.ValidarEleccionPlaza(estadoSala, turnoEstado, ahora, venceEn, intentos, reglas.IntentosPorTurno, nacioExtranjero, esFfaaPnp, modo, motivoContingencia); err != nil {
			return err
		}

		// 5. Si la plaza ya se agotó, consumir 1 intento sin perder el turno mientras queden intentos (FR-007)
		if disponibles <= 0 {
			nuevoIntento := intentos + 1
			_, _ = tx.Exec(ctx, `UPDATE estado_turno_sala SET intentos = $2 WHERE turno_id = $1`, turnoID, nuevoIntento)
			_, _ = a.registrarEvento(ctx, tx, salaID, "INTENTO_AGOTADO", actor, rolActor, map[string]any{"numeroTurno": numTurno, "intento": nuevoIntento, "codigoRenipress": renipress})
			return proceso.Conflicto("PLAZA_AGOTADA", "La plaza seleccionada ya no tiene vacantes disponibles; elija otra plaza")
		}

		// 6. Descuento atómico y constancia inmutable
		huella := adjudicacion.HuellaObjeto(map[string]any{
			"programaId": programaID, "salaId": salaID, "turnoId": turnoID,
			"expedienteId": expedienteID, "cupoId": cupoID, "modo": modo,
		})
		var regUser, regMotivo any
		if esRegistrador {
			regUser = actor
			regMotivo = motivoContingencia
		}

		_, e1 := tx.Exec(ctx, `UPDATE cupo_plaza SET disponibles = disponibles - 1 WHERE id = $1`, cupoID)
		e2 := tx.QueryRow(ctx, `INSERT INTO adjudicacion
			(programa_id, sala_id, turno_id, expediente_id, usuario, cupo_id, clave_idempotencia, modo, registrador_usuario, motivo_contingencia, huella_constancia)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			RETURNING id, adjudicado_en`,
			programaID, salaID, turnoID, expedienteID, titularUsuario, cupoID, claveIdem, modo, regUser, regMotivo, huella).Scan(&constancia.ID, &constancia.AdjudicadoEn)
		_, e3 := tx.Exec(ctx, `UPDATE estado_turno_sala SET estado = 'ADJUDICADO', resuelto_en = clock_timestamp() WHERE turno_id = $1`, turnoID)
		_, e4 := a.registrarEvento(ctx, tx, salaID, "PLAZA_ADJUDICADA", actor, rolActor, map[string]any{
			"numeroTurno": numTurno, "cupoId": cupoID, "codigoRenipress": renipress, "disponiblesRestantes": disponibles - 1, "modo": modo,
		})
		e5 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: actor, Rol: rolActor, Accion: "PLAZA_ADJUDICAR",
			ElementoTipo: "adjudicacion", ElementoID: constancia.ID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "sala_id": salaID, "numero_turno": numTurno, "modo": modo, "huella": huella},
		})
		if err := primeroErr(e1, e2, e3, e4, e5); err != nil {
			return err
		}

		constancia.SalaID = salaID
		constancia.TurnoID = turnoID
		constancia.CodigoRenipress = renipress
		constancia.Establecimiento = estNombre
		constancia.Modo = modo
		if esRegistrador {
			constancia.RegistradorUsuario = actor
		}
		constancia.Estado = "VIGENTE"
		constancia.HuellaConstancia = huella
		constancia.RotuloFirma = adjudicacion.RotuloFirmaNoCualificada
		return nil
	})
	return
}

// Desistir cierra explícitamente el turno activo como DESISTIDO sin descontar vacantes (FR-006).
func (a Almacen) Desistir(ctx context.Context, salaID, actor string, esRegistrador bool, motivoContingencia string) (snap casosdeuso.SnapshotSala, err error) {
	rolActor := "postulante"
	if esRegistrador {
		rolActor = "registrador"
	}
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		var procesoID, estadoSala string
		if err := tx.QueryRow(ctx, `SELECT proceso_id, estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&procesoID, &estadoSala); err != nil {
			return proceso.NoEncontrado("SALA_NO_ENCONTRADA", "La sala no existe")
		}
		if estadoSala != "ABIERTA" {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala debe estar abierta para desistir")
		}
		var turnoID, titularUsuario string
		var numTurno int
		errT := tx.QueryRow(ctx, `SELECT et.turno_id, t.usuario, et.numero_turno
			FROM estado_turno_sala et
			JOIN turno_adjudicacion t ON t.id = et.turno_id
			WHERE et.sala_id = $1 AND et.estado = 'EN_CURSO' FOR UPDATE OF et`, salaID).Scan(&turnoID, &titularUsuario, &numTurno)
		if errors.Is(errT, pgx.ErrNoRows) {
			return proceso.Conflicto("TURNO_NO_ACTIVO", "No hay un turno activo en la sala")
		}
		if errT != nil {
			return errT
		}
		if !esRegistrador && titularUsuario != actor {
			return proceso.Prohibido("FUERA_DE_TURNO", "Solo el postulante en turno puede desistir")
		}

		_, e1 := tx.Exec(ctx, `UPDATE estado_turno_sala SET estado = 'DESISTIDO', resuelto_en = clock_timestamp() WHERE turno_id = $1`, turnoID)
		_, e2 := a.registrarEvento(ctx, tx, salaID, "TURNO_DESISTIDO", actor, rolActor, map[string]any{"numeroTurno": numTurno, "motivoContingencia": motivoContingencia})
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: actor, Rol: rolActor, Accion: "TURNO_DESISTIR",
			ElementoTipo: "estado_turno_sala", ElementoID: turnoID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "sala_id": salaID, "numero_turno": numTurno},
		})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, actor)
}
