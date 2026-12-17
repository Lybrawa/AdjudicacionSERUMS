package casosdeuso

import (
	"context"
	"testing"

	"serums/backend/internal/adjudicacion"
)

type almacenStub struct{}

func (almacenStub) ObtenerEstado(context.Context, string, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "ABIERTA"}, nil
}
func (almacenStub) EventosDesde(context.Context, string, int64) ([]adjudicacion.EventoBitacora, error) {
	return nil, nil
}
func (almacenStub) Abrir(context.Context, string, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "ABIERTA"}, nil
}
func (almacenStub) Pausar(context.Context, string, string, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "PAUSADA"}, nil
}
func (almacenStub) Reanudar(context.Context, string, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "ABIERTA"}, nil
}
func (almacenStub) Llamar(context.Context, string, string) (SnapshotSala, error) {
	return SnapshotSala{TurnoActual: 1}, nil
}
func (almacenStub) AmpliarTiempo(context.Context, string, int, string, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "ABIERTA"}, nil
}
func (almacenStub) DeclararAusente(context.Context, string, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "ABIERTA"}, nil
}
func (almacenStub) Adjudicar(context.Context, string, string, string, string, bool, string) (ConstanciaAdjudicacion, error) {
	return ConstanciaAdjudicacion{Estado: "VIGENTE"}, nil
}
func (almacenStub) Desistir(context.Context, string, string, bool, string) (SnapshotSala, error) {
	return SnapshotSala{Estado: "ABIERTA"}, nil
}
func (almacenStub) Cerrar(context.Context, string, string) (ActaSalaVista, error) {
	return ActaSalaVista{CadenaValida: true}, nil
}
func (almacenStub) ObtenerActa(context.Context, string) (ActaSalaVista, error) {
	return ActaSalaVista{CadenaValida: true}, nil
}
func (almacenStub) AnularAdjudicacion(context.Context, string, string, string, string) (ControlPosteriorResultado, error) {
	return ControlPosteriorResultado{EstadoAdjudicacion: "NULA"}, nil
}
func (almacenStub) RegistrarIncidencia(context.Context, string, string, string, string, string) (ControlPosteriorResultado, error) {
	return ControlPosteriorResultado{ProcesosInhabilitacion: 3}, nil
}

func TestServicioAdjudicacionValidaciones(t *testing.T) {
	ctx := context.Background()
	s := Servicio{Almacen: almacenStub{}}
	uid := "11111111-1111-1111-1111-111111111111"

	if _, err := s.ObtenerEstado(ctx, "bad", "u"); err == nil {
		t.Fatal("esperaba error UUID")
	}
	if _, err := s.ObtenerEstado(ctx, uid, "u"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EventosDesde(ctx, "bad", 0); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.EventosDesde(ctx, uid, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Abrir(ctx, "bad", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Abrir(ctx, uid, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pausar(ctx, "bad", "motivo largo", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Pausar(ctx, uid, "abc", "c1"); err == nil {
		t.Fatal("esperaba error motivo corto")
	}
	if _, err := s.Pausar(ctx, uid, "Corte eléctrico", "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reanudar(ctx, "bad", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Reanudar(ctx, uid, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Llamar(ctx, "bad", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Llamar(ctx, uid, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AmpliarTiempo(ctx, "bad", 30, "lector de pantalla", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.AmpliarTiempo(ctx, uid, 5, "lector de pantalla", "c1"); err == nil {
		t.Fatal("esperaba error segundos < 10")
	}
	if _, err := s.AmpliarTiempo(ctx, uid, 30, "abc", "c1"); err == nil {
		t.Fatal("esperaba error motivo corto")
	}
	if _, err := s.AmpliarTiempo(ctx, uid, 30, "Accesibilidad WCAG", "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeclararAusente(ctx, "bad", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.DeclararAusente(ctx, uid, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Adjudicar(ctx, "bad", uid, "k1", "p1", false, ""); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Adjudicar(ctx, uid, "bad", "k1", "p1", false, ""); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Adjudicar(ctx, uid, uid, "", "p1", false, ""); err == nil {
		t.Fatal("esperaba error idempotencia")
	}
	if _, err := s.Adjudicar(ctx, uid, uid, "k1", "reg1", true, "abc"); err == nil {
		t.Fatal("esperaba error motivo contingencia")
	}
	if _, err := s.Adjudicar(ctx, uid, uid, "k1", "p1", false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Desistir(ctx, "bad", "p1", false, ""); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Desistir(ctx, uid, "reg1", true, "no"); err == nil {
		t.Fatal("esperaba error motivo")
	}
	if _, err := s.Desistir(ctx, uid, "p1", false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Cerrar(ctx, "bad", "c1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.Cerrar(ctx, uid, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ObtenerActa(ctx, "bad"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.ObtenerActa(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AnularAdjudicacion(ctx, "bad", "RD-1", "Falsedad documental", "com1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.AnularAdjudicacion(ctx, uid, "R", "abc", "com1"); err == nil {
		t.Fatal("esperaba error datos")
	}
	if _, err := s.AnularAdjudicacion(ctx, uid, "RD-1", "Falsedad documental", "com1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RegistrarIncidencia(ctx, "bad", "ABANDONO", "OF-1", "No se presentó", "coord1"); err == nil {
		t.Fatal("esperaba error")
	}
	if _, err := s.RegistrarIncidencia(ctx, uid, "OTRA", "OF-1", "No se presentó", "coord1"); err == nil {
		t.Fatal("esperaba error tipo")
	}
	if _, err := s.RegistrarIncidencia(ctx, uid, "ABANDONO", "O", "no", "coord1"); err == nil {
		t.Fatal("esperaba error datos")
	}
	if _, err := s.RegistrarIncidencia(ctx, uid, "ABANDONO", "OF-1", "No se presentó al establecimiento", "coord1"); err != nil {
		t.Fatal(err)
	}
}
