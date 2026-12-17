// Package postgres implementa el adaptador transaccional PostgreSQL 17 de la Spec 005
// (sala viva, adjudicación atómica FOR UPDATE, bitácora hash, pg_notify y control posterior).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/adjudicacion"
	"serums/backend/internal/adjudicacion/casosdeuso"
	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Almacen implementa casosdeuso.Almacen sobre PostgreSQL 17.
type Almacen struct {
	Pool *pgxpool.Pool
	Hub  *adjudicacion.HubSSE
}

func primeroErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func aJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func leerReglasSala(ctx context.Context, tx pgx.Tx, procesoID string) adjudicacion.ReglasSala {
	r := adjudicacion.ReglasPorDefecto()
	filas, err := tx.Query(ctx, `SELECT rp.clave, rp.valor
		FROM regla_proceso rp
		JOIN apertura_inscripcion ap ON ap.configuracion_id = rp.configuracion_version_id
		WHERE ap.proceso_id = $1 AND rp.clave IN ('numero_llamados','intentos_por_turno','tiempo_turno_segundos')`, procesoID)
	if err != nil {
		return r
	}
	defer filas.Close()
	for filas.Next() {
		var clave string
		var raw []byte
		_ = filas.Scan(&clave, &raw)
		var n int
		if json.Unmarshal(raw, &n) == nil && n > 0 {
			switch clave {
			case "numero_llamados":
				r.NumeroLlamados = n
			case "intentos_por_turno":
				r.IntentosPorTurno = n
			case "tiempo_turno_segundos":
				r.TiempoTurnoSegundos = n
			}
		}
	}
	return r
}

// registrarEvento inserta un evento encadenado por SHA-256 en evento_sala, actualiza sala_viva
// y emite pg_notify('sala_eventos', ...) para difusión SSE multi-nodo.
func (a Almacen) registrarEvento(ctx context.Context, tx pgx.Tx, salaID, tipo, actor, rol string, payload any) (adjudicacion.EventoBitacora, error) {
	var sec int64
	var hashAnt string
	if err := tx.QueryRow(ctx, `SELECT ultima_secuencia, ultimo_hash FROM sala_viva WHERE sala_id = $1`, salaID).Scan(&sec, &hashAnt); err != nil {
		return adjudicacion.EventoBitacora{}, err
	}
	nuevaSec := sec + 1
	ahora := time.Now().UTC()
	rawPayload := aJSON(payload)
	hash := adjudicacion.CalcularHashEvento(hashAnt, salaID, nuevaSec, tipo, actor, rol, ahora, rawPayload)

	var ev adjudicacion.EventoBitacora
	ev.SalaID = salaID
	ev.Secuencia = nuevaSec
	ev.Tipo = tipo
	ev.Actor = actor
	ev.Rol = rol
	ev.Payload = rawPayload
	ev.OcurridoEn = ahora
	ev.HashAnterior = hashAnt
	ev.Hash = hash

	e1 := tx.QueryRow(ctx, `INSERT INTO evento_sala
		(sala_id, secuencia, tipo, actor, rol, payload, ocurrido_en, hash_anterior, hash)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		salaID, nuevaSec, tipo, actor, rol, rawPayload, ahora, hashAnt, hash).Scan(&ev.ID)
	_, e2 := tx.Exec(ctx, `UPDATE sala_viva SET ultima_secuencia = $2, ultimo_hash = $3 WHERE sala_id = $1`, salaID, nuevaSec, hash)
	noti := aJSON(map[string]any{"id": ev.ID, "salaId": salaID, "tipo": tipo, "secuencia": nuevaSec, "ocurridoEn": ahora, "payload": payload})
	_, e3 := tx.Exec(ctx, `SELECT pg_notify('sala_eventos', $1)`, string(noti))
	if err := primeroErr(e1, e2, e3); err != nil {
		return adjudicacion.EventoBitacora{}, err
	}
	if a.Hub != nil {
		a.Hub.Publicar(adjudicacion.MensajeSSE{ID: ev.ID, SalaID: salaID, Tipo: tipo, Datos: noti})
	}
	return ev, nil
}

func verificarConductor(ctx context.Context, tx pgx.Tx, salaID, conductor string) (procesoID, programaID, fase, profesion string, err error) {
	var asignado, estadoProg string
	err = tx.QueryRow(ctx, `SELECT s.conductor_usuario, p.proceso_id, p.id, p.fase, s.profesion, p.estado
		FROM sala_programada s
		JOIN programa_adjudicacion p ON p.id = s.programa_id
		WHERE s.id = $1`, salaID).Scan(&asignado, &procesoID, &programaID, &fase, &profesion, &estadoProg)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", "", proceso.NoEncontrado("SALA_NO_ENCONTRADA", "La sala indicada no existe")
	}
	if err != nil {
		return "", "", "", "", err
	}
	if estadoProg != "PUBLICADO" {
		return "", "", "", "", proceso.Conflicto("PROGRAMA_NO_PUBLICADO", "El programa de salas de la 004 debe estar publicado antes de operar la sala")
	}
	if asignado != conductor {
		return "", "", "", "", proceso.Prohibido("CONDUCTOR_NO_ASIGNADO", "Solo el Conductor asignado puede operar esta sala")
	}
	return procesoID, programaID, fase, profesion, nil
}

func materializarCuposYTurnos(ctx context.Context, tx pgx.Tx, salaID, procesoID, programaID, fase, profesion string) error {
	// Materializar cupo_plaza para la fase si aún no existen
	fPlazas, err := tx.Query(ctx, `SELECT pl.codigo_renipress, pl.profesion_codigo, pl.institucion_id,
		ins.nombre, ins.tipo, pl.grado_dificultad, pl.cantidad
		FROM oferta_version ov
		JOIN plaza pl ON pl.oferta_version_id = ov.id
		JOIN institucion ins ON ins.id = pl.institucion_id
		WHERE ov.proceso_id = $1 AND ov.estado = 'APROBADA' AND pl.modalidad = $2 AND pl.profesion_codigo = $3`,
		procesoID, fase, profesion)
	if err != nil {
		return err
	}
	type filaPlaza struct {
		renipress, prof, instID, instNom, instTipo, gd string
		cant                                           int
	}
	plazas, err := pgx.CollectRows(fPlazas, func(row pgx.CollectableRow) (f filaPlaza, err error) {
		err = row.Scan(&f.renipress, &f.prof, &f.instID, &f.instNom, &f.instTipo, &f.gd, &f.cant)
		return
	})
	if err != nil {
		return err
	}
	for _, pl := range plazas {
		esFfaa := adjudicacion.EsInstitucionFfaaPnp(pl.instID, pl.instNom, pl.instTipo)
		if _, err := tx.Exec(ctx, `INSERT INTO cupo_plaza
			(proceso_id, fase, codigo_renipress, profesion_codigo, institucion_id, es_ffaa_pnp, grado_dificultad, total, disponibles)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8) ON CONFLICT DO NOTHING`,
			procesoID, fase, pl.renipress, pl.prof, pl.instID, esFfaa, pl.gd, pl.cant); err != nil {
			return err
		}
	}

	// Crear sala_viva y estado_turno_sala si aún no existen
	_, e1 := tx.Exec(ctx, `INSERT INTO sala_viva (sala_id, programa_id, proceso_id, fase, profesion, estado, abierta_en)
		VALUES ($1,$2,$3,$4,$5,'ABIERTA',clock_timestamp())
		ON CONFLICT (sala_id) DO NOTHING`, salaID, programaID, procesoID, fase, profesion)
	_, e2 := tx.Exec(ctx, `INSERT INTO estado_turno_sala (turno_id, sala_id, numero_turno, estado)
		SELECT id, sala_id, numero_turno, 'PENDIENTE'
		FROM turno_adjudicacion WHERE sala_id = $1
		ON CONFLICT DO NOTHING`, salaID)
	return primeroErr(e1, e2)
}

// Abrir habilita la sala programada, materializa los cupos y turnos e inicia la bitácora (FR-001).
func (a Almacen) Abrir(ctx context.Context, salaID, conductor string) (snap casosdeuso.SnapshotSala, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, programaID, fase, profesion, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estadoPrev string
		errPrev := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estadoPrev)
		if errPrev == nil {
			if estadoPrev == "ABIERTA" {
				return nil
			}
			return proceso.Conflicto("ESTADO_INVALIDO", "La sala ya fue abierta anteriormente")
		}
		if err := materializarCuposYTurnos(ctx, tx, salaID, procesoID, programaID, fase, profesion); err != nil {
			return err
		}
		if _, err := a.registrarEvento(ctx, tx, salaID, "SALA_ABIERTA", conductor, "conductor_sala", map[string]any{"fase": fase, "profesion": profesion}); err != nil {
			return err
		}
		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: conductor, Rol: "conductor_sala", Accion: "SALA_ABRIR",
			ElementoTipo: "sala_viva", ElementoID: salaID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "fase": fase},
		})
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, conductor)
}

// Pausar detiene temporalmente una sala abierta registrando el motivo (US1).
func (a Almacen) Pausar(ctx context.Context, salaID, motivo, conductor string) (snap casosdeuso.SnapshotSala, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, _, _, _, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estado string
		if err := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estado); err != nil {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala aún no ha sido abierta")
		}
		if estado != "ABIERTA" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se puede pausar una sala abierta")
		}
		_, e1 := tx.Exec(ctx, `UPDATE sala_viva SET estado = 'PAUSADA', motivo_pausa = $2 WHERE sala_id = $1`, salaID, motivo)
		_, e2 := a.registrarEvento(ctx, tx, salaID, "SALA_PAUSADA", conductor, "conductor_sala", map[string]any{"motivo": motivo})
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: conductor, Rol: "conductor_sala", Accion: "SALA_PAUSAR",
			ElementoTipo: "sala_viva", ElementoID: salaID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "motivo": motivo},
		})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, conductor)
}

// Reanudar vuelve a abrir una sala pausada (US1).
func (a Almacen) Reanudar(ctx context.Context, salaID, conductor string) (snap casosdeuso.SnapshotSala, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, _, _, _, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estado string
		if err := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estado); err != nil {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala aún no ha sido abierta")
		}
		if estado != "PAUSADA" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se puede reanudar una sala pausada")
		}
		_, e1 := tx.Exec(ctx, `UPDATE sala_viva SET estado = 'ABIERTA', motivo_pausa = NULL WHERE sala_id = $1`, salaID)
		_, e2 := a.registrarEvento(ctx, tx, salaID, "SALA_REANUDADA", conductor, "conductor_sala", map[string]any{})
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: conductor, Rol: "conductor_sala", Accion: "SALA_REANUDAR",
			ElementoTipo: "sala_viva", ElementoID: salaID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID},
		})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, conductor)
}

// Llamar activa el siguiente turno consecutivo (o emite el siguiente llamado del turno activo) (FR-002, FR-003).
func (a Almacen) Llamar(ctx context.Context, salaID, conductor string) (snap casosdeuso.SnapshotSala, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, _, _, _, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estado string
		if err := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estado); err != nil {
			return proceso.Conflicto("SALA_NO_ABIERTA", "Debe abrir la sala antes de llamar turnos")
		}
		if estado != "ABIERTA" {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala debe estar abierta para llamar turnos")
		}
		reglas := leerReglasSala(ctx, tx, procesoID)

		// Verificar si existe un turno EN_CURSO para emitir su siguiente llamado
		var turnoID string
		var numTurno, llamados int
		errAct := tx.QueryRow(ctx, `SELECT turno_id, numero_turno, llamados FROM estado_turno_sala
			WHERE sala_id = $1 AND estado = 'EN_CURSO' FOR UPDATE`, salaID).Scan(&turnoID, &numTurno, &llamados)
		if errAct == nil {
			if llamados >= reglas.NumeroLlamados {
				return proceso.Conflicto("LLAMADOS_AGOTADOS", "Ya se realizaron todos los llamados reglamentarios; puede declarar Ausente")
			}
			llamados++
			_, e1 := tx.Exec(ctx, `UPDATE estado_turno_sala
				SET llamados = $2, iniciado_en = clock_timestamp(), vence_en = clock_timestamp() + ($3 * interval '1 second')
				WHERE turno_id = $1`, turnoID, llamados, reglas.TiempoTurnoSegundos)
			_, e2 := a.registrarEvento(ctx, tx, salaID, "TURNO_LLAMADO", conductor, "conductor_sala", map[string]any{"numeroTurno": numTurno, "llamado": llamados})
			return primeroErr(e1, e2)
		}

		// No hay turno EN_CURSO: tomar el menor numero_turno PENDIENTE (orden estricto 1..N)
		errPend := tx.QueryRow(ctx, `SELECT turno_id, numero_turno FROM estado_turno_sala
			WHERE sala_id = $1 AND estado = 'PENDIENTE' ORDER BY numero_turno ASC LIMIT 1 FOR UPDATE`, salaID).Scan(&turnoID, &numTurno)
		if errors.Is(errPend, pgx.ErrNoRows) {
			return proceso.Conflicto("SIN_TURNOS_PENDIENTES", "No quedan turnos pendientes; puede cerrar la sala")
		}
		if errPend != nil {
			return errPend
		}

		_, e1 := tx.Exec(ctx, `UPDATE estado_turno_sala
			SET estado = 'EN_CURSO', llamados = 1, iniciado_en = clock_timestamp(), vence_en = clock_timestamp() + ($2 * interval '1 second')
			WHERE turno_id = $1`, turnoID, reglas.TiempoTurnoSegundos)
		_, e2 := tx.Exec(ctx, `UPDATE sala_viva SET turno_actual = $2 WHERE sala_id = $1`, salaID, numTurno)
		_, e3 := a.registrarEvento(ctx, tx, salaID, "TURNO_LLAMADO", conductor, "conductor_sala", map[string]any{"numeroTurno": numTurno, "llamado": 1})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, conductor)
}

// AmpliarTiempo extiende el vencimiento del turno activo por accesibilidad o contingencia (FR-003, RNF-14).
func (a Almacen) AmpliarTiempo(ctx context.Context, salaID string, segundos int, motivo, conductor string) (snap casosdeuso.SnapshotSala, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, _, _, _, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estado string
		if err := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estado); err != nil || estado != "ABIERTA" {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala debe estar abierta")
		}
		var turnoID string
		var numTurno int
		if err := tx.QueryRow(ctx, `SELECT turno_id, numero_turno FROM estado_turno_sala WHERE sala_id = $1 AND estado = 'EN_CURSO' FOR UPDATE`, salaID).Scan(&turnoID, &numTurno); err != nil {
			return proceso.Conflicto("TURNO_NO_ACTIVO", "No hay un turno activo para ampliar tiempo")
		}
		_, e1 := tx.Exec(ctx, `UPDATE estado_turno_sala
			SET vence_en = GREATEST(vence_en, clock_timestamp()) + ($2 * interval '1 second'),
			    ampliaciones_segundos = ampliaciones_segundos + $2
			WHERE turno_id = $1`, turnoID, segundos)
		_, e2 := a.registrarEvento(ctx, tx, salaID, "TIEMPO_AMPLIADO", conductor, "conductor_sala", map[string]any{"numeroTurno": numTurno, "segundos": segundos, "motivo": motivo})
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: conductor, Rol: "conductor_sala", Accion: "SALA_AMPLIAR_TIEMPO",
			ElementoTipo: "sala_viva", ElementoID: salaID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "numero_turno": numTurno, "segundos": segundos, "motivo": motivo},
		})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, conductor)
}

// DeclararAusente cierra el turno activo como AUSENTE tras agotar los llamados (FR-003, Instructivo 10.2.6).
func (a Almacen) DeclararAusente(ctx context.Context, salaID, conductor string) (snap casosdeuso.SnapshotSala, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		procesoID, _, _, _, err := verificarConductor(ctx, tx, salaID, conductor)
		if err != nil {
			return err
		}
		var estado string
		if err := tx.QueryRow(ctx, `SELECT estado FROM sala_viva WHERE sala_id = $1 FOR UPDATE`, salaID).Scan(&estado); err != nil {
			return proceso.Conflicto("SALA_NO_ABIERTA", "La sala debe estar abierta")
		}
		reglas := leerReglasSala(ctx, tx, procesoID)
		var turnoID, turnoEstado string
		var numTurno, llamados int
		errT := tx.QueryRow(ctx, `SELECT turno_id, numero_turno, estado, llamados FROM estado_turno_sala
			WHERE sala_id = $1 AND estado = 'EN_CURSO' FOR UPDATE`, salaID).Scan(&turnoID, &numTurno, &turnoEstado, &llamados)
		if errors.Is(errT, pgx.ErrNoRows) {
			return proceso.Conflicto("TURNO_NO_ACTIVO", "No hay un turno en curso")
		}
		if err := adjudicacion.ValidarDeclararAusente(estado, turnoEstado, llamados, reglas.NumeroLlamados); err != nil {
			return err
		}
		_, e1 := tx.Exec(ctx, `UPDATE estado_turno_sala SET estado = 'AUSENTE', resuelto_en = clock_timestamp() WHERE turno_id = $1`, turnoID)
		_, e2 := a.registrarEvento(ctx, tx, salaID, "TURNO_AUSENTE", conductor, "conductor_sala", map[string]any{"numeroTurno": numTurno})
		e3 := auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario: conductor, Rol: "conductor_sala", Accion: "TURNO_AUSENTE",
			ElementoTipo: "estado_turno_sala", ElementoID: turnoID, Resultado: auditoria.Permitido,
			Detalle: map[string]any{"proceso_id": procesoID, "sala_id": salaID, "numero_turno": numTurno},
		})
		return primeroErr(e1, e2, e3)
	})
	if err != nil {
		return snap, err
	}
	return a.ObtenerEstado(ctx, salaID, conductor)
}

// ObtenerEstado devuelve el snapshot consistente de la sala, reloj oficial, turnos enmascarados y cupos.
func (a Almacen) ObtenerEstado(ctx context.Context, salaID, usuario string) (snap casosdeuso.SnapshotSala, err error) {
	var procesoID string
	err = a.Pool.QueryRow(ctx, `SELECT sp.id, sp.nombre, sp.profesion, p.fase, p.proceso_id,
		COALESCE(sv.estado, 'PROGRAMADA'), COALESCE(sv.turno_actual, 0), COALESCE(sv.motivo_pausa, ''), clock_timestamp()
		FROM sala_programada sp
		JOIN programa_adjudicacion p ON p.id = sp.programa_id
		LEFT JOIN sala_viva sv ON sv.sala_id = sp.id
		WHERE sp.id = $1 AND p.estado = 'PUBLICADO'`, salaID).Scan(
		&snap.SalaID, &snap.Nombre, &snap.Profesion, &snap.Fase, &procesoID,
		&snap.Estado, &snap.TurnoActual, &snap.MotivoPausa, &snap.AhoraServidor,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return snap, proceso.NoEncontrado("SALA_NO_ENCONTRADA", "La sala publicada no existe")
	}
	if err != nil {
		return
	}

	fTurnos, err := a.Pool.Query(ctx, `SELECT t.id, t.numero_turno, t.puesto_merito, pm.documento_enmascarado, pm.nombre_completo,
		COALESCE(et.estado, 'PENDIENTE'), COALESCE(et.llamados, 0), COALESCE(et.intentos, 0), et.vence_en, (t.usuario = $2)
		FROM turno_adjudicacion t
		JOIN posicion_merito pm ON pm.id = t.posicion_id
		LEFT JOIN estado_turno_sala et ON et.turno_id = t.id
		WHERE t.sala_id = $1 ORDER BY t.numero_turno`, salaID, usuario)
	if err != nil {
		return
	}
	snap.Turnos, err = pgx.CollectRows(fTurnos, func(row pgx.CollectableRow) (tv casosdeuso.TurnoVista, err error) {
		err = row.Scan(&tv.TurnoID, &tv.NumeroTurno, &tv.PuestoMerito, &tv.DocumentoEnmascarado, &tv.NombreCompleto,
			&tv.Estado, &tv.Llamados, &tv.Intentos, &tv.VenceEn, &tv.EsPropio)
		return
	})
	if err != nil {
		return
	}

	fPlazas, err := a.Pool.Query(ctx, `SELECT c.id, c.codigo_renipress, est.nombre, c.institucion_id, c.grado_dificultad, c.es_ffaa_pnp, c.total, c.disponibles
		FROM cupo_plaza c
		JOIN establecimiento est ON est.codigo_renipress = c.codigo_renipress
		WHERE c.proceso_id = $1 AND c.fase = $2 AND c.profesion_codigo = $3
		ORDER BY c.disponibles DESC, est.nombre`, procesoID, snap.Fase, snap.Profesion)
	if err != nil {
		return
	}
	snap.Plazas, err = pgx.CollectRows(fPlazas, func(row pgx.CollectableRow) (pv casosdeuso.PlazaVista, err error) {
		err = row.Scan(&pv.CupoID, &pv.CodigoRenipress, &pv.Establecimiento, &pv.InstitucionID, &pv.GradoDificultad, &pv.EsFfaaPnp, &pv.Total, &pv.Disponibles)
		return
	})
	if err != nil {
		return
	}

	snap.UltimosEventos, err = a.EventosDesde(ctx, salaID, 0)
	return
}

// EventosDesde devuelve la bitácora de eventos de una sala posteriores a ultimoID (para replay Last-Event-ID).
func (a Almacen) EventosDesde(ctx context.Context, salaID string, ultimoID int64) ([]adjudicacion.EventoBitacora, error) {
	filas, err := a.Pool.Query(ctx, `SELECT id, sala_id, secuencia, tipo, actor, rol, payload, ocurrido_en, hash_anterior, hash
		FROM evento_sala WHERE sala_id = $1 AND id > $2 ORDER BY secuencia ASC`, salaID, ultimoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(row pgx.CollectableRow) (e adjudicacion.EventoBitacora, err error) {
		err = row.Scan(&e.ID, &e.SalaID, &e.Secuencia, &e.Tipo, &e.Actor, &e.Rol, &e.Payload, &e.OcurridoEn, &e.HashAnterior, &e.Hash)
		return
	})
}
