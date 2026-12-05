package integration

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strconv"
	"testing"

	"serums/backend/internal/gendatos"
	"serums/backend/internal/httpapi"
	"serums/backend/tests/testutil"
)

// versionProceso devuelve la versión actual del proceso (If-Match de las cargas, R-09).
func (a *api) versionProceso(s testutil.SesionPrueba, id string) int {
	a.t.Helper()
	_, p, _ := a.pedir(http.MethodGet, "/procesos/"+id, nil, s)
	return int(p["version"].(float64))
}

// subir envía un archivo a una ruta de carga con If-Match = versión del proceso.
func (a *api) subir(ruta, nombre string, contenido []byte, s testutil.SesionPrueba, version int) (int, map[string]any, []byte) {
	a.t.Helper()
	cuerpo, tipo := testutil.Multipart(a.t, nombre, contenido)
	req := httptest.NewRequest(http.MethodPost, httpapi.Prefijo+ruta, bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", tipo)
	req.Header.Set("If-Match", strconv.Itoa(version))
	s.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m, rec.Body.Bytes()
}

func (a *api) subirOferta(id, nombre string, contenido []byte, s testutil.SesionPrueba) (int, map[string]any, []byte) {
	return a.subir("/procesos/"+id+"/oferta/cargas", nombre, contenido, s, a.versionProceso(s, id))
}

func (a *api) contar(sql string, args ...any) int {
	a.t.Helper()
	var n int
	if err := a.base.API.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func mapaEnteros(v any) map[string]int {
	out := map[string]int{}
	for k, x := range v.(map[string]any) {
		out[k] = int(x.(float64))
	}
	return out
}

func iguales(t *testing.T, nombre string, obtenido, esperado map[string]int) {
	t.Helper()
	if fmt.Sprint(obtenido) != fmt.Sprint(esperado) {
		t.Fatalf("%s: obtuve %v, esperaba %v", nombre, obtenido, esperado)
	}
}

func clavesErrores(es []gendatos.ErrorEsperado) []string {
	var out []string
	for _, e := range es {
		out = append(out, fmt.Sprintf("%d|%s|%s", e.Fila, e.Columna, e.Codigo))
	}
	sort.Strings(out)
	return out
}

// Historia 2: oferta válida → BORRADOR con totales de esperado.json (SC-005); oferta con errores →
// nada incorporado y reporte con exactamente los errores sembrados (RN-014, SC-004).
func TestHistoria2CargaValidaYConErrores(t *testing.T) {
	dir, esp := testutil.Generados(t, 2000, 25, 20, 4)
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")

	code, r, cuerpo := a.subirOferta(id, "oferta_valida.xlsx", testutil.Leer(t, filepath.Join(dir, "oferta_valida.xlsx")), admin)
	if code != http.StatusCreated || r["estado"] != "ACEPTADA" {
		t.Fatalf("oferta válida: %d %s", code, cuerpo)
	}
	tot := r["totales"].(map[string]any)
	if int(tot["total"].(float64)) != esp.Oferta.Total || int(r["filas_totales"].(float64)) != esp.Oferta.Filas {
		t.Fatalf("totales: %v; esperado total %d en %d filas", tot, esp.Oferta.Total, esp.Oferta.Filas)
	}
	iguales(t, "por profesión", mapaEnteros(tot["por_profesion"]), esp.Oferta.PorProfesion)
	iguales(t, "por modalidad", mapaEnteros(tot["por_modalidad"]), esp.Oferta.PorModalidad)
	iguales(t, "por institución", mapaEnteros(tot["por_institucion"]), esp.Oferta.PorInstitucion)

	_, vigente, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/oferta", nil, admin)
	if vigente["estado"] != "BORRADOR" || vigente["numero"].(float64) != 1 {
		t.Fatalf("oferta vigente: %v", vigente)
	}
	plazas := a.contar("SELECT count(*) FROM plaza")

	code, r, cuerpo = a.subirOferta(id, "oferta_errores.csv", testutil.Leer(t, filepath.Join(dir, "oferta_errores.csv")), admin)
	if code != http.StatusUnprocessableEntity || r["estado"] != "CON_ERRORES" {
		t.Fatalf("oferta con errores: %d %s", code, cuerpo)
	}
	if a.contar("SELECT count(*) FROM plaza") != plazas || a.contar("SELECT count(*) FROM oferta_version") != 1 {
		t.Fatal("una carga con errores no debe incorporar ninguna fila")
	}
	cargaID := r["carga_id"].(string)

	// Los errores registrados son exactamente los sembrados.
	filas, err := a.base.API.Query(context.Background(),
		"SELECT fila, columna, codigo_motivo FROM carga_error WHERE carga_id = $1", cargaID)
	if err != nil {
		t.Fatal(err)
	}
	var obtenidos []string
	for filas.Next() {
		var f int
		var c, cod string
		if err := filas.Scan(&f, &c, &cod); err != nil {
			t.Fatal(err)
		}
		obtenidos = append(obtenidos, fmt.Sprintf("%d|%s|%s", f, c, cod))
	}
	sort.Strings(obtenidos)
	if fmt.Sprint(obtenidos) != fmt.Sprint(clavesErrores(esp.ErroresOferta)) {
		t.Fatalf("errores registrados:\n%v\nesperados:\n%v", obtenidos, clavesErrores(esp.ErroresOferta))
	}

	// El reporte CSV trae una línea por error, con la fila y la columna.
	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+"/cargas/"+cargaID+"/reporte", nil)
	admin.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reporte: %d %s", rec.Code, rec.Body.String())
	}
	lineas, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(rec.Body.Bytes(), []byte("\xEF\xBB\xBF")))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(lineas)-1 != len(esp.ErroresOferta) || fmt.Sprint(lineas[0]) != "[fila columna valor motivo]" {
		t.Fatalf("reporte: %d líneas, esperaba %d errores", len(lineas)-1, len(esp.ErroresOferta))
	}
}

// RN-020: tildes, mayúsculas y espacios no generan duplicados ni errores.
func TestHistoria2TildesSinDuplicados(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	code, r, cuerpo := a.subirOferta(id, "oferta_tildes.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin)
	if code != http.StatusCreated || int(r["filas_totales"].(float64)) != 3 {
		t.Fatalf("oferta con tildes: %d %s", code, cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM plaza WHERE codigo_renipress = '00001721' AND profesion_codigo = 'OBSTETRICIA'"); n != 1 {
		t.Fatalf("la fila con minúsculas debe incorporarse normalizada: %d", n)
	}
}

// RN-015: una nueva carga reemplaza el borrador, que sigue en el historial.
func TestHistoria2NuevaCargaReemplaza(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	archivo := testutil.Leer(t, testutil.Testdata("oferta_tildes.csv"))
	if code, _, cuerpo := a.subirOferta(id, "oferta_tildes.csv", archivo, admin); code != http.StatusCreated {
		t.Fatalf("primera carga: %d %s", code, cuerpo)
	}
	if code, _, cuerpo := a.subirOferta(id, "oferta_tildes.csv", archivo, admin); code != http.StatusCreated {
		t.Fatalf("segunda carga: %d %s", code, cuerpo)
	}
	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+"/procesos/"+id+"/oferta/versiones", nil)
	admin.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var vs []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &vs); err != nil || len(vs) != 2 {
		t.Fatalf("historial: %s", rec.Body.String())
	}
	if vs[0]["numero"].(float64) != 2 || vs[0]["estado"] != "BORRADOR" || vs[1]["estado"] != "REEMPLAZADA" {
		t.Fatalf("la versión 1 debe quedar REEMPLAZADA y la 2 en BORRADOR: %v", vs)
	}
}

// Rechazos del archivo completo: otro proceso, formato falso, bomba y tamaño (RN-029).
func TestHistoria2ArchivosRechazados(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")

	code, r, cuerpo := a.subirOferta(id, "oferta_otro_proceso.csv", testutil.Leer(t, testutil.Testdata("oferta_otro_proceso.csv")), admin)
	if code != http.StatusUnprocessableEntity || r["estado"] != "CON_ERRORES" {
		t.Fatalf("otro proceso: %d %s", code, cuerpo)
	}
	if e := r["errores"].([]any)[0].(map[string]any); e["codigo_motivo"] != "PROCESO_DISTINTO" {
		t.Fatalf("otro proceso: %v", e)
	}

	for _, nombre := range []string{"no_es_excel.xlsx", "bomba.xlsx"} {
		code, r, cuerpo := a.subirOferta(id, nombre, testutil.Leer(t, testutil.Testdata(nombre)), admin)
		if code != http.StatusUnprocessableEntity || r["estado"] != "RECHAZADA" {
			t.Fatalf("%s: %d %s", nombre, code, cuerpo)
		}
	}

	grande := bytes.Repeat([]byte("x"), 25<<20)
	code, m, _ := a.subirOferta(id, "grande.csv", grande, admin)
	if code != http.StatusRequestEntityTooLarge || m["codigo"] != "ARCHIVO_DEMASIADO_GRANDE" {
		t.Fatalf("archivo de 25 MB: %d %v", code, m)
	}
	var estado string
	var tamano int64
	var contenidoNulo bool
	if err := a.base.API.QueryRow(context.Background(),
		`SELECT estado, tamano_bytes, contenido IS NULL FROM carga WHERE nombre_archivo = 'grande.csv'`).
		Scan(&estado, &tamano, &contenidoNulo); err != nil {
		t.Fatal(err)
	}
	if estado != "RECHAZADA" || tamano != 25<<20 || !contenidoNulo {
		t.Fatalf("la carga grande queda RECHAZADA con su tamaño y sin contenido: %s %d %v", estado, tamano, contenidoNulo)
	}
	if n := a.contar("SELECT count(*) FROM oferta_version"); n != 0 {
		t.Fatalf("ningún rechazo crea versiones: %d", n)
	}
}
