package casosdeuso

import (
	"context"
	"testing"

	"serums/backend/internal/merito"
)

type almacenFalso struct {
	ultimaFase merito.Fase
}

func (a *almacenFalso) Calcular(_ context.Context, id string, fase merito.Fase, actor string) (CalculoResumen, error) {
	a.ultimaFase = fase
	return CalculoResumen{ProcesoID: id, Fase: fase, Estado: "BORRADOR", CalculadoPor: actor}, nil
}
func (a *almacenFalso) ObtenerCalculo(_ context.Context, id string, fase merito.Fase, _ string, _ bool) (DetalleCalculo, error) {
	a.ultimaFase = fase
	return DetalleCalculo{Calculo: CalculoResumen{ProcesoID: id, Fase: fase}}, nil
}
func (a *almacenFalso) Sortear(_ context.Context, _ string, fase merito.Fase, prof, grp, semilla, actor string) (merito.ActaSorteo, error) {
	a.ultimaFase = fase
	return merito.ActaSorteo{Profesion: prof, GrupoClave: grp, SemillaPublica: semilla, EjecutadoPor: actor}, nil
}
func (a *almacenFalso) VerificarActa(_ context.Context, id string, _ bool) (merito.VerificacionSorteo, error) {
	return merito.VerificacionSorteo{ActaID: id, Valido: true}, nil
}
func (a *almacenFalso) AprobarMerito(_ context.Context, id string, fase merito.Fase, res, actor string) (CalculoResumen, error) {
	return CalculoResumen{ProcesoID: id, Fase: fase, Estado: "APROBADO", ResolucionAprobacion: res, AprobadoPor: actor}, nil
}
func (a *almacenFalso) PublicarMerito(_ context.Context, id string, fase merito.Fase, actor string) (CalculoResumen, error) {
	return CalculoResumen{ProcesoID: id, Fase: fase, Estado: "PUBLICADO", PublicadoPor: actor}, nil
}
func (a *almacenFalso) ObtenerPrograma(_ context.Context, id string, fase merito.Fase, _ bool) (ProgramaVista, error) {
	return ProgramaVista{ProcesoID: id, Fase: fase, Estado: "BORRADOR"}, nil
}
func (a *almacenFalso) GuardarSalas(_ context.Context, id string, fase merito.Fase, salas []merito.SalaEntrada, actor string) (ProgramaVista, error) {
	return ProgramaVista{ProcesoID: id, Fase: fase, Estado: "BORRADOR", ProgramadoPor: actor, Salas: salas}, nil
}
func (a *almacenFalso) AprobarSalas(_ context.Context, id string, fase merito.Fase, res, actor string) (ProgramaVista, error) {
	return ProgramaVista{ProcesoID: id, Fase: fase, Estado: "APROBADO", ResolucionAprobacion: res, AprobadoPor: actor}, nil
}
func (a *almacenFalso) PublicarSalas(_ context.Context, id string, fase merito.Fase, actor string) (ProgramaVista, error) {
	return ProgramaVista{ProcesoID: id, Fase: fase, Estado: "PUBLICADO", PublicadoPor: actor}, nil
}
func (a *almacenFalso) ListarConductores(_ context.Context) ([]ConductorHabilitado, error) {
	return []ConductorHabilitado{{Usuario: "conductor1", Nombre: "Conductor 1"}}, nil
}
func (a *almacenFalso) ObtenerMiMerito(_ context.Context, _ string, _ merito.Fase, _ string) (MiMerito, error) {
	return MiMerito{Condicion: "APTO", Puesto: 1}, nil
}
func (a *almacenFalso) ObtenerPublicacionPublica(_ context.Context, _ string, fase merito.Fase, _ string) (PublicacionPublica, error) {
	return PublicacionPublica{Fase: fase}, nil
}

func TestServicioValidacionesYDelegacion(t *testing.T) {
	ctx := context.Background()
	alm := &almacenFalso{}
	s := Servicio{Almacen: alm}
	uid := "11111111-1111-1111-1111-111111111111"

	// Validaciones de UUID y fase
	if _, err := s.Calcular(ctx, "mal-uuid", merito.FaseRemunerada, "admin1"); err == nil {
		t.Fatal("esperaba error por UUID inválido")
	}
	if _, err := s.Calcular(ctx, uid, "OTRA", "admin1"); err == nil {
		t.Fatal("esperaba error por fase inválida")
	}
	// Fase vacía normaliza a REMUNERADA
	c, err := s.Calcular(ctx, uid, "", "admin1")
	if err != nil || c.Fase != merito.FaseRemunerada {
		t.Fatalf("cálculo esperado REMUNERADA: %+v err=%v", c, err)
	}
	if _, err := s.ObtenerCalculo(ctx, uid, "remunerada", "medicina", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ObtenerCalculo(ctx, "bad", "", "", false); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerCalculo(ctx, uid, "NOPE", "", false); err == nil {
		t.Fatal("esperaba error")
	}

	// Sorteo
	if _, err := s.Sortear(ctx, "bad", "", "MEDICINA", "G1", "SEMILLA", "admin1"); err == nil {
		t.Fatal("esperaba error UUID")
	}
	if _, err := s.Sortear(ctx, uid, "BAD", "MEDICINA", "G1", "SEMILLA", "admin1"); err == nil {
		t.Fatal("esperaba error fase")
	}
	if _, err := s.Sortear(ctx, uid, "", "", "G1", "SEMILLA", "admin1"); err == nil {
		t.Fatal("esperaba error profesión vacía")
	}
	if _, err := s.Sortear(ctx, uid, "", "MEDICINA", "G1", "ab", "admin1"); err == nil {
		t.Fatal("esperaba error semilla corta")
	}
	if _, err := s.Sortear(ctx, uid, "", "medicina", "G1", "SEMILLA-1", "admin1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerificarActa(ctx, "bad", false); err == nil {
		t.Fatal("esperaba error acta inválida")
	}
	if v, err := s.VerificarActa(ctx, uid, true); err != nil || !v.Valido {
		t.Fatalf("verificar acta falló: %+v %v", v, err)
	}

	// Aprobar y publicar mérito
	if _, err := s.AprobarMerito(ctx, "bad", "", "RD-001", "aprob1"); err == nil {
		t.Fatal("esperaba error UUID")
	}
	if _, err := s.AprobarMerito(ctx, uid, "BAD", "RD-001", "aprob1"); err == nil {
		t.Fatal("esperaba error fase")
	}
	if _, err := s.AprobarMerito(ctx, uid, "", "R", "aprob1"); err == nil {
		t.Fatal("esperaba error resolución corta")
	}
	if _, err := s.AprobarMerito(ctx, uid, "", "RD-001", "aprob1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PublicarMerito(ctx, "bad", "", "comite1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.PublicarMerito(ctx, uid, "BAD", "comite1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.PublicarMerito(ctx, uid, "", "comite1"); err != nil {
		t.Fatal(err)
	}

	// Salas
	if _, err := s.ObtenerPrograma(ctx, "bad", "", false); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerPrograma(ctx, uid, "BAD", false); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerPrograma(ctx, uid, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GuardarSalas(ctx, "bad", "", nil, "admin1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.GuardarSalas(ctx, uid, "BAD", nil, "admin1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.GuardarSalas(ctx, uid, "", nil, "admin1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AprobarSalas(ctx, "bad", "", "RD-002", "aprob1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.AprobarSalas(ctx, uid, "BAD", "RD-002", "aprob1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.AprobarSalas(ctx, uid, "", "R", "aprob1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.AprobarSalas(ctx, uid, "", "RD-002", "aprob1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PublicarSalas(ctx, "bad", "", "comite1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.PublicarSalas(ctx, uid, "BAD", "comite1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.PublicarSalas(ctx, uid, "", "comite1"); err != nil {
		t.Fatal(err)
	}
	if conds, err := s.ListarConductores(ctx); err != nil || len(conds) != 1 {
		t.Fatalf("conductores: %+v %v", conds, err)
	}

	// Consultas postulante y público
	if _, err := s.ObtenerMiMerito(ctx, "bad", "", "postulante1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerMiMerito(ctx, uid, "BAD", "postulante1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerMiMerito(ctx, uid, "", "postulante1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ObtenerPublicacionPublica(ctx, "bad", "", ""); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerPublicacionPublica(ctx, uid, "BAD", ""); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerPublicacionPublica(ctx, uid, "", "MEDICINA"); err != nil {
		t.Fatal(err)
	}
}
