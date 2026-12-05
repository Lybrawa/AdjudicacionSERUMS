package integridad

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

// Orígenes de una verificación.
const (
	OrigenPeriodica = "PERIODICA"
	OrigenManual    = "MANUAL"
)

// Servicio reúne lo que necesita la integridad.
type Servicio struct {
	Pool           *pgxpool.Pool
	Cifrador       *plataforma.Cifrador
	Firmante       *publicacion.Firmante // nil: no se encolan filas públicas
	Publico        publicacion.Destino   // copia pública; nil o con error: solo se compara con lo guardado
	Adjudicaciones Adjudicaciones
}

func (s *Servicio) adjudicaciones() Adjudicaciones {
	if s.Adjudicaciones == nil {
		return SinAdjudicaciones{}
	}
	return s.Adjudicaciones
}

var claveElemento = map[proceso.Elemento]string{
	proceso.ElementoConfiguracion: "configuracion", proceso.ElementoOferta: "oferta", proceso.ElementoPadron: "padron",
}

// publicadas lee de la copia pública las huellas de la última fila de cierre, corrección o
// resolución del proceso. Si la copia no responde o va atrasada respecto de la base, devuelve nil
// y lo registra como advertencia técnica, no como incidente (R-22). Un error de la base sí se
// devuelve: sin él se omitiría en silencio la comparación con lo publicado.
func (s *Servicio) publicadas(ctx context.Context, p *proceso.Proceso) (map[string]string, error) {
	if s.Publico == nil {
		return nil, nil
	}
	var ultima int
	if err := s.Pool.QueryRow(ctx, `SELECT coalesce(max(secuencia), 0) FROM publicacion
		WHERE proceso_id = $1 AND tipo <> 'INCIDENTE'`, p.ID).Scan(&ultima); err != nil {
		return nil, err
	}
	if ultima == 0 {
		return nil, nil
	}
	b, err := s.Publico.Leer(ctx, "procesos/"+p.Nombre()+".json")
	if err != nil {
		slog.Warn("la copia pública no respondió; se verifica solo contra lo guardado", "proceso", p.Nombre(), "error", err)
		return nil, nil
	}
	var filas []struct {
		Secuencia int               `json:"secuencia"`
		Tipo      string            `json:"tipo"`
		Huellas   map[string]string `json:"huellas"`
	}
	if err := json.Unmarshal(b, &filas); err != nil {
		slog.Warn("la copia pública no se pudo leer", "proceso", p.Nombre(), "error", err)
		return nil, nil
	}
	for i := len(filas) - 1; i >= 0; i-- {
		if filas[i].Tipo == publicacion.TipoIncidente {
			continue
		}
		if filas[i].Secuencia != ultima {
			slog.Warn("la copia pública aún no tiene la última fila", "proceso", p.Nombre(), "publicada", filas[i].Secuencia, "base", ultima)
			return nil, nil
		}
		return filas[i].Huellas, nil
	}
	return nil, nil
}

// Resultado es la verificación de un elemento (resultados[] del contrato).
type Resultado struct {
	Elemento    proceso.Elemento `json:"elemento"`
	Guardada    string           `json:"guardada"`
	Publicada   *string          `json:"publicada"`
	Recalculada string           `json:"recalculada"`
	Coincide    bool             `json:"coincide"`
}

// Verificar recalcula las huellas del último cierre y las compara con las guardadas y con las
// publicadas; si alguna no coincide abre un incidente (FR-029, FR-071, FR-073). Durante una
// corrección solo se verifican los elementos no desbloqueados (RN-052). solicitante es quien
// pidió la verificación (o el usuario sistema).
func (s *Servicio) Verificar(ctx context.Context, procesoID, origen string, solicitante auditoria.Entrada) ([]Resultado, *string, error) {
	p, err := proceso.Obtener(ctx, s.Pool, procesoID)
	if err != nil {
		return nil, nil, err
	}
	comparaciones, err := proceso.Recalcular(ctx, s.Pool, procesoID)
	if err != nil {
		return nil, nil, err
	}
	publicadas, err := s.publicadas(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	var resultados []Resultado
	var alterados []proceso.Elemento
	for _, c := range comparaciones {
		if p.Estado == proceso.EnCorreccion {
			desbloqueado, err := desbloqueadoEnCorreccion(ctx, s.Pool, p, c.Elemento)
			if err != nil {
				return nil, nil, err
			}
			if desbloqueado {
				continue
			}
		}
		r := Resultado{Elemento: c.Elemento, Guardada: c.Guardada, Recalculada: c.Recalculada, Coincide: c.Coincide}
		if v, ok := publicadas[claveElemento[c.Elemento]]; ok {
			v := v
			r.Publicada = &v
			r.Coincide = r.Coincide && v == c.Recalculada
		}
		if !r.Coincide {
			alterados = append(alterados, c.Elemento)
		}
		resultados = append(resultados, r)
	}
	if len(alterados) == 0 || p.Estado == proceso.IntegridadComprometida {
		return resultados, nil, nil
	}
	id, err := s.AbrirIncidente(ctx, procesoID, origen, alterados, solicitante)
	return resultados, id, err
}

func desbloqueadoEnCorreccion(ctx context.Context, pool *pgxpool.Pool, p *proceso.Proceso, e proceso.Elemento) (bool, error) {
	var ok bool
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		var err error
		ok, err = proceso.PermisoCorreccion(ctx, tx, p, e)
		return err
	})
	return ok, err
}

// solicitadoPor describe quién pidió la verificación, para la auditoría.
func solicitadoPor(e auditoria.Entrada) string {
	if e.Usuario == "" {
		return auditoria.UsuarioSistema
	}
	return strings.TrimSpace(e.Usuario + " (" + e.Rol + ")")
}
