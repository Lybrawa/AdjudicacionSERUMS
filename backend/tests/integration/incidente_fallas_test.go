package integration

import (
	"context"
	"fmt"
	integridadpg "serums/backend/internal/integridad/postgres"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

// FR-073, RN-045: abrir el incidente es una sola transacción. Si falla cualquiera de sus consultas,
// el proceso sigue como estaba, sin incidente, avisos ni fila de publicación a medias; la prueba
// falla cada consulta una por una hasta que la apertura termina.
func TestAbrirIncidenteSinNadaAMedias(t *testing.T) {
	a := nuevaAPI(t)
	id := a.cerrado()
	a.alterarNota(id)
	pool, fallas := a.base.PoolConFallas(t)
	ver := integridadpg.NuevoServicio(pool, testutil.Cifrador(t), testutil.Firmante(t), a.publico, nil)
	estado := func() string {
		var e string
		var incidentes, avisos, filas int
		if err := a.base.Duenio.QueryRow(context.Background(), `SELECT p.estado,
			(SELECT count(*) FROM incidente WHERE proceso_id = p.id), (SELECT count(*) FROM aviso),
			(SELECT count(*) FROM publicacion WHERE proceso_id = p.id)
			FROM proceso p WHERE p.id = $1`, id).Scan(&e, &incidentes, &avisos, &filas); err != nil {
			t.Fatal(err)
		}
		return e + "|" + string(rune('0'+incidentes)) + "|" + string(rune('0'+avisos)) + "|" + string(rune('0'+filas))
	}
	antes := estado()
	var incidente *string
	n := testutil.RecorrerFallas(t, fallas, func() error {
		_, inc, err := ver.Verificar(context.Background(), id, integridad.OrigenManual,
			auditoria.Entrada{Usuario: "auditor1", Rol: "auditor"})
		incidente = inc
		return err
	}, func() {
		if e := estado(); e != antes {
			t.Fatalf("una falla dejó cambios a medias: %s → %s", antes, e)
		}
	})
	if incidente == nil || estado() == antes {
		t.Fatalf("sin fallas se abre el incidente (%d consultas)", n)
	}
	t.Logf("verificación con incidente: %d consultas, cada una probada con falla", n)
}

// RN-047, FR-077: rechazos del ciclo del incidente sin efectos: resolver sin número o antes de
// restaurar, restaurar un incidente que no existe, marcar un aviso ajeno o ya leído.
func TestIncidenteRechazos(t *testing.T) {
	a := nuevaAPI(t)
	id := a.cerrado()
	a.alterarNota(id)
	ver := a.servicioIntegridad()
	ctx := context.Background()
	_, inc, err := ver.Verificar(ctx, id, integridad.OrigenManual, testutil.EntradaSistema())
	if err != nil || inc == nil {
		t.Fatalf("verificar: %v", err)
	}
	codigo := func(err error) string {
		if r, ok := proceso.ComoRechazo(err); ok {
			return r.Codigo
		}
		return fmt.Sprint(err)
	}
	e := auditoria.Entrada{Usuario: "aprobador1", Rol: "aprobador"}
	if _, err := ver.Resolver(ctx, *inc, "R", "Se restauró", e); codigo(err) != "DATOS_INVALIDOS" {
		t.Errorf("número corto: %v", err)
	}
	if _, err := ver.Resolver(ctx, *inc, "RD 050-2026", "Se restauró", e); codigo(err) != "INCIDENTE_NO_RESOLUBLE" {
		t.Errorf("resolver antes de restaurar: %v", err)
	}
	for _, otro := range []string{"no-es-uuid", "00000000-0000-4000-8000-000000000000"} {
		if _, err := ver.Restaurar(ctx, otro, e); codigo(err) != "NO_ENCONTRADO" {
			t.Errorf("restaurar %s: %v", otro, err)
		}
	}
	var aviso, rol string
	if err := a.base.Duenio.QueryRow(ctx, `SELECT id, rol_destino FROM aviso WHERE incidente_id = $1 LIMIT 1`, *inc).Scan(&aviso, &rol); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // leerlo dos veces no es un error
		if err := integridadpg.MarcarLeido(ctx, a.base.API, aviso, "usuario1", []string{rol}); err != nil {
			t.Fatalf("leer aviso (%d): %v", i+1, err)
		}
	}
	if err := integridadpg.MarcarLeido(ctx, a.base.API, aviso, "usuario1", []string{"rol_ajeno"}); codigo(err) != "NO_ENCONTRADO" {
		t.Errorf("aviso de otro rol: %v", err)
	}
	// Con el proceso ya comprometido, ningún paso de no retorno se abre.
	if err := ver.VerificarAntesDe(ctx, id, integridad.PasoAbrirInscripcion); codigo(err) != "INTEGRIDAD_COMPROMETIDA" {
		t.Errorf("paso con el proceso comprometido: %v", err)
	}
}
