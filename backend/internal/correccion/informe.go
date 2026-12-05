package correccion

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/padron"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

func init() {
	// RN-032: en corrección solo cambian los elementos del alcance de la reapertura confirmada.
	proceso.PermisoCorreccion = func(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, e proceso.Elemento) (bool, error) {
		var ok bool
		err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reapertura x JOIN resolucion_cambio c ON c.resolucion_id = x.resolucion_id
			WHERE x.proceso_id = $1 AND x.estado = 'CONFIRMADA' AND c.elemento = $2)`, p.ID, string(e)).Scan(&ok)
		return ok, err
	}
	proceso.AntesDeRecerrar = antesDeRecerrar
}

// calcularInforme compara lo congelado en el último cierre con lo vigente y lo coteja con el alcance.
func calcularInforme(ctx context.Context, q plataforma.Consultor, procesoID string, alcance []proceso.Cambio) (*Informe, error) {
	hs, err := ultimoCierre(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	var cambios []CambioDetallado
	for _, h := range hs {
		f := proceso.Fuentes[h.Elemento]
		antes, err := f.Canonico(ctx, q, h.VersionID)
		if err != nil {
			return nil, err
		}
		vigente, err := f.Vigente(ctx, q, procesoID)
		if err != nil {
			return nil, err
		}
		despues := ""
		if vigente != "" {
			if despues, err = f.Canonico(ctx, q, vigente); err != nil {
				return nil, err
			}
		}
		cambios = append(cambios, Detallar(h.Elemento, antes, despues)...)
	}
	return Cotejar(alcance, cambios), nil
}

// antesDeRecerrar exige que lo corregido coincida con el alcance (RN-037), guarda el informe de
// cambios y cierra la reapertura, dentro de la transacción del cierre.
func antesDeRecerrar(ctx context.Context, tx pgx.Tx, p *proceso.Proceso) (string, string, error) {
	var id, resolucionID, numero string
	err := tx.QueryRow(ctx, `SELECT x.id, x.resolucion_id, r.numero FROM reapertura x JOIN resolucion r ON r.id = x.resolucion_id
		WHERE x.proceso_id = $1 AND x.estado = 'CONFIRMADA' FOR UPDATE OF x`, p.ID).Scan(&id, &resolucionID, &numero)
	if err == pgx.ErrNoRows {
		return "", "", proceso.NuevoRechazo(http.StatusConflict, "ESTADO_NO_PERMITIDO", "El proceso no tiene una reapertura confirmada")
	}
	if err != nil {
		return "", "", err
	}
	alcance, err := alcanceDe(ctx, tx, resolucionID)
	if err != nil {
		return "", "", err
	}
	inf, err := calcularInforme(ctx, tx, p.ID, alcance)
	if err != nil {
		return "", "", err
	}
	if err := inf.Error(); err != nil {
		return "", "", err
	}
	for _, c := range inf.Cambios {
		anterior, _ := json.Marshal(c.ValorAnterior)
		nuevo, _ := json.Marshal(c.ValorNuevo)
		if _, err := tx.Exec(ctx, `INSERT INTO informe_cambio (reapertura_id, elemento, clave, accion, campos, valor_anterior,
			valor_nuevo, en_alcance) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, id, string(c.Elemento), c.Clave, c.Accion,
			c.Campos, nulo(c.ValorAnterior, anterior), nulo(c.ValorNuevo, nuevo), c.EnAlcance); err != nil {
			return "", "", err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE reapertura SET estado = 'CERRADA', cerrada_en = now() WHERE id = $1`, id); err != nil {
		return "", "", err
	}
	return id, numero, nil
}

func nulo(m map[string]string, b []byte) any {
	if m == nil {
		return nil
	}
	return json.RawMessage(b)
}

// InformeDe devuelve el informe de cambios de la reapertura: la vista previa mientras está
// CONFIRMADA y el informe guardado cuando está CERRADA (FR-060, FR-062). Si enmascarar, el número de
// documento de los postulantes queda con sus tres últimos caracteres (Administrador funcional).
func InformeDe(ctx context.Context, q plataforma.Consultor, reaperturaID string, enmascarar bool) (*Informe, error) {
	x, err := ObtenerReapertura(ctx, q, reaperturaID)
	if err != nil {
		return nil, err
	}
	var inf *Informe
	switch x.Estado {
	case Confirmada:
		alcance, err := alcanceDe(ctx, q, x.ResolucionID)
		if err != nil {
			return nil, err
		}
		if inf, err = calcularInforme(ctx, q, x.ProcesoID, alcance); err != nil {
			return nil, err
		}
	case Cerrada:
		if inf, err = informeGuardado(ctx, q, x.ID); err != nil {
			return nil, err
		}
	default:
		return nil, proceso.NuevoRechazo(http.StatusConflict, "ESTADO_NO_PERMITIDO",
			"El informe de cambios existe para una reapertura confirmada o cerrada")
	}
	if enmascarar {
		EnmascararInforme(inf)
	}
	return inf, nil
}

func informeGuardado(ctx context.Context, q plataforma.Consultor, id string) (*Informe, error) {
	filas, err := q.Query(ctx, `SELECT elemento, clave, accion, campos, valor_anterior, valor_nuevo, en_alcance FROM informe_cambio
		WHERE reapertura_id = $1 ORDER BY array_position(ARRAY['CONFIGURACION','OFERTA','PADRON'], elemento), clave`, id)
	if err != nil {
		return nil, err
	}
	cambios, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (CambioDetallado, error) {
		var c CambioDetallado
		err := f.Scan(&c.Elemento, &c.Clave, &c.Accion, &c.Campos, &c.ValorAnterior, &c.ValorNuevo, &c.EnAlcance)
		return c, err
	})
	if err != nil {
		return nil, err
	}
	inf := &Informe{CoincideConAlcance: true, Cambios: cambios, Faltantes: []proceso.Cambio{}}
	if inf.Cambios == nil {
		inf.Cambios = []CambioDetallado{}
	}
	return inf, nil
}

func enmascararClave(clave string) string {
	doc, resto, ok := strings.Cut(clave, "|")
	if !ok {
		return padron.Enmascarar(clave)
	}
	return padron.Enmascarar(doc) + "|" + resto
}

// EnmascararInforme oculta el número de documento en las claves y valores del padrón.
func EnmascararInforme(inf *Informe) {
	for i := range inf.Cambios {
		c := &inf.Cambios[i]
		if c.Elemento != proceso.ElementoPadron {
			continue
		}
		c.Clave = enmascararClave(c.Clave)
		for _, v := range []map[string]string{c.ValorAnterior, c.ValorNuevo} {
			if d, ok := v["numero_documento"]; ok {
				v["numero_documento"] = padron.Enmascarar(d)
			}
		}
	}
	for i := range inf.Faltantes {
		if inf.Faltantes[i].Elemento == proceso.ElementoPadron {
			inf.Faltantes[i].Clave = enmascararClave(inf.Faltantes[i].Clave)
		}
	}
}
