// Package postgres implementa el adaptador PostgreSQL de la Spec 004 (orden de mérito,
// sorteos verificables, publicación enmascarada y programación de salas/turnos).
package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/merito"
	"serums/backend/internal/merito/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

// Almacen implementa casosdeuso.Almacen sobre PostgreSQL 17.
type Almacen struct {
	Pool *pgxpool.Pool
}

type registroEntrega003 struct {
	ExpedienteID string    `json:"expedienteId"`
	CargaID      string    `json:"cargaId"`
	Fila         int       `json:"fila"`
	Profesion    string    `json:"profesion"`
	Nota         string    `json:"nota"`
	PPP          any       `json:"ppp"`
	InscritoEn   time.Time `json:"inscritoEn"`
}

func valorTexto(v any) string {
	return strings.TrimSpace(fmt.Sprint(v))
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

func leerReglasMerito(ctx context.Context, tx pgx.Tx, configID string) (merito.ReglasMerito, error) {
	reglas := merito.ReglasMerito{
		PesoEvaluacion:        "0.7",
		PesoPromedioPonderado: "0.3",
		DecimalesPuntaje:      4,
		CriterioDesempate:     []string{"fecha_inscripcion"},
	}
	filas, err := tx.Query(ctx, `SELECT clave, valor FROM regla_proceso WHERE configuracion_version_id = $1`, configID)
	if err != nil {
		return reglas, err
	}
	defer filas.Close()
	for filas.Next() {
		var clave string
		var raw []byte
		if err := filas.Scan(&clave, &raw); err != nil {
			return reglas, err
		}
		switch clave {
		case "peso_evaluacion":
			var num json.Number
			if err := json.Unmarshal(raw, &num); err == nil && num.String() != "" {
				reglas.PesoEvaluacion = num.String()
			}
		case "peso_promedio_ponderado":
			var num json.Number
			if err := json.Unmarshal(raw, &num); err == nil && num.String() != "" {
				reglas.PesoPromedioPonderado = num.String()
			}
		case "decimales_puntaje":
			var d int
			if err := json.Unmarshal(raw, &d); err == nil {
				reglas.DecimalesPuntaje = d
			}
		case "criterio_desempate":
			var lista []string
			if err := json.Unmarshal(raw, &lista); err == nil && len(lista) > 0 {
				reglas.CriterioDesempate = lista
			}
		}
	}
	return reglas, filas.Err()
}

func escanearCalculo(f pgx.Row) (c casosdeuso.CalculoResumen, err error) {
	var faseStr string
	err = f.Scan(
		&c.ID, &c.ProcesoID, &faseStr, &c.Estado, &c.TotalAptos, &c.TotalNoAptos,
		&c.EmpatesPendientes, &c.HuellaCalculo, &c.HuellaPublicacion, &c.ResolucionAprobacion,
		&c.CalculadoPor, &c.CalculadoEn, &c.AprobadoPor, &c.PublicadoPor,
	)
	c.Fase = merito.Fase(faseStr)
	return
}

const selectCalculo = `SELECT id, proceso_id, fase, estado, total_aptos, total_no_aptos,
 empates_pendientes, huella_calculo, COALESCE(huella_publicacion,''), COALESCE(resolucion_aprobacion,''),
 calculado_por, calculado_en, COALESCE(aprobado_por,''), COALESCE(publicado_por,'')
 FROM calculo_merito`

// Calcular genera de forma determinista e idempotente el orden de mérito de una fase (FR-001 a FR-004).
func (a Almacen) Calcular(ctx context.Context, procesoID string, fase merito.Fase, actor string) (res casosdeuso.CalculoResumen, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		if _, err := procesobd.BloquearProceso(ctx, tx, procesoID, 0); err != nil {
			return err
		}

		var entregaID, configID, huellaEntrega string
		var entregaVersion, aptosEntrega, noAptosEntrega int
		var registrosBytes []byte
		err := tx.QueryRow(ctx, `SELECT ent.id, ent.version, ent.aptos, ent.no_aptos, ent.huella, ent.registros, ap.configuracion_id
			FROM entrega_inscripcion ent
			JOIN apertura_inscripcion ap ON ap.proceso_id = ent.proceso_id
			WHERE ent.proceso_id = $1`, procesoID).Scan(
			&entregaID, &entregaVersion, &aptosEntrega, &noAptosEntrega, &huellaEntrega, &registrosBytes, &configID,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.Conflicto("ENTREGA_PENDIENTE", "Debe cerrar primero la revisión de inscripciones (Spec 003) antes de calcular el orden de mérito")
		}
		if err != nil {
			return err
		}

		sum := sha256.Sum256(registrosBytes)
		if hex.EncodeToString(sum[:]) != huellaEntrega {
			return proceso.Conflicto("INTEGRIDAD_ALTERADA", "La huella de la entrega de la 003 no coincide con los registros congelados")
		}

		previo, err := escanearCalculo(tx.QueryRow(ctx, selectCalculo+` WHERE proceso_id = $1 AND fase = $2 AND entrega_version = $3`, procesoID, string(fase), entregaVersion))
		if err == nil {
			res = previo
			return nil
		}

		reglas, eReg := leerReglasMerito(ctx, tx, configID)
		dec := json.NewDecoder(strings.NewReader(string(registrosBytes)))
		dec.UseNumber()
		var regs []registroEntrega003
		eDec := dec.Decode(&regs)

		type datosPersona struct {
			usuario, tipoDoc, numDoc, nombre string
		}
		personas := make(map[string]datosPersona, len(regs))
		filas, eFilas := tx.Query(ctx, `SELECT e.id, e.usuario, i.tipo_documento, i.numero_documento,
			TRIM(COALESCE(h.apellido_paterno,'') || ' ' || COALESCE(h.apellido_materno,'') || ', ' || COALESCE(h.nombres,''))
			FROM expediente_inscripcion e
			JOIN apertura_inscripcion ap ON ap.proceso_id = e.proceso_id
			JOIN padron_version pv ON pv.id = ap.padron_id
			JOIN identidad_postulante i ON i.usuario = e.usuario
			JOIN postulante_habilitado h ON h.carga_id = pv.carga_a_id
				AND h.tipo_documento = i.tipo_documento
				AND h.numero_documento = i.numero_documento
				AND h.profesion_codigo = e.profesion
			WHERE e.proceso_id = $1`, procesoID)
		if err := primeroErr(eReg, eDec, eFilas); err != nil {
			return err
		}
		for filas.Next() {
			var expID string
			var dp datosPersona
			_ = filas.Scan(&expID, &dp.usuario, &dp.tipoDoc, &dp.numDoc, &dp.nombre)
			personas[expID] = dp
		}
		filas.Close()

		entradas := make([]merito.EntradaApto, 0, len(regs))
		for _, rg := range regs {
			dp := personas[rg.ExpedienteID]
			entradas = append(entradas, merito.EntradaApto{
				ExpedienteID:    rg.ExpedienteID,
				Usuario:         dp.usuario,
				Profesion:       rg.Profesion,
				TipoDocumento:   dp.tipoDoc,
				NumeroDocumento: dp.numDoc,
				NombreCompleto:  dp.nombre,
				Nota:            rg.Nota,
				PPP:             valorTexto(rg.PPP),
				Bonificacion:    "0.0000",
				InscritoEn:      rg.InscritoEn,
			})
		}

		calc, eCalc := merito.CalcularOrdenMerito(entradas, reglas)
		eIns := tx.QueryRow(ctx, `INSERT INTO calculo_merito
			(proceso_id, fase, entrega_id, entrega_version, configuracion_id, estado,
			 total_aptos, total_no_aptos, empates_pendientes, huella_calculo, calculado_por)
			VALUES ($1,$2,$3,$4,$5,'BORRADOR',$6,$7,$8,$9,$10)
			RETURNING id, calculado_en`,
			procesoID, string(fase), entregaID, entregaVersion, configID,
			len(calc.Posiciones), noAptosEntrega, calc.EmpatesPendientes, calc.HuellaCalculo, actor,
		).Scan(&res.ID, &res.CalculadoEn)
		if err := primeroErr(eCalc, eIns); err != nil {
			return err
		}

		if len(calc.Posiciones) > 0 {
			rows := make([][]any, len(calc.Posiciones))
			for i, p := range calc.Posiciones {
				var grupo any
				if p.GrupoEmpate != "" {
					grupo = p.GrupoEmpate
				}
				rows[i] = []any{
					res.ID, p.ExpedienteID, p.Usuario, p.Profesion, p.TipoDocumento,
					p.DocumentoEnmascarado, p.NombreCompleto, p.NotaEvaluacion, p.PPPVerificado,
					p.BonificacionAplicada, p.PuntajeFinal, p.InscritoEn, grupo, p.Puesto, p.EmpatePendiente,
				}
			}
			if _, err := tx.CopyFrom(
				ctx,
				pgx.Identifier{"posicion_merito"},
				[]string{
					"calculo_id", "expediente_id", "usuario", "profesion", "tipo_documento",
					"documento_enmascarado", "nombre_completo", "nota_evaluacion", "ppp_verificado",
					"bonificacion_aplicada", "puntaje_final", "inscrito_en", "grupo_empate", "puesto", "empate_pendiente",
				},
				pgx.CopyFromRows(rows),
			); err != nil {
				return err
			}
		}

		res.ProcesoID = procesoID
		res.Fase = fase
		res.Estado = "BORRADOR"
		res.TotalAptos = len(calc.Posiciones)
		res.TotalNoAptos = noAptosEntrega
		res.EmpatesPendientes = calc.EmpatesPendientes
		res.HuellaCalculo = calc.HuellaCalculo
		res.CalculadoPor = actor

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "administrador_funcional",
			Accion:       "MERITO_CALCULAR",
			ElementoTipo: "calculo_merito",
			ElementoID:   res.ID,
			Resultado:    auditoria.Permitido,
			Detalle: map[string]any{
				"proceso_id":         procesoID,
				"fase":               string(fase),
				"total_aptos":        res.TotalAptos,
				"empates_pendientes": res.EmpatesPendientes,
				"huella":             res.HuellaCalculo,
			},
		})
	})
	return
}

// ObtenerCalculo devuelve el cálculo vigente de una fase, sus posiciones (filtrables por profesión) y sus actas de sorteo.
func (a Almacen) ObtenerCalculo(ctx context.Context, procesoID string, fase merito.Fase, profesion string, soloPublicado bool) (det casosdeuso.DetalleCalculo, err error) {
	q := selectCalculo + ` WHERE proceso_id = $1 AND fase = $2`
	if soloPublicado {
		q += ` AND estado = 'PUBLICADO'`
	}
	q += ` ORDER BY entrega_version DESC LIMIT 1`
	det.Calculo, err = escanearCalculo(a.Pool.QueryRow(ctx, q, procesoID, string(fase)))
	if errors.Is(err, pgx.ErrNoRows) {
		return det, proceso.NoEncontrado("SIN_CALCULO", "Aún no existe un orden de mérito disponible para esta fase")
	}
	if err != nil {
		return
	}

	filas, err := a.Pool.Query(ctx, `SELECT puesto, profesion, documento_enmascarado, nombre_completo,
		nota_evaluacion::text, ppp_verificado::text, bonificacion_aplicada::text, puntaje_final::text,
		inscrito_en, empate_pendiente, COALESCE(grupo_empate,''), COALESCE(sorteo_acta_id::text,'')
		FROM posicion_merito
		WHERE calculo_id = $1 AND ($2 = '' OR profesion = $2)
		ORDER BY profesion, puesto`, det.Calculo.ID, profesion)
	if err != nil {
		return
	}
	det.Posiciones, err = pgx.CollectRows(filas, func(row pgx.CollectableRow) (p casosdeuso.PosicionVista, err error) {
		err = row.Scan(&p.Puesto, &p.Profesion, &p.DocumentoEnmascarado, &p.NombreCompleto,
			&p.NotaEvaluacion, &p.PPPVerificado, &p.BonificacionAplicada, &p.PuntajeFinal,
			&p.InscritoEn, &p.EmpatePendiente, &p.GrupoEmpate, &p.SorteoActaID)
		return
	})
	if err != nil {
		return
	}

	det.ActasSorteo, err = listarActas(ctx, a.Pool, det.Calculo.ID)
	return
}

// AprobarMerito aprueba el orden de mérito con número de RD y separación de funciones (FR-007).
func (a Almacen) AprobarMerito(ctx context.Context, procesoID string, fase merito.Fase, resolucion, actor string) (res casosdeuso.CalculoResumen, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		c, err := escanearCalculo(tx.QueryRow(ctx, selectCalculo+` WHERE proceso_id = $1 AND fase = $2 ORDER BY entrega_version DESC LIMIT 1 FOR UPDATE`, procesoID, string(fase)))
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("SIN_CALCULO", "No existe cálculo de orden de mérito para aprobar")
		}
		if err != nil {
			return err
		}
		if c.Estado != "BORRADOR" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se puede aprobar un orden de mérito en borrador")
		}
		if c.EmpatesPendientes > 0 {
			return proceso.Conflicto("EMPATES_PENDIENTES", "Existen grupos empatados sin sorteo verificable; resuélvalos antes de aprobar")
		}
		if c.CalculadoPor == actor {
			return proceso.Prohibido("SEPARACION_FUNCIONES", "Quien calculó el orden de mérito no puede aprobarlo")
		}
		var participoEnSorteo bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM acta_sorteo_merito WHERE calculo_id = $1 AND ejecutado_por = $2)`, c.ID, actor).Scan(&participoEnSorteo)
		if participoEnSorteo {
			return proceso.Prohibido("SEPARACION_FUNCIONES", "Quien ejecutó un sorteo del orden de mérito no puede aprobarlo")
		}

		if _, err := tx.Exec(ctx, `UPDATE calculo_merito
			SET estado = 'APROBADO', aprobado_por = $2, aprobado_en = clock_timestamp(), resolucion_aprobacion = $3
			WHERE id = $1`, c.ID, actor, resolucion); err != nil {
			return err
		}
		c.Estado = "APROBADO"
		c.AprobadoPor = actor
		c.ResolucionAprobacion = resolucion
		res = c

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "aprobador_digep",
			Accion:       "MERITO_APROBAR",
			ElementoTipo: "calculo_merito",
			ElementoID:   c.ID,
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

// PublicarMerito congela y publica oficialmente el listado de aptos y el de no aptos enmascarados (FR-008).
func (a Almacen) PublicarMerito(ctx context.Context, procesoID string, fase merito.Fase, actor string) (res casosdeuso.CalculoResumen, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		c, err := escanearCalculo(tx.QueryRow(ctx, selectCalculo+` WHERE proceso_id = $1 AND fase = $2 ORDER BY entrega_version DESC LIMIT 1 FOR UPDATE`, procesoID, string(fase)))
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("SIN_CALCULO", "No existe cálculo de orden de mérito para publicar")
		}
		if err != nil {
			return err
		}
		if c.Estado != "APROBADO" {
			return proceso.Conflicto("ESTADO_INVALIDO", "El orden de mérito debe estar aprobado por DIGEP antes de publicarse")
		}

		// Construir listado de aptos enmascarados
		fAptos, err := tx.Query(ctx, `SELECT puesto, profesion, documento_enmascarado, nombre_completo,
			nota_evaluacion::text, ppp_verificado::text, bonificacion_aplicada::text, puntaje_final::text,
			inscrito_en, empate_pendiente, COALESCE(grupo_empate,''), COALESCE(sorteo_acta_id::text,'')
			FROM posicion_merito WHERE calculo_id = $1 ORDER BY profesion, puesto`, c.ID)
		if err != nil {
			return err
		}
		aptos, err := pgx.CollectRows(fAptos, func(row pgx.CollectableRow) (p casosdeuso.PosicionVista, err error) {
			err = row.Scan(&p.Puesto, &p.Profesion, &p.DocumentoEnmascarado, &p.NombreCompleto,
				&p.NotaEvaluacion, &p.PPPVerificado, &p.BonificacionAplicada, &p.PuntajeFinal,
				&p.InscritoEn, &p.EmpatePendiente, &p.GrupoEmpate, &p.SorteoActaID)
			return
		})
		if err != nil {
			return err
		}

		// Construir listado de no aptos enmascarados con causal
		fNo, err := tx.Query(ctx, `SELECT e.profesion, i.numero_documento,
			TRIM(COALESCE(h.apellido_paterno,'') || ' ' || COALESCE(h.apellido_materno,'') || ', ' || COALESCE(h.nombres,'')),
			COALESCE(d.causal, 'NO_APTO')
			FROM expediente_inscripcion e
			JOIN dictamen_inscripcion d ON d.expediente_id = e.id AND d.resultado = 'NO_APTO'
			JOIN apertura_inscripcion ap ON ap.proceso_id = e.proceso_id
			JOIN padron_version pv ON pv.id = ap.padron_id
			JOIN identidad_postulante i ON i.usuario = e.usuario
			JOIN postulante_habilitado h ON h.carga_id = pv.carga_a_id
				AND h.tipo_documento = i.tipo_documento
				AND h.numero_documento = i.numero_documento
				AND h.profesion_codigo = e.profesion
			WHERE e.proceso_id = $1
			ORDER BY e.profesion, h.apellido_paterno, h.nombres`, procesoID)
		if err != nil {
			return err
		}
		noAptos, err := pgx.CollectRows(fNo, func(row pgx.CollectableRow) (n casosdeuso.NoAptoPublico, err error) {
			var numDoc string
			err = row.Scan(&n.Profesion, &numDoc, &n.NombreCompleto, &n.Causal)
			n.DocumentoEnmascarado = merito.EnmascararDocumento(numDoc)
			return
		})
		if err != nil {
			return err
		}

		aptosJSON := aJSON(aptos)
		noAptosJSON := aJSON(noAptos)
		huellaPub, _ := merito.HuellaCanonica(map[string]any{
			"procesoId": procesoID,
			"fase":      string(fase),
			"aptos":     aptos,
			"noAptos":   noAptos,
		})

		_, e1 := tx.Exec(ctx, `INSERT INTO listado_merito_publicado
			(calculo_id, proceso_id, fase, listado_aptos, listado_no_aptos, huella, publicado_por)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			c.ID, procesoID, string(fase), aptosJSON, noAptosJSON, huellaPub, actor)
		_, e2 := tx.Exec(ctx, `UPDATE calculo_merito
			SET estado = 'PUBLICADO', publicado_por = $2, publicado_en = clock_timestamp(), huella_publicacion = $3
			WHERE id = $1`, c.ID, actor, huellaPub)
		_, e3 := tx.Exec(ctx, `INSERT INTO aviso_merito (expediente_id, fase, evento)
			SELECT e.id, $2, 'MERITO_PUBLICADO'
			FROM expediente_inscripcion e
			JOIN dictamen_inscripcion d ON d.expediente_id = e.id
			WHERE e.proceso_id = $1
			ON CONFLICT DO NOTHING`, procesoID, string(fase))
		if err := primeroErr(e1, e2, e3); err != nil {
			return err
		}

		c.Estado = "PUBLICADO"
		c.PublicadoPor = actor
		c.HuellaPublicacion = huellaPub
		res = c

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "comite_central",
			Accion:       "MERITO_PUBLICAR",
			ElementoTipo: "calculo_merito",
			ElementoID:   c.ID,
			Resultado:    auditoria.Permitido,
			Detalle: map[string]any{
				"proceso_id": procesoID,
				"fase":       string(fase),
				"huella":     huellaPub,
				"aptos":      len(aptos),
				"no_aptos":   len(noAptos),
			},
		})
	})
	return
}

// ObtenerMiMerito devuelve al postulante autenticado su desglose de puntaje, puesto y turno (FR-012).
func (a Almacen) ObtenerMiMerito(ctx context.Context, procesoID string, fase merito.Fase, usuario string) (mi casosdeuso.MiMerito, err error) {
	var calcID, configID string
	err = a.Pool.QueryRow(ctx, `SELECT id, configuracion_id FROM calculo_merito
		WHERE proceso_id = $1 AND fase = $2 AND estado = 'PUBLICADO'
		ORDER BY entrega_version DESC LIMIT 1`, procesoID, string(fase)).Scan(&calcID, &configID)
	if errors.Is(err, pgx.ErrNoRows) {
		return casosdeuso.MiMerito{Condicion: "PENDIENTE"}, nil
	}
	if err != nil {
		return
	}

	var inscritoEn time.Time
	err = a.Pool.QueryRow(ctx, `SELECT profesion, nota_evaluacion::text, ppp_verificado::text,
		puntaje_final::text, puesto, inscrito_en, COALESCE(sorteo_acta_id::text,'')
		FROM posicion_merito WHERE calculo_id = $1 AND usuario = $2`, calcID, usuario).Scan(
		&mi.Profesion, &mi.NotaEvaluacion, &mi.PPPVerificado, &mi.PuntajeFinal, &mi.Puesto, &inscritoEn, &mi.SorteoActaID,
	)
	if err == nil {
		mi.Condicion = "APTO"
		mi.InscritoEn = &inscritoEn
		mi.FormulaAplicada = "PPP × 0,3 + Nota × 0,7 (truncado a 4 decimales)"

		var turno casosdeuso.TurnoPostulante
		errT := a.Pool.QueryRow(ctx, `SELECT s.id, s.nombre, s.inicio, s.fin, t.numero_turno
			FROM turno_adjudicacion t
			JOIN sala_programada s ON s.id = t.sala_id
			JOIN programa_adjudicacion p ON p.id = t.programa_id
			WHERE p.calculo_id = $1 AND p.estado = 'PUBLICADO' AND t.usuario = $2`, calcID, usuario).Scan(
			&turno.SalaID, &turno.SalaNombre, &turno.Inicio, &turno.Fin, &turno.NumeroTurno,
		)
		if errT == nil {
			mi.Turno = &turno
		}
		return mi, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return
	}

	// Comprobar si fue dictaminado NO_APTO en este proceso
	var prof, causal string
	err = a.Pool.QueryRow(ctx, `SELECT e.profesion, COALESCE(d.causal, 'NO_APTO')
		FROM expediente_inscripcion e
		JOIN dictamen_inscripcion d ON d.expediente_id = e.id AND d.resultado = 'NO_APTO'
		WHERE e.proceso_id = $1 AND e.usuario = $2`, procesoID, usuario).Scan(&prof, &causal)
	if err == nil {
		return casosdeuso.MiMerito{Condicion: "NO_APTO", Profesion: prof, CausalNoApto: causal}, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return casosdeuso.MiMerito{Condicion: "PENDIENTE"}, nil
	}
	return
}

// ObtenerPublicacionPublica devuelve los listados publicados, actas de sorteo y programa de salas sin PII (FR-008, FR-013).
func (a Almacen) ObtenerPublicacionPublica(ctx context.Context, procesoID string, fase merito.Fase, profesion string) (pub casosdeuso.PublicacionPublica, err error) {
	pub.Fase = fase
	var calcID string
	var aptosRaw, noAptosRaw []byte
	err = a.Pool.QueryRow(ctx, `SELECT (pr.anio::text || '-' || pr.periodo), l.calculo_id, l.huella, l.listado_aptos, l.listado_no_aptos
		FROM listado_merito_publicado l
		JOIN proceso pr ON pr.id = l.proceso_id
		WHERE l.proceso_id = $1 AND l.fase = $2
		ORDER BY l.publicado_en DESC LIMIT 1`, procesoID, string(fase)).Scan(
		&pub.ProcesoCodigo, &calcID, &pub.HuellaMerito, &aptosRaw, &noAptosRaw,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return pub, proceso.NoEncontrado("NO_PUBLICADO", "El orden de mérito aún no ha sido publicado")
	}
	if err != nil {
		return
	}

	var aptosTodos []casosdeuso.PosicionVista
	var noAptosTodos []casosdeuso.NoAptoPublico
	_ = json.Unmarshal(aptosRaw, &aptosTodos)
	_ = json.Unmarshal(noAptosRaw, &noAptosTodos)
	pub.Aptos = []casosdeuso.PosicionVista{}
	for _, x := range aptosTodos {
		if profesion == "" || x.Profesion == profesion {
			pub.Aptos = append(pub.Aptos, x)
		}
	}
	pub.NoAptos = []casosdeuso.NoAptoPublico{}
	for _, x := range noAptosTodos {
		if profesion == "" || x.Profesion == profesion {
			pub.NoAptos = append(pub.NoAptos, x)
		}
	}

	pub.ActasSorteo, err = listarActas(ctx, a.Pool, calcID)
	if err != nil {
		return
	}

	prog, errP := a.ObtenerPrograma(ctx, procesoID, fase, true)
	if errP == nil {
		pub.HuellaPrograma = prog.HuellaEntrega
		pub.Salas = []merito.SalaEntrada{}
		for _, s := range prog.Salas {
			if profesion == "" || s.Profesion == profesion {
				pub.Salas = append(pub.Salas, s)
			}
		}
	} else {
		pub.Salas = []merito.SalaEntrada{}
	}
	return pub, nil
}
