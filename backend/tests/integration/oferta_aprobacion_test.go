package integration

import (
	"net/http"
	"testing"

	"serums/backend/tests/testutil"
)

// Historia 4 (RN-009, RN-010, RN-056, RN-058, SC-006).
func TestHistoria4AprobarYDevolverOferta(t *testing.T) {
	a := nuevaAPI(t)
	testutil.Usuarios["admin-aprobador"] = testutil.UsuarioPrueba{Roles: []string{"administrador_funcional", "aprobador_digep"}}
	t.Cleanup(func() { delete(testutil.Usuarios, "admin-aprobador") })
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	doble := testutil.Sesion(t, a.base.API, "admin-aprobador")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	archivo := testutil.Leer(t, testutil.Testdata("oferta_tildes.csv"))
	ruta := func(v string) string { return "/procesos/" + id + "/oferta/versiones/" + v }

	// Escenario 2: el autor no aprueba, ni siquiera con el rol de Aprobador (RN-010, RN-056).
	_, r, _ := a.subirOferta(id, "oferta.csv", archivo, doble)
	v1 := r["version_id"].(string)
	for i := 0; i < 3; i++ {
		code, m, _ := a.pedir(http.MethodPost, ruta(v1)+"/aprobar", map[string]any{"resolucion": "RD 001-2026"}, doble)
		if code != http.StatusForbidden || m["codigo"] != "AUTOR_NO_PUEDE_APROBAR" {
			t.Fatalf("intento %d del autor: %d %v", i, code, m)
		}
	}
	code, m, _ := a.pedir(http.MethodPost, ruta(v1)+"/aprobar", map[string]any{"resolucion": "RD 001-2026"}, admin1)
	if code != http.StatusForbidden {
		t.Fatalf("un administrador sin el rol de Aprobador: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE resultado = 'RECHAZADO' AND detalle->>'codigo' = 'AUTOR_NO_PUEDE_APROBAR'`); n != 3 {
		t.Fatalf("cada intento del autor queda auditado: %d de 3", n)
	}

	// Escenario 3: devolver exige observaciones y queda visible para el autor.
	if code, _, _ := a.pedir(http.MethodPost, ruta(v1)+"/devolver", map[string]any{"observaciones": ""}, aprobador); code != http.StatusUnprocessableEntity {
		t.Fatalf("devolver sin observaciones: %d", code)
	}
	code, m, cuerpo := a.pedir(http.MethodPost, ruta(v1)+"/devolver", map[string]any{"observaciones": "Falta la oferta de EsSalud"}, aprobador)
	if code != http.StatusOK || m["estado"] != "DEVUELTA" {
		t.Fatalf("devolver: %d %s", code, cuerpo)
	}
	_, vig, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/oferta", nil, doble)
	if vig["estado"] != "DEVUELTA" || vig["observaciones"] != "Falta la oferta de EsSalud" {
		t.Fatalf("el autor ve las observaciones: %v", vig)
	}
	// RN-058: una oferta devuelta no se aprueba.
	if code, m, _ := a.pedir(http.MethodPost, ruta(v1)+"/aprobar", map[string]any{"resolucion": "RD 001-2026"}, aprobador); code != http.StatusConflict {
		t.Fatalf("aprobar una devuelta: %d %v", code, m)
	}

	// Una carga nueva reemplaza la devuelta; su carga queda NO_APROBADA con motivo.
	_, r, _ = a.subirOferta(id, "oferta.csv", archivo, admin1)
	v2 := r["version_id"].(string)
	if n := a.contar(`SELECT count(*) FROM carga c JOIN oferta_version v ON v.carga_id = c.id
		WHERE v.id = $1 AND c.estado = 'NO_APROBADA' AND c.motivo_estado LIKE '%reemplazada%'`, v1); n != 1 {
		t.Fatal("la carga de la versión reemplazada debe quedar NO_APROBADA con su motivo")
	}
	// Aprobar una versión REEMPLAZADA → 409.
	if code, m, _ := a.pedir(http.MethodPost, ruta(v1)+"/aprobar", map[string]any{"resolucion": "RD 001-2026"}, aprobador); code != http.StatusConflict || m["codigo"] != "VERSION_REEMPLAZADA" {
		t.Fatalf("aprobar una reemplazada: %d %v", code, m)
	}

	// Escenario 1: aprobar exige resolución (RN-009).
	if code, _, _ := a.pedir(http.MethodPost, ruta(v2)+"/aprobar", map[string]any{"resolucion": ""}, aprobador); code != http.StatusUnprocessableEntity {
		t.Fatalf("aprobar sin resolución: %d", code)
	}
	code, m, cuerpo = a.pedir(http.MethodPost, ruta(v2)+"/aprobar", map[string]any{"resolucion": "RD N.º 123-2026-DIGEP"}, aprobador)
	if code != http.StatusOK || m["estado"] != "APROBADA" || m["aprobado_por"] != "aprobador1" || m["resolucion"] != "RD N.º 123-2026-DIGEP" || m["aprobado_en"] == nil {
		t.Fatalf("aprobar: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM carga c JOIN oferta_version v ON v.carga_id = c.id WHERE v.id = $1 AND c.estado = 'APROBADA'`, v2); n != 1 {
		t.Fatal("la carga de la oferta aprobada pasa a APROBADA")
	}
	// Una aprobada no se vuelve a decidir.
	if code, _, _ := a.pedir(http.MethodPost, ruta(v2)+"/devolver", map[string]any{"observaciones": "Otra observación"}, aprobador); code != http.StatusConflict {
		t.Fatalf("devolver una aprobada: %d", code)
	}

	// Escenario 4: en preparación, una carga nueva sobre la aprobada crea otra versión; ambas en el historial.
	_, r, _ = a.subirOferta(id, "oferta.csv", archivo, admin1)
	if r["version_id"] == v2 {
		t.Fatal("la carga nueva debe crear otra versión")
	}
	_, _, cuerpo = a.pedir(http.MethodGet, "/procesos/"+id+"/oferta/versiones", nil, aprobador)
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE proceso_id = $1`, id); n != 3 {
		t.Fatalf("historial: %d versiones; %s", n, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE id = $1 AND estado = 'REEMPLAZADA' AND resolucion IS NOT NULL`, v2); n != 1 {
		t.Fatal("la aprobada anterior queda REEMPLAZADA y conserva su resolución")
	}
}
