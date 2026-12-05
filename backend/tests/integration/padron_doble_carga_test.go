package integration

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"serums/backend/internal/httpapi"
	"serums/backend/tests/testutil"
)

// subirPadron envía una copia del padrón con If-Match y, si se da, el SHA-256 declarado.
func (a *api) subirPadron(id, nombre string, contenido []byte, s testutil.SesionPrueba, sha string) (int, map[string]any, []byte) {
	a.t.Helper()
	campos := map[string]string{}
	if sha != "" {
		campos["sha256_declarado"] = sha
	}
	cuerpo, tipo := testutil.MultipartCampos(a.t, nombre, contenido, campos)
	req := httptest.NewRequest(http.MethodPost, httpapi.Prefijo+"/procesos/"+id+"/padron/cargas", bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", tipo)
	req.Header.Set("If-Match", strconv.Itoa(a.versionProceso(s, id)))
	s.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m, rec.Body.Bytes()
}

func estadoVersion(r map[string]any) string {
	v, _ := r["padron_version"].(map[string]any)
	if v == nil {
		return ""
	}
	return v["estado"].(string)
}

func idVersion(r map[string]any) string {
	return r["padron_version"].(map[string]any)["id"].(string)
}

// sinCargasHuerfanas comprueba que ninguna carga ACEPTADA quede fuera de una versión (R-18).
func (a *api) sinCargasHuerfanas() {
	a.t.Helper()
	n := a.contar(`SELECT count(*) FROM carga c WHERE c.tipo = 'PADRON' AND c.estado = 'ACEPTADA'
		AND NOT EXISTS (SELECT 1 FROM padron_version v WHERE v.carga_a_id = c.id OR v.carga_b_id = c.id)`)
	if n != 0 {
		a.t.Fatalf("hay %d cargas ACEPTADA sin versión", n)
	}
}

// Historia 3, escenarios 1–9 (RN-025 a RN-028, FR-022, R-18).
func TestHistoria3DobleCarga(t *testing.T) {
	dir, esp := testutil.Generados(t, 50, 0, 300, 25)
	a := nuevaAPI(t)
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	valido := testutil.Leer(t, filepath.Join(dir, "padron_valido.csv"))
	otroOrden := testutil.Leer(t, filepath.Join(dir, "padron_otro_orden.csv"))

	// Con errores: no cuenta como carga.
	code, r, cuerpo := a.subirPadron(id, "padron_errores.xlsx", testutil.Leer(t, filepath.Join(dir, "padron_errores.xlsx")), admin1, "")
	if code != http.StatusUnprocessableEntity || r["estado"] != "CON_ERRORES" || len(r["errores"].([]any)) != len(esp.ErroresPadron) {
		t.Fatalf("padrón con errores: %d %s", code, cuerpo)
	}
	// SHA-256 declarado incorrecto (FR-022).
	code, r, _ = a.subirPadron(id, "padron_valido.csv", valido, admin1, "0000000000000000000000000000000000000000000000000000000000000000")
	if code != http.StatusUnprocessableEntity || r["estado"] != "RECHAZADA" {
		t.Fatalf("hash declarado incorrecto: %d %v", code, r)
	}
	if e := r["errores"].([]any)[0].(map[string]any); e["codigo_motivo"] != "HASH_NO_COINCIDE" {
		t.Fatalf("hash declarado incorrecto: %v", e)
	}
	if n := a.contar("SELECT count(*) FROM padron_version"); n != 0 {
		t.Fatalf("ni la carga con errores ni la rechazada crean versión: %d", n)
	}

	// Primera carga (con el hash correcto declarado).
	code, r, cuerpo = a.subirPadron(id, "padron_valido.csv", valido, admin1, sha256Hex(valido))
	if code != http.StatusCreated || estadoVersion(r) != "ESPERANDO_SEGUNDA_CARGA" {
		t.Fatalf("primera carga: %d %s", code, cuerpo)
	}
	tot := r["totales"].(map[string]any)
	iguales(t, "padrón por profesión", mapaEnteros(tot["por_profesion"]), esp.Padron.PorProfesion)
	version := idVersion(r)

	// El mismo administrador no hace la segunda (RN-025).
	code, m, _ := a.subirPadron(id, "padron_otro_orden.csv", otroOrden, admin1, "")
	if code != http.StatusConflict || m["codigo"] != "MISMA_PERSONA_DOBLE_CARGA" {
		t.Fatalf("misma persona: %d %v", code, m)
	}

	// Otra persona con la copia en otro orden: coinciden (RN-026).
	code, r, cuerpo = a.subirPadron(id, "padron_otro_orden.csv", otroOrden, admin2, "")
	if code != http.StatusCreated || estadoVersion(r) != "PENDIENTE_APROBACION" || r["padron_version"].(map[string]any)["coinciden"] != true {
		t.Fatalf("segunda carga: %d %s", code, cuerpo)
	}

	// Con la versión pendiente no se aceptan cargas (RN-053).
	code, m, _ = a.subirPadron(id, "padron_valido.csv", valido, admin2, "")
	if code != http.StatusConflict || m["codigo"] != "PADRON_EN_REVISION" {
		t.Fatalf("padrón en revisión: %d %v", code, m)
	}
	n := a.contar(`SELECT count(*) FROM carga WHERE tipo = 'PADRON' AND estado = 'RECHAZADA'
		AND (motivo_estado LIKE 'MISMA_PERSONA_DOBLE_CARGA%' OR motivo_estado LIKE 'PADRON_EN_REVISION%')`)
	if n != 2 {
		t.Fatalf("los dos rechazos deben quedar en el registro de archivos: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE resultado = 'RECHAZADO'
		AND detalle->>'codigo' IN ('MISMA_PERSONA_DOBLE_CARGA', 'PADRON_EN_REVISION')`); n != 2 {
		t.Fatalf("los dos rechazos deben quedar en la auditoría: %d", n)
	}
	a.sinCargasHuerfanas()

	// RN-028: rechazar exige motivo. Que un autor no apruebe se prueba en TestHistoria3AutorNoAprueba.
	ruta := "/procesos/" + id + "/padron/versiones/" + version
	code, m, _ = a.pedir(http.MethodPost, ruta+"/rechazar", map[string]any{}, aprobador)
	if code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("rechazar sin motivo: %d %v", code, m)
	}
	code, m, cuerpo = a.pedir(http.MethodPost, ruta+"/aprobar", nil, aprobador)
	if code != http.StatusOK || m["estado"] != "APROBADO" {
		t.Fatalf("aprobar: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM carga WHERE tipo = 'PADRON' AND estado = 'APROBADA'`); n != 2 {
		t.Fatalf("ambas cargas pasan a APROBADA: %d", n)
	}
	_, vig, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/padron", nil, aprobador)
	if vig["id"] != version || vig["estado"] != "APROBADO" {
		t.Fatalf("padrón vigente: %v", vig)
	}

	// Un padrón nuevo aprobado deja el anterior REEMPLAZADO; uno rechazado deja ambas cargas NO_APROBADA.
	a.subirPadron(id, "padron_valido.csv", valido, admin1, "")
	_, r, _ = a.subirPadron(id, "padron_otro_orden.csv", otroOrden, admin2, "")
	segunda := idVersion(r)
	code, m, _ = a.pedir(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+segunda+"/rechazar", map[string]any{"motivo": "Revisión de prueba"}, aprobador)
	if code != http.StatusOK || m["estado"] != "NO_APROBADO" {
		t.Fatalf("rechazar: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM carga c JOIN padron_version v ON c.id IN (v.carga_a_id, v.carga_b_id)
		WHERE v.id = $1 AND c.estado = 'NO_APROBADA'`, segunda); n != 2 {
		t.Fatalf("ambas cargas del padrón rechazado quedan NO_APROBADA: %d", n)
	}
	a.subirPadron(id, "padron_valido.csv", valido, admin1, "")
	_, r, _ = a.subirPadron(id, "padron_otro_orden.csv", otroOrden, admin2, "")
	tercera := idVersion(r)
	if code, _, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+tercera+"/aprobar", nil, aprobador); code != http.StatusOK {
		t.Fatalf("aprobar la tercera: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM padron_version WHERE id = $1 AND estado = 'REEMPLAZADO'`, version); n != 1 {
		t.Fatal("el padrón aprobado anterior debe quedar REEMPLAZADO")
	}
	a.sinCargasHuerfanas()
}

// RN-027: quien hizo una de las cargas no aprueba, aunque tenga el rol de Aprobador (RN-056).
func TestHistoria3AutorNoAprueba(t *testing.T) {
	dir, _ := testutil.Generados(t, 50, 0, 100, 4)
	a := nuevaAPI(t)
	testutil.Usuarios["admin-aprobador"] = testutil.UsuarioPrueba{Roles: []string{"administrador_funcional", "aprobador_digep"}}
	t.Cleanup(func() { delete(testutil.Usuarios, "admin-aprobador") })
	doble := testutil.Sesion(t, a.base.API, "admin-aprobador")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), doble, "")
	_, r, _ := a.subirPadron(id, "padron_otro_orden.csv", testutil.Leer(t, filepath.Join(dir, "padron_otro_orden.csv")), admin2, "")
	code, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+idVersion(r)+"/aprobar", nil, doble)
	if code != http.StatusForbidden || m["codigo"] != "AUTOR_NO_PUEDE_APROBAR" {
		t.Fatalf("autor que aprueba: %d %v", code, m)
	}
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
