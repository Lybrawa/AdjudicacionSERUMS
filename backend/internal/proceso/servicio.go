package proceso

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
)

// Acciones de auditoría de esta historia.
const (
	AccionCrear                = "PROCESO_CREAR"
	AccionGuardarConfiguracion = "CONFIGURACION_GUARDAR"
)

// Crear registra un proceso en EN_PREPARACION y lo audita en la misma transacción. Un segundo
// proceso con el mismo año y periodo se rechaza con PROCESO_DUPLICADO (RN-001).
func Crear(ctx context.Context, pool *pgxpool.Pool, anio int, periodo string, e auditoria.Entrada) (*Proceso, error) {
	if anio < 2020 || anio > 2100 || periodo != "I" && periodo != "II" {
		return nil, NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS",
			"El año debe estar entre 2020 y 2100 y el periodo debe ser I o II")
	}
	var p *Proceso
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		var err error
		p, err = escanear(tx.QueryRow(ctx, sqlInsertarProceso, anio, periodo, e.Usuario))
		if err != nil {
			if plataforma.EsViolacionUnica(err, "proceso_unico") {
				return NuevoRechazo(http.StatusConflict, "PROCESO_DUPLICADO",
					"Ya existe el proceso "+(&Proceso{Anio: anio, Periodo: periodo}).Nombre())
			}
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionCrear, "proceso", p.ID
		e.Detalle = map[string]any{"nombre": p.Nombre()}
		return auditoria.Registrar(ctx, tx, e)
	})
	return p, err
}

// GuardarConfiguracion guarda una versión nueva si el proceso admite cambios en su configuración
// (R-18) y la audita.
func GuardarConfiguracion(ctx context.Context, pool *pgxpool.Pool, procesoID string, entrada ConfiguracionEntrada,
	numeroVisto int, e auditoria.Entrada) (*Configuracion, error) {
	var c *Configuracion
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		p, err := BloquearProceso(ctx, tx, procesoID, 0)
		if err != nil {
			return err
		}
		if err := ExigirModificable(ctx, tx, p, ElementoConfiguracion); err != nil {
			return err
		}
		cat, err := CargarCatalogo(ctx, tx)
		if err != nil {
			return err
		}
		origen := "NORMAL"
		var reapertura *string
		if p.Estado == EnCorreccion {
			origen = "CORRECCION"
			if reapertura, err = ReaperturaActiva(ctx, tx, procesoID); err != nil {
				return err
			}
		}
		c, err = GuardarVersion(ctx, tx, p, cat, entrada, numeroVisto, origen, reapertura, e.Usuario)
		if err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionGuardarConfiguracion, "proceso", procesoID
		e.Detalle = map[string]any{"numero": c.Numero, "motivo": c.Motivo, "completa": c.Completa}
		return auditoria.Registrar(ctx, tx, e)
	})
	return c, err
}

// ConFaltantes completa la versión leída con su estado de completitud.
func ConFaltantes(ctx context.Context, q plataforma.Consultor, vs ...*Configuracion) error {
	cat, err := CargarCatalogo(ctx, q)
	if err != nil {
		return err
	}
	for _, v := range vs {
		v.Faltantes = Faltantes(cat, v.ConfiguracionEntrada)
		v.Completa = len(v.Faltantes) == 0
	}
	return nil
}

// ElementoAprobado indica si la oferta o el padrón del proceso están aprobados. Los proveen los
// paquetes oferta (US2) y padron (US3); mientras no existan, no lo están.
var (
	OfertaAprobada = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) { return false, nil }
	PadronAprobado = func(ctx context.Context, q plataforma.Consultor, procesoID string) (bool, error) { return false, nil }
)

// Preparacion dice qué falta para marcar el proceso como listo para convocar (RN-016):
// configuración completa, oferta aprobada y padrón aprobado.
func Preparacion(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error) {
	if _, err := Obtener(ctx, q, procesoID); err != nil {
		return nil, err
	}
	faltantes := []string{}
	c, err := Vigente(ctx, q, procesoID)
	if r, ok := ComoRechazo(err); ok && r.Status == http.StatusNotFound {
		faltantes = append(faltantes, "Falta registrar la configuración del proceso")
	} else if err != nil {
		return nil, err
	} else {
		if err := ConFaltantes(ctx, q, c); err != nil {
			return nil, err
		}
		faltantes = append(faltantes, c.Faltantes...)
	}
	if ok, err := OfertaAprobada(ctx, q, procesoID); err != nil {
		return nil, err
	} else if !ok {
		faltantes = append(faltantes, "La oferta de plazas no está aprobada")
	}
	if ok, err := PadronAprobado(ctx, q, procesoID); err != nil {
		return nil, err
	} else if !ok {
		faltantes = append(faltantes, "El padrón de postulantes no está aprobado")
	}
	incoherencias, err := Incoherencias(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	faltantes = append(faltantes, incoherencias...)
	return faltantes, nil
}
