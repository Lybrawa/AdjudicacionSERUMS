package integration

import (
	"context"
	"net/http"
	"testing"

	"serums/backend/internal/integridad"
	"serums/backend/tests/testutil"
)

// T112, FR-080: si se altera la configuración de un proceso cerrado (una regla y un hito), la
// restauración crea una versión nueva de origen RESTAURACION con las reglas y el cronograma del
// snapshot, y la verificación vuelve a coincidir.
func TestHistoria8RestauracionDeLaConfiguracion(t *testing.T) {
	a := nuevaAPI(t)
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := a.cerrado()
	regla := func() string {
		var v string
		if err := a.base.Duenio.QueryRow(context.Background(), `SELECT r.valor::text FROM regla_proceso r
			JOIN configuracion_version v ON v.id = r.configuracion_version_id
			WHERE v.proceso_id = $1 AND r.clave = 'tiempo_turno_segundos' ORDER BY v.numero DESC LIMIT 1`, id).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	original := regla()
	a.base.EjecutarSQL(t, `UPDATE regla_proceso SET valor = '99' WHERE clave = 'tiempo_turno_segundos'`,
		`UPDATE hito_cronograma SET fin = fin + interval '1 day'`)

	ver := a.servicioIntegridad()
	_, incidente, err := ver.Verificar(context.Background(), id, integridad.OrigenManual, testutil.EntradaSistema())
	if err != nil || incidente == nil {
		t.Fatalf("la alteración se detecta: %v", err)
	}
	code, m, cuerpo := a.pedir(http.MethodPost, "/incidentes/"+*incidente+"/restaurar", nil, aprobador)
	if code != http.StatusOK || m["fuente_restauracion"] != "SNAPSHOT" {
		t.Fatalf("restaurar la configuración: %d %s", code, cuerpo)
	}
	if v := regla(); v != original {
		t.Fatalf("la regla vuelve a su valor: %s, esperaba %s", v, original)
	}
	if n := a.contar(`SELECT count(*) FROM configuracion_version WHERE proceso_id = $1 AND origen = 'RESTAURACION'
		AND creado_por = 'sistema'`, id); n != 1 {
		t.Fatalf("una versión de restauración: %d", n)
	}
	if _, inc, err := ver.Verificar(context.Background(), id, integridad.OrigenManual, testutil.EntradaSistema()); err != nil || inc != nil {
		t.Fatalf("tras restaurar, la verificación coincide: %v %v", err, inc)
	}
}
