// Package casosdeuso contiene los casos de uso del registro de auditoría (anillo de casos de uso,
// ADR 0001): consultarlo y verificar su cadena de hashes.
package casosdeuso

import (
	"context"
	"time"

	"serums/backend/internal/auditoria"
)

// Filtro acota la consulta de la auditoría de un proceso.
type Filtro struct {
	ProcesoID      string
	Accion         string // vacío: todas
	Resultado      string // vacío: todos
	Usuario        string // vacío: todos; si no, parte del nombre de usuario, sin distinguir mayúsculas
	Pagina, Tamano int
}

// EntradaJSON es el esquema EntradaAuditoria del contrato.
type EntradaJSON struct {
	ID           int64          `json:"id"`
	OcurridoEn   time.Time      `json:"ocurrido_en"`
	Usuario      string         `json:"usuario"`
	Rol          string         `json:"rol"`
	IP           string         `json:"ip,omitempty"`
	Accion       string         `json:"accion"`
	ElementoTipo string         `json:"elemento_tipo"`
	ElementoID   string         `json:"elemento_id"`
	Resultado    string         `json:"resultado"`
	Detalle      map[string]any `json:"detalle,omitempty"`
	Hash         string         `json:"hash"`
}

// Repositorio lee el registro de auditoría.
type Repositorio interface {
	// Consultar devuelve una página de las entradas del proceso, la más reciente primero, y el total.
	Consultar(ctx context.Context, f Filtro) ([]EntradaJSON, int, error)
	// Recorrer entrega a fn cada entrada en orden de inserción; se detiene si fn devuelve false.
	Recorrer(ctx context.Context, fn func(auditoria.Registro) bool) error
	// Acciones devuelve las acciones distintas registradas para el proceso, en orden alfabético.
	Acciones(ctx context.Context, procesoID string) ([]string, error)
}

// Servicio reúne los casos de uso de la auditoría.
type Servicio struct {
	Repo Repositorio
}

// Consultar devuelve una página de la auditoría del proceso (FR-064).
func (s *Servicio) Consultar(ctx context.Context, f Filtro) ([]EntradaJSON, int, error) {
	return s.Repo.Consultar(ctx, f)
}

// Acciones devuelve las acciones del proceso para la lista desplegable del filtro (002), nunca nil.
func (s *Servicio) Acciones(ctx context.Context, procesoID string) ([]string, error) {
	as, err := s.Repo.Acciones(ctx, procesoID)
	if err == nil && as == nil {
		as = []string{}
	}
	return as, err
}

// VerificarCadena recorre todo el registro y devuelve el id de la primera entrada rota (R-10).
func (s *Servicio) VerificarCadena(ctx context.Context) (int64, bool, error) {
	var v auditoria.Verificador
	var rota int64
	err := s.Repo.Recorrer(ctx, func(r auditoria.Registro) bool {
		if !v.Siguiente(r) {
			rota = r.ID
			return false
		}
		return true
	})
	if err != nil {
		return 0, false, err
	}
	return rota, rota == 0, nil
}
