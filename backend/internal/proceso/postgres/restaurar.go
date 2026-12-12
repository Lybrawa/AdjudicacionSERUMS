package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/proceso"
)

// NombreRestauracion describe el origen de una restauración: un incidente o la cancelación de una
// corrección (RN-051).
func NombreRestauracion(r Restauracion) string {
	if r.IncidenteID == "" {
		return "restauracion-por-cancelacion-de-correccion"
	}
	return "restauracion-" + r.IncidenteID
}

// restaurarConfiguracion crea la versión numero+1 de la configuración con las reglas y el
// cronograma de la forma canónica verificada (RN-046). No vuelve a validar: el contenido es
// exactamente el que se congeló y publicó.
func restaurarConfiguracion(ctx context.Context, tx pgx.Tx, r Restauracion) (string, error) {
	var reglas []proceso.Regla
	var hitos []proceso.Hito
	for _, l := range proceso.LineasCanonicas(r.Canonico) {
		c := proceso.CamposCanonicos(l)
		if len(c) != 3 {
			return "", fmt.Errorf("línea de configuración inválida: %q", l)
		}
		if proceso.EsHito(c[0]) {
			inicio, err := time.Parse(time.RFC3339, c[1])
			if err != nil {
				return "", err
			}
			fin, err := time.Parse(time.RFC3339, c[2])
			if err != nil {
				return "", err
			}
			hitos = append(hitos, proceso.Hito{Hito: c[0], Inicio: inicio, Fin: fin})
			continue
		}
		reglas = append(reglas, proceso.Regla{Clave: c[0], Valor: json.RawMessage(c[1]), Norma: c[2]})
	}
	actual, err := NumeroVigente(ctx, tx, r.Proceso.ID)
	if err != nil {
		return "", err
	}
	var id string
	if err := tx.QueryRow(ctx, sqlInsertarVersion, r.Proceso.ID, actual+1, NombreRestauracion(r),
		"RESTAURACION", nil, "sistema").Scan(&id, new(time.Time)); err != nil {
		return "", err
	}
	lote := &pgx.Batch{}
	for _, x := range reglas {
		lote.Queue(sqlInsertarRegla, id, x.Clave, string(x.Valor), x.Norma)
	}
	for _, h := range hitos {
		lote.Queue(sqlInsertarHito, id, h.Hito, h.Inicio, h.Fin)
	}
	return id, tx.SendBatch(ctx, lote).Close()
}
