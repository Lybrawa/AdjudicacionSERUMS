package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"serums/backend/internal/httpapi"
	"serums/backend/tests/testutil"
)

// RN-054: cada entrada registra usuario, rol, fecha y hora, origen, acción, elemento y resultado; se
// registran los cambios, los intentos rechazados y las descargas, y las consultas no.
func TestAuditoriaRegistraCambiosRechazosYDescargasPeroNoConsultas(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")

	// Cambio.
	code, p, cuerpo := a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": 2027, "periodo": "I"}, admin)
	if code != http.StatusCreated {
		t.Fatalf("crear proceso: %d %s", code, cuerpo)
	}
	id := p["id"].(string)
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'PROCESO_CREAR' AND resultado = 'PERMITIDO'
		AND usuario = 'admin1' AND elemento_tipo = 'proceso' AND elemento_id = $1`, id); n != 1 {
		t.Fatalf("el cambio debe quedar auditado con su elemento: %d", n)
	}

	// Intento rechazado: el Auditor no puede crear procesos.
	if code, _, _ := a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": 2028, "periodo": "I"}, auditor); code != http.StatusForbidden {
		t.Fatalf("el Auditor no crea procesos: %d", code)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE usuario = 'auditor1' AND resultado = 'RECHAZADO'`); n != 1 {
		t.Fatalf("el intento rechazado debe quedar auditado: %d", n)
	}

	// Descarga.
	conf := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	code, carga, cuerpo := a.subirOferta(conf, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin)
	if code != http.StatusCreated {
		t.Fatalf("subir oferta: %d %s", code, cuerpo)
	}
	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+"/cargas/"+carga["carga_id"].(string)+"/archivo", nil)
	auditor.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("descargar: %d %s", rec.Code, rec.Body.String())
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'ARCHIVO_DESCARGAR' AND usuario = 'auditor1'
		AND resultado = 'PERMITIDO'`); n != 1 {
		t.Fatalf("la descarga debe quedar auditada: %d", n)
	}

	// Consultas: no añaden entradas.
	antes := a.contar(`SELECT count(*) FROM auditoria`)
	for _, ruta := range []string{"/procesos", "/procesos/" + id, "/procesos/" + conf + "/oferta", "/procesos/" + conf + "/cargas"} {
		if code, _, cuerpo := a.pedir(http.MethodGet, ruta, nil, auditor); code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", ruta, code, cuerpo)
		}
	}
	if despues := a.contar(`SELECT count(*) FROM auditoria`); despues != antes {
		t.Fatalf("las consultas no se auditan: %d entradas nuevas", despues-antes)
	}

	// Toda entrada tiene usuario, rol, fecha y hora, origen, acción, elemento y resultado.
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE usuario = '' OR rol = '' OR ocurrido_en IS NULL OR ip = ''
		OR accion = '' OR elemento_tipo = '' OR resultado = ''`); n != 0 {
		var accion, usuario, ip, tipo string
		_ = a.base.API.QueryRow(context.Background(), `SELECT accion, usuario, ip, elemento_tipo FROM auditoria WHERE usuario = '' OR rol = ''
			OR ip = '' OR accion = '' OR elemento_tipo = '' LIMIT 1`).Scan(&accion, &usuario, &ip, &tipo)
		t.Fatalf("hay %d entradas con campos vacíos; p. ej. accion=%q usuario=%q ip=%q elemento=%q", n, accion, usuario, ip, tipo)
	}
}
