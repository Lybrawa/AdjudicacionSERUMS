package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
)

func encolarAviso(ctx context.Context, tx pgx.Tx, id, evento string) error {
	_, err := tx.Exec(ctx, "INSERT INTO aviso_inscripcion(expediente_id,evento) VALUES($1,$2) ON CONFLICT DO NOTHING", id, evento)
	return err
}

// El buzón de prueba conserva el mensaje cifrado. No necesita SMTP.
func (p Postulantes) SimularAvisos(ctx context.Context) error {
	return plataforma.EnTransaccion(ctx, p.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT a.expediente_id,a.evento,c.datos_cifrados FROM aviso_inscripcion a
 JOIN cargo_inscripcion c USING(expediente_id) WHERE a.enviado_en IS NULL AND a.proximo_intento<=now()
 ORDER BY a.proximo_intento LIMIT 25 FOR UPDATE OF a SKIP LOCKED`)
		if err != nil {
			return err
		}
		type aviso struct {
			ID, Evento string
			Cargo      []byte
		}
		lote, err := pgx.CollectRows(rows, pgx.RowToStructByPos[aviso])
		if err != nil {
			return err
		}
		for _, a := range lote {
			datos, err := p.Cifrador.Descifrar(a.Cargo)
			var cargo reciboDatos
			var mensaje []byte
			if err == nil && json.Unmarshal(datos, &cargo) == nil && cargo.Correo != "" && cargo.Autorizacion == casosdeuso.TextoAutorizacionCorreo {
				mensaje = p.Cifrador.Cifrar([]byte("Para: " + cargo.Correo + "\nTiene una actualización en SERUMS. Consulte su tablero."))
			}
			_, err = tx.Exec(ctx, `UPDATE aviso_inscripcion SET intentos=intentos+1,proximo_intento=now()+interval '1 minute',
 mensaje_cifrado=$3,enviado_en=CASE WHEN $3::bytea IS NOT NULL THEN clock_timestamp() END
 WHERE expediente_id=$1 AND evento=$2`, a.ID, a.Evento, mensaje)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
