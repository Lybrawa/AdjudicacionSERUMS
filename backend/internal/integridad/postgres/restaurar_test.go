package postgres_test

import (
	"context"
	"errors"
	integridadpg "serums/backend/internal/integridad/postgres"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

// adjudicacionesHechas simula la funcionalidad 005 con adjudicaciones ya hechas.
type adjudicacionesHechas struct{}

func (adjudicacionesHechas) HayAdjudicaciones(context.Context, string) (bool, error) {
	return true, nil
}
func (adjudicacionesHechas) DependientesDe(_ context.Context, _ string, registros []proceso.Cambio) ([]string, error) {
	var out []string
	for _, r := range registros {
		out = append(out, "ADJ-"+r.Clave)
	}
	return out, nil
}

// T113, RN-047, FR-077: con adjudicaciones no se restaura; el informe lista lo que depende.
func TestRestaurarConAdjudicaciones(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()
	id := testutil.ProcesoCompleto(t, b.API)
	ea := auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional"}
	if _, _, err := procesopg.NuevoServicio(b.API, testutil.Cifrador(t)).MarcarListo(ctx, id, testutil.VersionProceso(t, b.API, id), ea); err != nil {
		t.Fatal(err)
	}
	b.EjecutarSQL(t, `UPDATE postulante_habilitado SET nota = 19 WHERE numero_documento = '90000001'`)

	s := integridadpg.NuevoServicio(b.API, testutil.Cifrador(t), nil, nil, adjudicacionesHechas{})
	_, incidente, err := s.Verificar(ctx, id, integridad.OrigenManual, testutil.EntradaSistema())
	if err != nil || incidente == nil {
		t.Fatalf("verificar: %v", err)
	}
	inc, err := integridadpg.Obtener(ctx, b.API, *incidente)
	if err != nil {
		t.Fatal(err)
	}
	if !inc.HayAdjudicaciones || len(inc.InformeImpacto.AdjudicacionesAfectadas) != 1 ||
		inc.InformeImpacto.AdjudicacionesAfectadas[0] != "ADJ-90000001|MEDICINA" {
		t.Fatalf("informe de impacto: %+v", inc.InformeImpacto)
	}

	_, err = s.Restaurar(ctx, *incidente, auditoria.Entrada{Usuario: "aprobador1", Rol: "aprobador_digep"})
	var r *proceso.Rechazo
	if !errors.As(err, &r) || r.Codigo != "HAY_ADJUDICACIONES" || r.Tipo != proceso.TipoConflicto {
		t.Fatalf("restaurar con adjudicaciones: %v", err)
	}
	if inc, _ = integridadpg.Obtener(ctx, b.API, *incidente); inc.Estado != "ESPERANDO_RESOLUCION" {
		t.Fatalf("el incidente queda esperando una resolución: %s", inc.Estado)
	}
	var estado string
	_ = b.API.QueryRow(ctx, `SELECT estado FROM proceso WHERE id = $1`, id).Scan(&estado)
	if estado != proceso.IntegridadComprometida {
		t.Fatalf("el proceso sigue bloqueado hasta la resolución: %s", estado)
	}
}
