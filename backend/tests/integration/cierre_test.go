package integration

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

func (a *api) marcarListo(s testutil.SesionPrueba, id string) (int, map[string]any, []byte) {
	return a.pedir(http.MethodPost, "/procesos/"+id+"/listo-para-convocar", nil, s, "If-Match", strconv.Itoa(a.versionProceso(s, id)))
}

// Historia 5, escenario 2: sin alguno de los tres elementos no se cierra e indica qué falta (RN-016).
func TestHistoria5CierreIncompleto(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	testutil.AprobarOferta(t, a.base.API, id)
	code, m, cuerpo := a.marcarListo(admin, id)
	if code != http.StatusUnprocessableEntity || m["codigo"] != "PROCESO_INCOMPLETO" || !strings.Contains(string(cuerpo), "padrón") {
		t.Fatalf("cierre sin padrón: %d %s", code, cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM huella"); n != 0 {
		t.Fatalf("un cierre rechazado no guarda huellas: %d", n)
	}
}

// Historia 5, escenarios 1 y 3; SC-007, SC-008, R-24.
func TestHistoria5CierreYCongelamiento(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoCompleto(t, a.base.API)

	code, m, cuerpo := a.marcarListo(admin, id)
	if code != http.StatusOK || m["proceso"].(map[string]any)["estado"] != proceso.ListoParaConvocar {
		t.Fatalf("cierre: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM huella WHERE proceso_id = $1 AND cierre = 1 AND algoritmo = 'SHA-256'
		AND snapshot IS NOT NULL AND length(valor) = 64`, id); n != 3 {
		t.Fatalf("el cierre guarda las tres huellas: %d", n)
	}
	if code, _, _ := a.marcarListo(admin, id); code != http.StatusConflict {
		t.Fatalf("un proceso ya listo no se vuelve a cerrar: %d", code)
	}

	// Verificar recalcula y coincide (SC-008); el Auditor puede verificar.
	for i := 0; i < 3; i++ {
		code, v, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, auditor)
		if code != http.StatusOK {
			t.Fatalf("verificar: %d %s", code, cuerpo)
		}
		for _, r := range v["resultados"].([]any) {
			if r.(map[string]any)["coincide"] != true {
				t.Fatalf("las huellas recién calculadas deben coincidir: %s", cuerpo)
			}
		}
	}

	// R-24: el snapshot está cifrado y, descifrado y descomprimido, da la misma huella.
	filas, err := a.base.API.Query(context.Background(), `SELECT valor, snapshot FROM huella WHERE proceso_id = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	cif := testutil.Cifrador(t)
	for filas.Next() {
		var valor string
		var snapshot []byte
		if err := filas.Scan(&valor, &snapshot); err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(snapshot, []byte("90000001")) || bytes.Contains(snapshot, []byte("peso_evaluacion")) {
			t.Fatal("el snapshot debe guardarse cifrado")
		}
		claro, err := cif.Descifrar(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		gz, err := gzip.NewReader(bytes.NewReader(claro))
		if err != nil {
			t.Fatal(err)
		}
		texto, _ := io.ReadAll(gz)
		if proceso.Huella(string(texto)) != valor {
			t.Fatal("el snapshot no reproduce la huella guardada")
		}
	}
	filas.Close()

	// Después del cierre, todo cambio se rechaza con PROCESO_CONGELADO y queda auditado (SC-007).
	if code, m, _ := a.pedir(http.MethodPut, "/procesos/"+id+"/configuracion", proceso.ConfiguracionDeEjemplo(), admin, "If-Match", "1"); code != http.StatusConflict || m["codigo"] != "PROCESO_CONGELADO" {
		t.Fatalf("configuración después del cierre: %d %v", code, m)
	}
	if code, m, _ := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin); code != http.StatusConflict || m["codigo"] != "PROCESO_CONGELADO" {
		t.Fatalf("oferta después del cierre: %d %v", code, m)
	}
	if code, m, _ := a.subirPadron(id, "padron.csv", []byte(testutil.PadronMinimo), admin2, ""); code != http.StatusConflict || m["codigo"] != "PROCESO_CONGELADO" {
		t.Fatalf("padrón después del cierre: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE resultado = 'RECHAZADO' AND detalle->>'codigo' = 'PROCESO_CONGELADO'
		AND accion IN ('CONFIGURACION_GUARDAR', 'OFERTA_CARGAR', 'PADRON_CARGAR')`); n != 3 {
		t.Fatalf("los tres intentos quedan auditados: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM carga WHERE proceso_id = $1 AND estado = 'RECHAZADA' AND motivo_estado LIKE 'PROCESO_CONGELADO%'`, id); n != 2 {
		t.Fatalf("las dos cargas intentadas quedan RECHAZADA en el registro: %d", n)
	}

	// La huella no se modifica ni se borra.
	if _, err := a.base.API.Exec(context.Background(), `UPDATE huella SET valor = repeat('0', 64) WHERE proceso_id = $1`, id); err == nil {
		t.Fatal("la tabla huella es de solo inserción")
	}

	_, hs, _ := a.pedirLista(auditor, "/procesos/"+id+"/huellas")
	if len(hs) != 3 {
		t.Fatalf("GET /huellas: %v", hs)
	}
}

// T172, RN-016: la oferta y el padrón aprobados deben cumplir la configuración vigente.
func TestHistoria5CoherenciaConLaConfiguracion(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoCompleto(t, a.base.API)

	// Se quita OBSTETRICIA (está en la oferta) y se sube la nota mínima a 13 (el padrón tiene un 12.7).
	e := proceso.ConfiguracionDeEjemplo()
	e.Motivo = "Ajuste posterior a las aprobaciones"
	for i, r := range e.Reglas {
		switch r.Clave {
		case "profesiones_admitidas":
			e.Reglas[i].Valor = json.RawMessage(`["MEDICINA","ENFERMERIA"]`)
		case "nota_minima":
			e.Reglas[i].Valor = json.RawMessage(`13`)
		}
	}
	if code, _, cuerpo := a.pedir(http.MethodPut, "/procesos/"+id+"/configuracion", e, admin, "If-Match", "1"); code != http.StatusCreated {
		t.Fatalf("cambiar la configuración: %d %s", code, cuerpo)
	}
	_, prep, cuerpo := a.pedir(http.MethodGet, "/procesos/"+id+"/preparacion", nil, admin)
	if prep["puede_cerrarse"] != false || !strings.Contains(string(cuerpo), "OBSTETRICIA") || !strings.Contains(string(cuerpo), "nota") {
		t.Fatalf("la preparación debe señalar la incoherencia: %s", cuerpo)
	}
	code, m, cuerpo := a.marcarListo(admin, id)
	if code != http.StatusUnprocessableEntity || m["codigo"] != "INCOHERENTE_CON_CONFIGURACION" {
		t.Fatalf("cierre incoherente: %d %s", code, cuerpo)
	}
}

func (a *api) pedirLista(s testutil.SesionPrueba, ruta string) (int, []any, []byte) {
	code, _, cuerpo := a.pedir(http.MethodGet, ruta, nil, s)
	var l []any
	_ = json.Unmarshal(cuerpo, &l)
	return code, l, cuerpo
}
