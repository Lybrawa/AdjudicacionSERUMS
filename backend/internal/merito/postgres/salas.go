package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/merito"
	"serums/backend/internal/merito/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

func escanearPrograma(f pgx.Row) (p casosdeuso.ProgramaVista, err error) {
	var faseStr string
	err = f.Scan(
		&p.ID, &p.ProcesoID, &faseStr, &p.Estado, &p.ProgramadoPor,
		&p.AprobadoPor, &p.ResolucionAprobacion, &p.PublicadoPor, &p.HuellaEntrega,
	)
	p.Fase = merito.Fase(faseStr)
	return
}

const selectPrograma = `SELECT id, proceso_id, fase, estado, programado_por,
 COALESCE(aprobado_por,''), COALESCE(resolucion_aprobacion,''), COALESCE(publicado_por,''), COALESCE(huella_entrega,'')
 FROM programa_adjudicacion`

func cargarSalas(ctx context.Context, db plataforma.Consultor, programaID string) ([]merito.SalaEntrada, error) {
	filas, err := db.Query(ctx, `SELECT id, profesion, nombre, puesto_desde, puesto_hasta, inicio, fin, conductor_usuario,
		(puesto_hasta - puesto_desde + 1) AS total_turnos
		FROM sala_programada WHERE programa_id = $1 ORDER BY profesion, puesto_desde`, programaID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(row pgx.CollectableRow) (s merito.SalaEntrada, err error) {
		err = row.Scan(&s.ID, &s.Profesion, &s.Nombre, &s.PuestoDesde, &s.PuestoHasta, &s.Inicio, &s.Fin, &s.ConductorUsuario, &s.TotalTurnos)
		return
	})
}

// ObtenerPrograma devuelve el programa de salas de una fase (solo publicado si soloPublicado=true).
func (a Almacen) ObtenerPrograma(ctx context.Context, procesoID string, fase merito.Fase, soloPublicado bool) (p casosdeuso.ProgramaVista, err error) {
	q := selectPrograma + ` WHERE proceso_id = $1 AND fase = $2`
	if soloPublicado {
		q += ` AND estado = 'PUBLICADO'`
	}
	q += ` ORDER BY actualizado_en DESC LIMIT 1`
	p, err = escanearPrograma(a.Pool.QueryRow(ctx, q, procesoID, string(fase)))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, proceso.NoEncontrado("SIN_PROGRAMA", "Aún no existe un programa de salas para esta fase")
	}
	if err != nil {
		return
	}
	p.Salas, err = cargarSalas(ctx, a.Pool, p.ID)
	return
}

// ListarConductores devuelve los conductores de sala habilitados.
func (a Almacen) ListarConductores(ctx context.Context) ([]casosdeuso.ConductorHabilitado, error) {
	filas, err := a.Pool.Query(ctx, `SELECT usuario, nombre FROM conductor_sala_habilitado WHERE habilitado = true ORDER BY usuario`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(row pgx.CollectableRow) (c casosdeuso.ConductorHabilitado, err error) {
		err = row.Scan(&c.Usuario, &c.Nombre)
		return
	})
}

func cargarValidacionSalas(ctx context.Context, tx pgx.Tx, procesoID, calculoID, configID string, fase merito.Fase) (
	totales map[string]int,
	ventanaInicio, ventanaFin time.Time,
	conductores map[string]bool,
	conflictos map[string]map[string]bool,
	err error,
) {
	totales = make(map[string]int)
	conductores = make(map[string]bool)
	conflictos = make(map[string]map[string]bool)

	fTot, err := tx.Query(ctx, `SELECT profesion, count(*) FROM posicion_merito WHERE calculo_id = $1 GROUP BY profesion`, calculoID)
	if err != nil {
		return
	}
	for fTot.Next() {
		var prof string
		var cnt int
		_ = fTot.Scan(&prof, &cnt)
		totales[prof] = cnt
	}
	fTot.Close()

	hito := "ADJUDICACION_REMUNERADA"
	if fase == merito.FaseEquivalente {
		hito = "ADJUDICACION_EQUIVALENTE"
	}
	_ = tx.QueryRow(ctx, `SELECT inicio, fin FROM hito_cronograma WHERE configuracion_version_id = $1 AND hito = $2`, configID, hito).Scan(&ventanaInicio, &ventanaFin)

	fCond, err := tx.Query(ctx, `SELECT usuario FROM conductor_sala_habilitado WHERE habilitado = true`)
	if err != nil {
		return
	}
	for fCond.Next() {
		var u string
		_ = fCond.Scan(&u)
		conductores[u] = true
	}
	fCond.Close()

	fConf, err := tx.Query(ctx, `SELECT e.usuario, e.profesion
		FROM expediente_inscripcion e
		JOIN conductor_sala_habilitado c ON c.usuario = e.usuario
		WHERE e.proceso_id = $1`, procesoID)
	if err != nil {
		return
	}
	for fConf.Next() {
		var u, prof string
		_ = fConf.Scan(&u, &prof)
		if conflictos[u] == nil {
			conflictos[u] = make(map[string]bool)
		}
		conflictos[u][prof] = true
	}
	fConf.Close()
	return
}

// GuardarSalas valida y guarda en borrador el programa de salas de una fase cuyo mérito ya fue publicado (FR-009, FR-010).
func (a Almacen) GuardarSalas(ctx context.Context, procesoID string, fase merito.Fase, salas []merito.SalaEntrada, actor string) (prog casosdeuso.ProgramaVista, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		var calcID, configID string
		err := tx.QueryRow(ctx, `SELECT id, configuracion_id FROM calculo_merito
			WHERE proceso_id = $1 AND fase = $2 AND estado = 'PUBLICADO'
			ORDER BY entrega_version DESC LIMIT 1 FOR SHARE`, procesoID, string(fase)).Scan(&calcID, &configID)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.Conflicto("MERITO_NO_PUBLICADO", "El orden de mérito debe estar publicado antes de programar salas")
		}
		if err != nil {
			return err
		}

		totales, vIni, vFin, conds, conflictos, err := cargarValidacionSalas(ctx, tx, procesoID, calcID, configID, fase)
		if err != nil {
			return err
		}
		if err := merito.ValidarProgramaSalas(salas, totales, vIni, vFin, conds, conflictos); err != nil {
			return err
		}

		var progID, estadoActual string
		errP := tx.QueryRow(ctx, `SELECT id, estado FROM programa_adjudicacion WHERE calculo_id = $1 FOR UPDATE`, calcID).Scan(&progID, &estadoActual)
		if errors.Is(errP, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `INSERT INTO programa_adjudicacion (proceso_id, fase, calculo_id, estado, programado_por)
				VALUES ($1,$2,$3,'BORRADOR',$4) RETURNING id`, procesoID, string(fase), calcID, actor).Scan(&progID)
		} else if errP != nil {
			return errP
		} else {
			if estadoActual != "BORRADOR" {
				return proceso.Conflicto("PROGRAMA_CONGELADO", "No se puede modificar un programa ya aprobado o publicado")
			}
			_, e1 := tx.Exec(ctx, `UPDATE programa_adjudicacion SET programado_por = $2, actualizado_en = clock_timestamp() WHERE id = $1`, progID, actor)
			_, e2 := tx.Exec(ctx, `DELETE FROM sala_programada WHERE programa_id = $1`, progID)
			err = primeroErr(e1, e2)
		}
		if err != nil {
			return err
		}

		for _, s := range salas {
			if _, err := tx.Exec(ctx, `INSERT INTO sala_programada
				(programa_id, profesion, nombre, puesto_desde, puesto_hasta, inicio, fin, conductor_usuario)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				progID, s.Profesion, s.Nombre, s.PuestoDesde, s.PuestoHasta, s.Inicio, s.Fin, s.ConductorUsuario); err != nil {
				return err
			}
		}

		var eProg, eSalas error
		prog, eProg = escanearPrograma(tx.QueryRow(ctx, selectPrograma+` WHERE id = $1`, progID))
		prog.Salas, eSalas = cargarSalas(ctx, tx, progID)
		if err := primeroErr(eProg, eSalas); err != nil {
			return err
		}

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "administrador_funcional",
			Accion:       "SALAS_PROGRAMAR",
			ElementoTipo: "programa_adjudicacion",
			ElementoID:   progID,
			Resultado:    auditoria.Permitido,
			Detalle: map[string]any{
				"proceso_id": procesoID,
				"fase":       string(fase),
				"salas":      len(prog.Salas),
			},
		})
	})
	return
}

// AprobarSalas aprueba el programa de salas con número de RD y separación de funciones (FR-011).
func (a Almacen) AprobarSalas(ctx context.Context, procesoID string, fase merito.Fase, resolucion, actor string) (prog casosdeuso.ProgramaVista, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		p, err := escanearPrograma(tx.QueryRow(ctx, selectPrograma+` WHERE proceso_id = $1 AND fase = $2 ORDER BY actualizado_en DESC LIMIT 1 FOR UPDATE`, procesoID, string(fase)))
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("SIN_PROGRAMA", "No existe programa de salas para aprobar")
		}
		if err != nil {
			return err
		}
		if p.Estado != "BORRADOR" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se puede aprobar un programa de salas en borrador")
		}
		if p.ProgramadoPor == actor {
			return proceso.Prohibido("SEPARACION_FUNCIONES", "Quien programó las salas no puede aprobarlas")
		}

		_, e1 := tx.Exec(ctx, `UPDATE programa_adjudicacion
			SET estado = 'APROBADO', aprobado_por = $2, aprobado_en = clock_timestamp(), resolucion_aprobacion = $3
			WHERE id = $1`, p.ID, actor, resolucion)
		p.Estado = "APROBADO"
		p.AprobadoPor = actor
		p.ResolucionAprobacion = resolucion
		var e2 error
		p.Salas, e2 = cargarSalas(ctx, tx, p.ID)
		if err := primeroErr(e1, e2); err != nil {
			return err
		}
		prog = p

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "aprobador_digep",
			Accion:       "SALAS_APROBAR",
			ElementoTipo: "programa_adjudicacion",
			ElementoID:   p.ID,
			Resultado:    auditoria.Permitido,
			Detalle: map[string]any{
				"proceso_id": procesoID,
				"fase":       string(fase),
				"resolucion": resolucion,
			},
		})
	})
	return
}

// PublicarSalas congela el programa aprobado, materializa los turnos inmutables por postulante,
// calcula la huella de entrega a la Spec 005 y encola avisos de turno (FR-011, FR-012).
func (a Almacen) PublicarSalas(ctx context.Context, procesoID string, fase merito.Fase, actor string) (prog casosdeuso.ProgramaVista, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		var calcID string
		err := tx.QueryRow(ctx, `SELECT calculo_id FROM programa_adjudicacion
			WHERE proceso_id = $1 AND fase = $2 ORDER BY actualizado_en DESC LIMIT 1 FOR UPDATE`, procesoID, string(fase)).Scan(&calcID)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("SIN_PROGRAMA", "No existe programa de salas para publicar")
		}
		if err != nil {
			return err
		}
		p, err := escanearPrograma(tx.QueryRow(ctx, selectPrograma+` WHERE calculo_id = $1`, calcID))
		if err != nil {
			return err
		}
		if p.Estado != "APROBADO" {
			return proceso.Conflicto("ESTADO_INVALIDO", "El programa de salas debe estar aprobado por DIGEP antes de publicarse")
		}

		_, e1 := tx.Exec(ctx, `INSERT INTO turno_adjudicacion
			(programa_id, sala_id, posicion_id, expediente_id, usuario, profesion, puesto_merito, numero_turno)
			SELECT s.programa_id, s.id, pm.id, pm.expediente_id, pm.usuario, pm.profesion, pm.puesto,
			       (pm.puesto - s.puesto_desde + 1)
			FROM sala_programada s
			JOIN posicion_merito pm ON pm.calculo_id = $2
				AND pm.profesion = s.profesion
				AND pm.puesto BETWEEN s.puesto_desde AND s.puesto_hasta
			WHERE s.programa_id = $1
			ORDER BY s.profesion, pm.puesto`, p.ID, calcID)
		salas, e2 := cargarSalas(ctx, tx, p.ID)
		var totalTurnos int
		e3 := tx.QueryRow(ctx, `SELECT count(*) FROM turno_adjudicacion WHERE programa_id = $1`, p.ID).Scan(&totalTurnos)
		if err := primeroErr(e1, e2, e3); err != nil {
			return err
		}

		huellaEntrega, _ := merito.HuellaCanonica(map[string]any{
			"procesoId":   procesoID,
			"fase":        string(fase),
			"programaId":  p.ID,
			"salas":       salas,
			"totalTurnos": totalTurnos,
		})

		_, e4 := tx.Exec(ctx, `UPDATE programa_adjudicacion
			SET estado = 'PUBLICADO', publicado_por = $2, publicado_en = clock_timestamp(), huella_entrega = $3
			WHERE id = $1`, p.ID, actor, huellaEntrega)
		_, e5 := tx.Exec(ctx, `INSERT INTO aviso_merito (expediente_id, fase, evento)
			SELECT expediente_id, $2, 'TURNO_PUBLICADO'
			FROM turno_adjudicacion WHERE programa_id = $1
			ON CONFLICT DO NOTHING`, p.ID, string(fase))
		if err := primeroErr(e4, e5); err != nil {
			return err
		}

		p.Estado = "PUBLICADO"
		p.PublicadoPor = actor
		p.HuellaEntrega = huellaEntrega
		p.Salas = salas
		prog = p

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "comite_central",
			Accion:       "SALAS_PUBLICAR",
			ElementoTipo: "programa_adjudicacion",
			ElementoID:   p.ID,
			Resultado:    auditoria.Permitido,
			Detalle: map[string]any{
				"proceso_id":     procesoID,
				"fase":           string(fase),
				"total_turnos":   totalTurnos,
				"huella_entrega": huellaEntrega,
			},
		})
	})
	return
}
