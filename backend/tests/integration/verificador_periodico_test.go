package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/tests/testutil"
)

// T114, SC-016: con un intervalo de 1 s el verificador detecta la alteración sin ningún paso de no
// retorno.
func TestHistoria8VerificadorPeriodicoDetecta(t *testing.T) {
	a := nuevaAPI(t)
	id := a.cerrado()
	a.alterarNota(id)
	s := a.servicioIntegridad()

	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := s.TareaPeriodica(ctx); err != nil {
			t.Fatal(err)
		}
		if a.contar(`SELECT count(*) FROM incidente WHERE proceso_id = $1 AND origen = 'PERIODICA'`, id) == 1 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("el verificador periódico no detectó la alteración")
		case <-ticker.C:
		}
	}
}

// Con dos instancias solo verifica la que obtiene el bloqueo consultivo.
func TestHistoria8VerificadorUnaSolaInstancia(t *testing.T) {
	a := nuevaAPI(t)
	a.cerrado()
	ctx := context.Background()
	otra, err := pgx.Connect(ctx, a.base.URLAPI)
	if err != nil {
		t.Fatal(err)
	}
	defer otra.Close(ctx)
	var tomado bool
	if err := otra.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, int64(0x5345_5255_4d53_0002)).Scan(&tomado); err != nil || !tomado {
		t.Fatalf("la otra instancia toma el bloqueo: %v", err)
	}
	n, obtenido, err := a.servicioIntegridad().VerificarTodos(ctx)
	if err != nil || obtenido || n != 0 {
		t.Fatalf("sin el bloqueo no se verifica: %d %v %v", n, obtenido, err)
	}
	_, _ = otra.Exec(ctx, `SELECT pg_advisory_unlock_all()`)
	n, obtenido, err = a.servicioIntegridad().VerificarTodos(ctx)
	if err != nil || !obtenido || n != 1 {
		t.Fatalf("con el bloqueo verifica: %d %v %v", n, obtenido, err)
	}
}

// Si la copia pública no responde, es una advertencia técnica, no un incidente.
func TestHistoria8CopiaPublicaSinRespuesta(t *testing.T) {
	a := nuevaAPI(t)
	id := a.cerrado()
	a.publico.SinLeer = true
	if _, _, err := a.servicioIntegridad().VerificarTodos(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := a.contar(`SELECT count(*) FROM incidente WHERE proceso_id = $1`, id); n != 0 {
		t.Fatal("una copia pública caída no abre un incidente")
	}
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	_, v, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, auditor)
	for _, r := range v["resultados"].([]any) {
		if r.(map[string]any)["publicada"] != nil {
			t.Fatalf("publicada es null si la copia no respondió: %v", r)
		}
	}
}

// T173, RN-052: durante una corrección solo se verifican los elementos no desbloqueados.
func TestHistoria8VerificacionDuranteCorreccion(t *testing.T) {
	a := nuevaAPI(t)
	id := a.cerrado()
	original := procesopg.PermisoCorreccion
	procesopg.PermisoCorreccion = func(_ context.Context, _ pgx.Tx, _ *proceso.Proceso, e proceso.Elemento) (bool, error) {
		return e == proceso.ElementoPadron, nil
	}
	t.Cleanup(func() { procesopg.PermisoCorreccion = original })
	a.base.EjecutarSQL(t, `UPDATE proceso SET estado = 'EN_CORRECCION' WHERE id = '`+id+`'`)

	// El padrón está desbloqueado: su cambio no es una alteración.
	a.alterarNota(id)
	resultados, incidente, err := a.servicioIntegridad().Verificar(context.Background(), id, integridad.OrigenPeriodica, testutil.EntradaSistema())
	if err != nil || incidente != nil || len(resultados) != 2 {
		t.Fatalf("con el padrón desbloqueado: %v %v %v", resultados, incidente, err)
	}
	// La oferta no está desbloqueada: alterarla abre un incidente.
	a.base.EjecutarSQL(t, `UPDATE plaza SET cantidad = cantidad + 1 WHERE oferta_version_id =
		(SELECT id FROM oferta_version WHERE proceso_id = '`+id+`' AND estado = 'APROBADA')`)
	_, incidente, err = a.servicioIntegridad().Verificar(context.Background(), id, integridad.OrigenPeriodica, testutil.EntradaSistema())
	if err != nil || incidente == nil {
		t.Fatalf("la oferta congelada alterada debe abrir un incidente: %v", err)
	}
	if n := a.contar(`SELECT count(*) FROM incidente WHERE id = $1 AND elementos = '{OFERTA}'`, *incidente); n != 1 {
		t.Fatal("el incidente nombra solo la oferta")
	}
}
