package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"serums/backend/internal/httpapi"
	"serums/backend/tests/testutil"
)

func (a *api) descargar(cargaID string, s testutil.SesionPrueba) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+"/cargas/"+cargaID+"/archivo", nil)
	s.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec
}

// RN-029, RN-039, RN-041, SC-011, SC-014, R-24.
func TestHistoria3RegistroDeArchivosYDescargas(t *testing.T) {
	dir, _ := testutil.Generados(t, 50, 0, 200, 4)
	a := nuevaAPI(t)
	s := map[string]testutil.SesionPrueba{}
	for _, u := range []string{"admin1", "admin2", "aprobador1", "auditor1", "inst-diresa-aya"} {
		s[u] = testutil.Sesion(t, a.base.API, u)
	}
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	valido := testutil.Leer(t, filepath.Join(dir, "padron_valido.csv"))

	// Una carga de cada estado.
	_, ofe, _ := a.subirOferta(id, "oferta_tildes.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), s["admin1"])
	a.subirPadron(id, "padron_errores.xlsx", testutil.Leer(t, filepath.Join(dir, "padron_errores.xlsx")), s["admin1"], "")
	a.subirPadron(id, "no_es_excel.xlsx", testutil.Leer(t, testutil.Testdata("no_es_excel.xlsx")), s["admin1"], "")
	_, pa, _ := a.subirPadron(id, "padron_valido.csv", valido, s["admin1"], "")
	a.subirPadron(id, "padron_otro_orden.csv", testutil.Leer(t, filepath.Join(dir, "padron_otro_orden.csv")), s["admin2"], "")

	_, lista, cuerpo := a.pedir(http.MethodGet, "/procesos/"+id+"/cargas?tamano=200", nil, s["auditor1"])
	estados := map[string]bool{}
	for _, e := range lista["elementos"].([]any) {
		c := e.(map[string]any)
		if c["subido_por"] == "" || c["subido_en"] == nil || c["estado"] == nil {
			t.Fatalf("cada carga lleva autor, fecha y estado: %v", c)
		}
		estados[c["estado"].(string)] = true
	}
	for _, e := range []string{"ACEPTADA", "CON_ERRORES", "RECHAZADA"} {
		if !estados[e] {
			t.Fatalf("falta una carga %s en el registro: %s", e, cuerpo)
		}
	}
	if int(lista["total"].(float64)) != 5 {
		t.Fatalf("el registro debe tener las 5 cargas: %v", lista["total"])
	}
	// Una institución no ve el registro completo: solo sus propias cargas, y aquí no tiene ninguna.
	if code, m, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/cargas", nil, s["inst-diresa-aya"]); code != http.StatusOK || m["total"] != float64(0) {
		t.Fatalf("una institución no ve las cargas de otros: %d %v", code, m["total"])
	}

	// Matriz de RN-039.
	padronID := pa["carga_id"].(string)
	ofertaID := ofe["carga_id"].(string)
	casos := []struct {
		usuario, carga string
		permitido      bool
	}{
		{"admin1", padronID, false}, {"aprobador1", padronID, true}, {"auditor1", padronID, true}, {"inst-diresa-aya", padronID, false},
		{"admin1", ofertaID, true}, {"aprobador1", ofertaID, true}, {"auditor1", ofertaID, true}, {"inst-diresa-aya", ofertaID, false},
	}
	for _, c := range casos {
		rec := a.descargar(c.carga, s[c.usuario])
		if c.permitido != (rec.Code == http.StatusOK) {
			t.Fatalf("%s descarga %s: %d", c.usuario, c.carga, rec.Code)
		}
		if !c.permitido {
			continue
		}
		h := rec.Header()
		if h.Get("Content-Type") != "application/octet-stream" || h.Get("X-Content-Type-Options") != "nosniff" ||
			!bytes.HasPrefix([]byte(h.Get("Content-Disposition")), []byte("attachment")) {
			t.Fatalf("cabeceras de descarga: %v", h)
		}
		if c.carga == padronID && !bytes.Equal(rec.Body.Bytes(), valido) {
			t.Fatal("el archivo descargado debe ser idéntico al subido")
		}
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'ARCHIVO_DESCARGAR'`); n != len(casos) {
		t.Fatalf("cada descarga, permitida o rechazada, se audita: %d de %d", n, len(casos))
	}

	// El SHA-256 registrado es el del archivo y el contenido guardado no tiene documentos en claro.
	var sha string
	var contenido []byte
	if err := a.base.API.QueryRow(context.Background(), "SELECT sha256_archivo, contenido FROM carga WHERE id = $1", padronID).Scan(&sha, &contenido); err != nil {
		t.Fatal(err)
	}
	if sha != sha256Hex(valido) {
		t.Fatal("sha256_archivo no coincide con el archivo")
	}
	primerDoc := bytes.Split(bytes.Split(valido, []byte("\n"))[1], []byte(","))[2]
	if bytes.Contains(contenido, primerDoc) {
		t.Fatal("el archivo debe guardarse cifrado (R-24)")
	}
}

// RN-040, FR-064: el Auditor consulta todo y no cambia nada.
func TestHistoria3Auditor(t *testing.T) {
	dir, _ := testutil.Generados(t, 50, 0, 100, 4)
	a := nuevaAPI(t)
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), admin1, "")
	_, r, _ := a.subirPadron(id, "padron_otro_orden.csv", testutil.Leer(t, filepath.Join(dir, "padron_otro_orden.csv")), admin2, "")
	version := idVersion(r)

	for _, ruta := range []string{"/procesos", "/procesos/" + id, "/procesos/" + id + "/cargas", "/procesos/" + id + "/padron/versiones", "/procesos/" + id + "/auditoria"} {
		if code, _, cuerpo := a.pedir(http.MethodGet, ruta, nil, auditor); code != http.StatusOK {
			t.Fatalf("auditor GET %s: %d %s", ruta, code, cuerpo)
		}
	}
	intentos := []struct{ metodo, ruta string }{
		{http.MethodPost, "/procesos/" + id + "/padron/versiones/" + version + "/aprobar"},
		{http.MethodPost, "/procesos/" + id + "/padron/versiones/" + version + "/rechazar"},
		{http.MethodPut, "/procesos/" + id + "/configuracion"},
		{http.MethodPost, "/procesos"},
	}
	for _, i := range intentos {
		code, m, _ := a.pedir(i.metodo, i.ruta, map[string]any{"motivo": "intento"}, auditor)
		if code != http.StatusForbidden || m["codigo"] != "SOLO_LECTURA" {
			t.Fatalf("auditor %s %s: %d %v", i.metodo, i.ruta, code, m)
		}
	}
	code, _, _ := a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), auditor, "")
	if code != http.StatusForbidden {
		t.Fatalf("auditor carga: %d", code)
	}

	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+"/procesos/"+id+"/auditoria?tamano=200&resultado=RECHAZADO", nil)
	auditor.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var aud struct {
		Total         int  `json:"total"`
		CadenaIntegra bool `json:"cadena_integra"`
		Elementos     []struct {
			Resultado string `json:"resultado"`
		} `json:"elementos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &aud); err != nil {
		t.Fatal(err)
	}
	// POST /procesos no lleva el proceso en la ruta: cuentan los otros 3 intentos y la carga.
	if !aud.CadenaIntegra || aud.Total < len(intentos) {
		t.Fatalf("la auditoría del proceso debe tener los rechazos del auditor y la cadena íntegra: %s", rec.Body.String())
	}
	for _, e := range aud.Elementos {
		if e.Resultado != "RECHAZADO" {
			t.Fatalf("el filtro por resultado no se aplicó: %s", rec.Body.String())
		}
	}
}
