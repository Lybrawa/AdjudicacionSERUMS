package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/merito"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

func listarActas(ctx context.Context, db plataforma.Consultor, calculoID string) ([]merito.ActaSorteo, error) {
	filas, err := db.Query(ctx, `SELECT id, profesion, grupo_clave, semilla_publica, algoritmo,
		participantes, resultado, huella_acta, ejecutado_por
		FROM acta_sorteo_merito WHERE calculo_id = $1 ORDER BY ejecutado_en`, calculoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(row pgx.CollectableRow) (a merito.ActaSorteo, err error) {
		var partRaw, resRaw []byte
		err = row.Scan(&a.ID, &a.Profesion, &a.GrupoClave, &a.SemillaPublica, &a.Algoritmo,
			&partRaw, &resRaw, &a.HuellaActa, &a.EjecutadoPor)
		_ = json.Unmarshal(partRaw, &a.Participantes)
		_ = json.Unmarshal(resRaw, &a.Resultado)
		return
	})
}

// Sortear resuelve de forma determinista e irreversible un grupo empatado y registra el acta inmutable (FR-006).
func (a Almacen) Sortear(ctx context.Context, procesoID string, fase merito.Fase, profesion, grupoClave, semilla, actor string) (acta merito.ActaSorteo, err error) {
	err = plataforma.EnTransaccion(ctx, a.Pool, func(tx pgx.Tx) error {
		c, err := escanearCalculo(tx.QueryRow(ctx, selectCalculo+` WHERE proceso_id = $1 AND fase = $2 ORDER BY entrega_version DESC LIMIT 1 FOR UPDATE`, procesoID, string(fase)))
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("SIN_CALCULO", "No existe cálculo de orden de mérito para sortear")
		}
		if err != nil {
			return err
		}
		if c.Estado != "BORRADOR" {
			return proceso.Conflicto("ESTADO_INVALIDO", "Solo se pueden ejecutar sorteos mientras el orden de mérito está en borrador")
		}

		var yaExiste bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM acta_sorteo_merito WHERE calculo_id = $1 AND profesion = $2 AND grupo_clave = $3)`, c.ID, profesion, grupoClave).Scan(&yaExiste)
		if yaExiste {
			return proceso.Conflicto("SORTEO_YA_EJECUTADO", "Este grupo empatado ya fue resuelto y no puede volver a sortearse")
		}

		filas, err := tx.Query(ctx, `SELECT expediente_id, documento_enmascarado, nombre_completo, puesto
			FROM posicion_merito
			WHERE calculo_id = $1 AND profesion = $2 AND grupo_empate = $3 AND empate_pendiente = true
			ORDER BY puesto`, c.ID, profesion, grupoClave)
		if err != nil {
			return err
		}
		var participantes []merito.ParticipanteSorteo
		puestoInicial := 0
		for filas.Next() {
			var p merito.ParticipanteSorteo
			var puesto int
			_ = filas.Scan(&p.ExpedienteID, &p.DocumentoEnmascarado, &p.NombreCompleto, &puesto)
			if puestoInicial == 0 || puesto < puestoInicial {
				puestoInicial = puesto
			}
			participantes = append(participantes, p)
		}
		filas.Close()
		if len(participantes) < 2 {
			return proceso.NoEncontrado("GRUPO_NO_ENCONTRADO", "No se encontró un grupo empatado pendiente con esa clave")
		}

		acta, err = merito.EjecutarSorteo(procesoID, fase, profesion, grupoClave, semilla, puestoInicial, participantes)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO acta_sorteo_merito
			(calculo_id, profesion, grupo_clave, semilla_publica, algoritmo, participantes, resultado, huella_acta, ejecutado_por)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			RETURNING id`,
			c.ID, profesion, grupoClave, acta.SemillaPublica, acta.Algoritmo, aJSON(acta.Participantes), aJSON(acta.Resultado), acta.HuellaActa, actor,
		).Scan(&acta.ID)
		if err != nil {
			return err
		}
		acta.EjecutadoPor = actor

		// Actualizar puestos definitivos (restricción UNIQUE(calculo_id, profesion, puesto) es DEFERRABLE INITIALLY DEFERRED)
		for _, r := range acta.Resultado {
			if _, err := tx.Exec(ctx, `UPDATE posicion_merito
				SET puesto = $3, empate_pendiente = false, sorteo_acta_id = $4
				WHERE calculo_id = $1 AND expediente_id = $2`,
				c.ID, r.ExpedienteID, r.PuestoFinal, acta.ID); err != nil {
				return err
			}
		}

		var pendientes int
		e1 := tx.QueryRow(ctx, `SELECT count(DISTINCT (profesion, grupo_empate))
			FROM posicion_merito WHERE calculo_id = $1 AND empate_pendiente = true`, c.ID).Scan(&pendientes)
		_, e2 := tx.Exec(ctx, `UPDATE calculo_merito SET empates_pendientes = $2 WHERE id = $1`, c.ID, pendientes)
		if err := primeroErr(e1, e2); err != nil {
			return err
		}

		return auditoriabd.Registrar(ctx, tx, auditoria.Entrada{
			Usuario:      actor,
			Rol:          "administrador_funcional",
			Accion:       "MERITO_SORTEAR",
			ElementoTipo: "acta_sorteo_merito",
			ElementoID:   acta.ID,
			Resultado:    auditoria.Permitido,
			Detalle: map[string]any{
				"proceso_id":      procesoID,
				"fase":            string(fase),
				"profesion":       profesion,
				"grupo_clave":     grupoClave,
				"semilla_publica": acta.SemillaPublica,
				"huella_acta":     acta.HuellaActa,
			},
		})
	})
	return
}

// VerificarActa recalcula el sorteo desde la semilla y participantes persistidos para comprobar integridad (FR-006).
func (a Almacen) VerificarActa(ctx context.Context, actaID string, permitirBorrador bool) (merito.VerificacionSorteo, error) {
	var acta merito.ActaSorteo
	var procesoID, faseStr, estadoCalculo string
	var partRaw, resRaw []byte
	err := a.Pool.QueryRow(ctx, `SELECT a.id, c.proceso_id, c.fase, c.estado, a.profesion, a.grupo_clave,
		a.semilla_publica, a.algoritmo, a.participantes, a.resultado, a.huella_acta, a.ejecutado_por
		FROM acta_sorteo_merito a
		JOIN calculo_merito c ON c.id = a.calculo_id
		WHERE a.id = $1`, actaID).Scan(
		&acta.ID, &procesoID, &faseStr, &estadoCalculo, &acta.Profesion, &acta.GrupoClave,
		&acta.SemillaPublica, &acta.Algoritmo, &partRaw, &resRaw, &acta.HuellaActa, &acta.EjecutadoPor,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return merito.VerificacionSorteo{}, proceso.NoEncontrado("ACTA_NO_ENCONTRADA", "No se encontró el acta de sorteo solicitada")
	}
	if err != nil {
		return merito.VerificacionSorteo{}, err
	}
	if !permitirBorrador && estadoCalculo != "PUBLICADO" {
		return merito.VerificacionSorteo{}, proceso.NoEncontrado("ACTA_NO_PUBLICADA", "El acta aún no es pública")
	}
	_ = json.Unmarshal(partRaw, &acta.Participantes)
	_ = json.Unmarshal(resRaw, &acta.Resultado)
	return merito.VerificarActaSorteo(procesoID, merito.Fase(faseStr), acta)
}
