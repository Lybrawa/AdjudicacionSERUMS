package casosdeuso

import (
	"context"
	"time"

	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

// Encolar arma la siguiente fila del proceso, la firma y la guarda en la cola, que vive en la
// transacción del llamador (patrón outbox, R-21): si la transacción se confirma, la fila se
// publicará; si no, no existe. huellas usa las claves configuracion, oferta y padron.
func Encolar(ctx context.Context, c Cola, f *publicacion.Firmante, p *proceso.Proceso, tipo string,
	huellas map[string]string, resolucion *string, descripcion string, ahora time.Time) (*publicacion.Fila, error) {
	secuencia, anterior, err := c.Ultima(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	fila, err := f.NuevaFila(p.Nombre(), secuencia+1, tipo, ahora.UTC().Truncate(time.Second), huellas, resolucion, descripcion, anterior)
	if err != nil {
		return nil, err
	}
	return fila, c.Insertar(ctx, p.ID, fila)
}

// FilaDeCierre encola la fila del cierre: CIERRE en el cierre inicial y CORRECCION, con el número
// de la resolución, al cerrar una corrección (RN-035, T122).
func FilaDeCierre(ctx context.Context, c Cola, f *publicacion.Firmante, p *proceso.Proceso, info proceso.CierreInfo,
	huellas []proceso.HuellaGuardada, ahora time.Time) error {
	if info.ReaperturaID != nil {
		_, err := Encolar(ctx, c, f, p, publicacion.TipoCorreccion, publicacion.HuellasPorClave(huellas), info.Resolucion,
			"Corrección ordenada por resolución de la DIGEP", ahora)
		return err
	}
	_, err := Encolar(ctx, c, f, p, publicacion.TipoCierre, publicacion.HuellasPorClave(huellas), nil,
		"Cierre de la preparación del proceso", ahora)
	return err
}
