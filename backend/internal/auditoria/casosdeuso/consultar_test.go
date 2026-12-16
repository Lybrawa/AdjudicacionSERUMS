package casosdeuso

import (
	"context"
	"errors"
	"testing"
	"time"

	"serums/backend/internal/auditoria"
)

// Los casos de uso se prueban con un repositorio en memoria (ADR 0001).
type repoMemoria struct {
	regs   []auditoria.Registro
	filtro Filtro
	falla  error
}

func (r *repoMemoria) Consultar(_ context.Context, f Filtro) ([]EntradaJSON, int, error) {
	r.filtro = f
	return []EntradaJSON{{ID: 1}}, 1, r.falla
}

func (r *repoMemoria) Acciones(_ context.Context, _ string) ([]string, error) { return nil, nil }

func (r *repoMemoria) Recorrer(_ context.Context, fn func(auditoria.Registro) bool) error {
	if r.falla != nil {
		return r.falla
	}
	for _, reg := range r.regs {
		if !fn(reg) {
			break
		}
	}
	return nil
}

func cadena(n int) []auditoria.Registro {
	var regs []auditoria.Registro
	anterior := auditoria.HashInicial
	for i := range n {
		e := auditoria.Preparar(auditoria.Entrada{Usuario: "u", Accion: "A", Detalle: map[string]any{"n": i}},
			time.Date(2026, 12, 1, 0, i, 0, 0, time.UTC))
		h := auditoria.CalcularHash(anterior, e)
		regs = append(regs, auditoria.Registro{ID: int64(i + 1), Entrada: e, HashAnterior: anterior, Hash: h})
		anterior = h
	}
	return regs
}

// FR-064
func TestConsultarPasaElFiltro(t *testing.T) {
	repo := &repoMemoria{}
	s := &Servicio{Repo: repo}
	f := Filtro{ProcesoID: "p", Accion: "A", Pagina: 2, Tamano: 10}
	if e, total, err := s.Consultar(context.Background(), f); err != nil || total != 1 || len(e) != 1 || repo.filtro != f {
		t.Fatal(e, total, err, repo.filtro)
	}
}

// R-10
func TestVerificarCadena(t *testing.T) {
	ctx := context.Background()
	repo := &repoMemoria{regs: cadena(4)}
	s := &Servicio{Repo: repo}
	if id, ok, err := s.VerificarCadena(ctx); !ok || id != 0 || err != nil {
		t.Fatal(id, ok, err)
	}
	repo.regs[2].Entrada.Usuario = "intruso"
	if id, ok, err := s.VerificarCadena(ctx); ok || id != 3 || err != nil {
		t.Fatal(id, ok, err)
	}
	repo.falla = errors.New("base caída")
	if _, ok, err := s.VerificarCadena(ctx); ok || !errors.Is(err, repo.falla) {
		t.Fatal(ok, err)
	}
}
