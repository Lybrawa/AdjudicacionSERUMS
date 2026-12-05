package integration

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"serums/backend/tests/testutil"
)

// SC-010: con la copia de 3 diferencias, la comparación tiene exactamente las de esperado.json y
// el padrón no se puede aprobar.
func TestHistoria3ComparacionConDiferencias(t *testing.T) {
	dir, esp := testutil.Generados(t, 50, 0, 300, 4)
	a := nuevaAPI(t)
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	a.subirPadron(id, "padron_valido.csv", testutil.Leer(t, filepath.Join(dir, "padron_valido.csv")), admin1, "")
	code, r, cuerpo := a.subirPadron(id, "padron_3_diferencias.csv", testutil.Leer(t, filepath.Join(dir, "padron_3_diferencias.csv")), admin2, "")
	if code != http.StatusCreated || r["padron_version"].(map[string]any)["coinciden"] != false {
		t.Fatalf("segunda carga con diferencias: %d %s", code, cuerpo)
	}
	version := idVersion(r)
	ruta := "/procesos/" + id + "/padron/versiones/" + version

	_, comp, _ := a.pedir(http.MethodGet, ruta+"/comparacion?tamano=200", nil, aprobador)
	var obtenidas, esperadas []string
	for _, e := range comp["elementos"].([]any) {
		d := e.(map[string]any)
		campos := ""
		if c, ok := d["campos"].([]any); ok {
			for _, x := range c {
				campos += x.(string)
			}
		}
		obtenidas = append(obtenidas, fmt.Sprintf("%s|%s|%s|%s", d["numero_documento"], d["profesion"], d["tipo"], campos))
	}
	for _, d := range esp.Diferencias {
		esperadas = append(esperadas, fmt.Sprintf("%s|%s|%s|%s", d.NumeroDocumento, d.Profesion, d.Tipo, strings.Join(d.Campos, "")))
	}
	sort.Strings(obtenidas)
	sort.Strings(esperadas)
	if fmt.Sprint(obtenidas) != fmt.Sprint(esperadas) || comp["coinciden"] != false {
		t.Fatalf("diferencias:\n%v\nesperadas:\n%v", obtenidas, esperadas)
	}

	// El Administrador ve el documento enmascarado.
	_, compAdmin, _ := a.pedir(http.MethodGet, ruta+"/comparacion", nil, admin1)
	for _, e := range compAdmin["elementos"].([]any) {
		if doc := e.(map[string]any)["numero_documento"].(string); !strings.Contains(doc, "*") {
			t.Fatalf("el administrador debe ver el documento enmascarado: %s", doc)
		}
	}

	code, m, _ := a.pedir(http.MethodPost, ruta+"/aprobar", nil, aprobador)
	if code != http.StatusConflict || m["codigo"] != "CARGAS_NO_COINCIDEN" {
		t.Fatalf("aprobar con diferencias: %d %v", code, m)
	}
}

// RN-026: la nota se compara por su valor y los nombres tal como vienen.
func TestHistoria3ComparacionNotaPorValorNombresLiterales(t *testing.T) {
	a := nuevaAPI(t)
	admin1 := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	encabezado := "proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero\n"
	copia := func(apellido, nota string) []byte {
		return []byte(encabezado + "2026-II,DNI,90000001," + apellido + ",HUAMAN,ANA,MEDICINA," + nota + ",NO\n")
	}

	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	a.subirPadron(id, "a.csv", copia("QUISPE", "14.25"), admin1, "")
	_, r, cuerpo := a.subirPadron(id, "b.csv", copia("QUISPE", "\"14,2500\""), admin2, "")
	if r["padron_version"].(map[string]any)["coinciden"] != true {
		t.Fatalf("14.25 y 14,2500 deben coincidir: %s", cuerpo)
	}
	a.pedir(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+idVersion(r)+"/rechazar", map[string]any{"motivo": "Siguiente caso"}, aprobador)

	a.subirPadron(id, "a.csv", copia("QUISPE", "14.25"), admin1, "")
	_, r, cuerpo = a.subirPadron(id, "b.csv", copia("Quispe", "14.25"), admin2, "")
	if r["padron_version"].(map[string]any)["coinciden"] != false {
		t.Fatalf("QUISPE y Quispe no deben coincidir: %s", cuerpo)
	}
	_, comp, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/padron/versiones/"+idVersion(r)+"/comparacion", nil, aprobador)
	d := comp["elementos"].([]any)[0].(map[string]any)
	if d["tipo"] != "VALORES_DISTINTOS" || fmt.Sprint(d["campos"]) != "[apellido_paterno]" {
		t.Fatalf("diferencia: %v", d)
	}
	// FR-040: el Aprobador ve el valor de cada carga.
	if d["valores_a"].(map[string]any)["apellido_paterno"] != "QUISPE" || d["valores_b"].(map[string]any)["apellido_paterno"] != "Quispe" {
		t.Fatalf("valores de cada carga: %v", d)
	}
}
