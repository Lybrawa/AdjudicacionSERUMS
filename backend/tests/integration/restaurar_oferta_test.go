package integration

import (
	"context"
	"net/http"
	"testing"

	"serums/backend/internal/integridad"
	"serums/backend/tests/testutil"
)

// T112, FR-080: una cantidad de plazas alterada en un proceso cerrado se restaura desde el snapshot
// y, si el snapshot también se alteró, desde el archivo original de la carga aprobada.
func TestHistoria8RestauracionDeLaOferta(t *testing.T) {
	for _, caso := range []struct {
		nombre, fuente string
		danarSnapshot  bool
	}{{"desde el snapshot", "SNAPSHOT", false}, {"desde el archivo original", "ARCHIVO_ORIGINAL", true}} {
		t.Run(caso.nombre, func(t *testing.T) {
			a := nuevaAPI(t)
			aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
			id := a.cerrado()
			total := func() int {
				return a.contar(`SELECT coalesce(sum(p.cantidad), 0) FROM plaza p JOIN oferta_version v ON v.id = p.oferta_version_id
					WHERE v.proceso_id = $1 AND v.estado = 'APROBADA'`, id)
			}
			original := total()
			a.base.EjecutarSQL(t, `ALTER TABLE plaza DISABLE TRIGGER USER`,
				`UPDATE plaza SET cantidad = cantidad + 7 WHERE oferta_version_id IN
					(SELECT id FROM oferta_version WHERE proceso_id = '`+id+`' AND estado = 'APROBADA')`, `ALTER TABLE plaza ENABLE TRIGGER USER`)
			if caso.danarSnapshot {
				a.base.EjecutarSQL(t, `ALTER TABLE huella DISABLE TRIGGER huella_inmutable;
					UPDATE huella SET snapshot = '\x00' WHERE proceso_id = '`+id+`' AND elemento = 'OFERTA';
					ALTER TABLE huella ENABLE TRIGGER huella_inmutable`)
			}
			ver := a.servicioIntegridad()
			_, incidente, err := ver.Verificar(context.Background(), id, integridad.OrigenManual, testutil.EntradaSistema())
			if err != nil || incidente == nil {
				t.Fatalf("la alteración se detecta: %v", err)
			}
			code, m, cuerpo := a.pedir(http.MethodPost, "/incidentes/"+*incidente+"/restaurar", nil, aprobador)
			if code != http.StatusOK || m["fuente_restauracion"] != caso.fuente {
				t.Fatalf("restaurar la oferta: %d %s", code, cuerpo)
			}
			if n := total(); n != original {
				t.Fatalf("la oferta vigente vuelve a %d plazas: %d", original, n)
			}
			if _, inc, err := ver.Verificar(context.Background(), id, integridad.OrigenManual, testutil.EntradaSistema()); err != nil || inc != nil {
				t.Fatalf("tras restaurar, la verificación coincide: %v %v", err, inc)
			}
		})
	}
}
