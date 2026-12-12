package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"serums/backend/internal/composicion"
	"strings"
	"testing"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/httpapi"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

// api levanta la API completa sobre una base nueva, sin validar contra el contrato.
type api struct {
	t       *testing.T
	base    *testutil.BaseDePrueba
	h       http.Handler
	publico *testutil.DestinoMemoria
}

func nuevaAPI(t *testing.T) *api {
	t.Helper()
	return nuevaAPIConAntivirus(t, &antivirus.Simulado{})
}

// nuevaAPIConAntivirus levanta la API con el escáner dado (FR-083).
func nuevaAPIConAntivirus(t *testing.T, esc antivirus.Escaner) *api {
	t.Helper()
	b := testutil.Postgres(t)
	publico := &testutil.DestinoMemoria{}
	h, err := composicion.NuevoServidor(composicion.Dependencias{
		Pool: b.API, Cifrador: testutil.Cifrador(t), Config: httpapi.ConfigPrueba(),
		Firmante: testutil.Firmante(t), Publico: publico,
		Antivirus: esc,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &api{t: t, base: b, h: h, publico: publico}
}

func (a *api) pedir(metodo, ruta string, cuerpo any, s testutil.SesionPrueba, cabeceras ...string) (int, map[string]any, []byte) {
	a.t.Helper()
	var r *bytes.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			a.t.Fatal(err)
		}
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(metodo, httpapi.Prefijo+ruta, r)
	req.Header.Set("Content-Type", "application/json")
	s.Preparar(req)
	for i := 0; i+1 < len(cabeceras); i += 2 {
		req.Header.Set(cabeceras[i], cabeceras[i+1])
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m, rec.Body.Bytes()
}

func (a *api) crearProceso(s testutil.SesionPrueba, anio int, periodo string) string {
	a.t.Helper()
	code, m, cuerpo := a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": anio, "periodo": periodo}, s)
	if code != http.StatusCreated {
		a.t.Fatalf("crear proceso: %d %s", code, cuerpo)
	}
	return m["id"].(string)
}

func valorRegla(t *testing.T, config map[string]any, clave string) any {
	t.Helper()
	for _, r := range config["reglas"].([]any) {
		regla := r.(map[string]any)
		if regla["clave"] == clave {
			return regla["valor"]
		}
	}
	t.Fatalf("la configuración no tiene la regla %s", clave)
	return nil
}

func conTiempoTurno(segundos int, motivo string) proceso.ConfiguracionEntrada {
	e := proceso.ConfiguracionDeEjemplo()
	e.Motivo = motivo
	e.Reglas = append([]proceso.Regla(nil), e.Reglas...)
	for i := range e.Reglas {
		if e.Reglas[i].Clave == "tiempo_turno_segundos" {
			e.Reglas[i].Valor, _ = json.Marshal(segundos)
		}
	}
	return e
}

// Historia 1, escenarios 1 y 2: proceso creado en preparación; un cambio crea la versión 2 con
// autor, fecha y motivo, y la versión 1 sigue consultable (RN-015).
func TestHistoria1CrearYVersionar(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := a.crearProceso(admin, 2026, "II")

	code, p, _ := a.pedir(http.MethodGet, "/procesos/"+id, nil, admin)
	if code != http.StatusOK || p["estado"] != proceso.EnPreparacion || p["nombre"] != "2026-II" {
		t.Fatalf("proceso recién creado: %d %v", code, p)
	}

	ruta := "/procesos/" + id + "/configuracion"
	code, v1, cuerpo := a.pedir(http.MethodPut, ruta, proceso.ConfiguracionDeEjemplo(), admin, "If-Match", `"0"`)
	if code != http.StatusCreated || v1["numero"].(float64) != 1 || v1["completa"] != true {
		t.Fatalf("versión 1: %d %s", code, cuerpo)
	}

	// Sin motivo, la versión 2 se rechaza.
	code, m, _ := a.pedir(http.MethodPut, ruta, conTiempoTurno(90, ""), admin, "If-Match", `"1"`)
	if code != http.StatusUnprocessableEntity || m["codigo"] != "CONFIGURACION_INVALIDA" {
		t.Fatalf("versión 2 sin motivo: %d %v", code, m)
	}

	code, v2, cuerpo := a.pedir(http.MethodPut, ruta, conTiempoTurno(90, "Ajuste del tiempo de turno"), admin, "If-Match", `"1"`)
	if code != http.StatusCreated || v2["numero"].(float64) != 2 {
		t.Fatalf("versión 2: %d %s", code, cuerpo)
	}
	if v2["creado_por"] != "admin1" || v2["motivo"] != "Ajuste del tiempo de turno" || v2["creado_en"] == nil {
		t.Fatalf("la versión 2 debe tener autor, fecha y motivo: %v", v2)
	}

	// RN-057: quien guarda sobre una versión que ya cambió recibe VERSION_DESACTUALIZADA.
	code, m, _ = a.pedir(http.MethodPut, ruta, conTiempoTurno(120, "Otro ajuste"), admin, "If-Match", `"1"`)
	if code != http.StatusConflict || m["codigo"] != "VERSION_DESACTUALIZADA" {
		t.Fatalf("If-Match desactualizado: %d %v", code, m)
	}

	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+ruta+"/versiones", nil)
	admin.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var versiones []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &versiones); err != nil || len(versiones) != 2 {
		t.Fatalf("historial: %d %s", rec.Code, rec.Body.String())
	}
	porNumero := map[float64]map[string]any{}
	for _, v := range versiones {
		porNumero[v["numero"].(float64)] = v
	}
	if valorRegla(t, porNumero[1], "tiempo_turno_segundos").(float64) != 60 ||
		valorRegla(t, porNumero[2], "tiempo_turno_segundos").(float64) != 90 {
		t.Fatalf("la versión 1 debe conservar su valor: %v", versiones)
	}

	_, vigente, _ := a.pedir(http.MethodGet, ruta, nil, admin)
	if vigente["numero"].(float64) != 2 {
		t.Fatalf("la vigente debe ser la de número mayor: %v", vigente)
	}

	var n int
	if err := a.base.API.QueryRow(context.Background(),
		"SELECT count(*) FROM auditoria WHERE accion IN ('PROCESO_CREAR','CONFIGURACION_GUARDAR') AND resultado = 'PERMITIDO'").Scan(&n); err != nil || n != 3 {
		t.Fatalf("la creación y las dos versiones deben quedar en la auditoría: %d (%v)", n, err)
	}
}

// Escenario 3: la preparación indica qué regla o norma falta.
func TestHistoria1PreparacionIndicaFaltantes(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := a.crearProceso(admin, 2026, "I")

	_, m, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/preparacion", nil, admin)
	if m["puede_cerrarse"] != false {
		t.Fatalf("sin configuración no puede cerrarse: %v", m)
	}

	e := proceso.ConfiguracionDeEjemplo()
	var reglas []proceso.Regla
	for _, r := range e.Reglas {
		if r.Clave != "nota_maxima" {
			reglas = append(reglas, r)
		}
	}
	e.Reglas = reglas
	if code, _, cuerpo := a.pedir(http.MethodPut, "/procesos/"+id+"/configuracion", e, admin, "If-Match", "0"); code != http.StatusCreated {
		t.Fatalf("guardar configuración parcial: %d %s", code, cuerpo)
	}

	_, m, cuerpo := a.pedir(http.MethodGet, "/procesos/"+id+"/preparacion", nil, admin)
	if m["puede_cerrarse"] != false || !strings.Contains(string(cuerpo), "nota_maxima") {
		t.Fatalf("la preparación debe señalar la regla que falta: %s", cuerpo)
	}
	if !strings.Contains(string(cuerpo), "oferta") || !strings.Contains(string(cuerpo), "padrón") {
		t.Fatalf("la preparación debe señalar la oferta y el padrón sin aprobar: %s", cuerpo)
	}
}

// Escenario 4: un segundo 2026-II se rechaza (RN-001).
func TestHistoria1ProcesoDuplicado(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	a.crearProceso(admin, 2026, "II")
	code, m, _ := a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": 2026, "periodo": "II"}, admin)
	if code != http.StatusConflict || m["codigo"] != "PROCESO_DUPLICADO" {
		t.Fatalf("duplicado: %d %v", code, m)
	}
}

// Escenario 5: con el proceso listo para convocar, un cambio se rechaza y queda auditado.
func TestHistoria1ProcesoCongeladoAuditado(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := a.crearProceso(admin, 2026, "II")
	ruta := "/procesos/" + id + "/configuracion"
	if code, _, cuerpo := a.pedir(http.MethodPut, ruta, proceso.ConfiguracionDeEjemplo(), admin, "If-Match", "0"); code != http.StatusCreated {
		t.Fatalf("versión 1: %d %s", code, cuerpo)
	}
	a.base.EjecutarSQL(t, "UPDATE proceso SET estado = 'LISTO_PARA_CONVOCAR' WHERE id = '"+id+"'")

	code, m, _ := a.pedir(http.MethodPut, ruta, conTiempoTurno(90, "Cambio tardío"), admin, "If-Match", "1")
	if code != http.StatusConflict || m["codigo"] != "PROCESO_CONGELADO" {
		t.Fatalf("cambio con el proceso congelado: %d %v", code, m)
	}
	var n int
	if err := a.base.API.QueryRow(context.Background(),
		`SELECT count(*) FROM auditoria WHERE accion = 'CONFIGURACION_GUARDAR' AND resultado = 'RECHAZADO'
		   AND elemento_id = $1 AND detalle->>'codigo' = 'PROCESO_CONGELADO'`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("el rechazo debe quedar auditado: %d (%v)", n, err)
	}
	var versiones int
	_ = a.base.API.QueryRow(context.Background(),
		"SELECT count(*) FROM configuracion_version WHERE proceso_id = $1", id).Scan(&versiones)
	if versiones != 1 {
		t.Fatalf("no debe crearse una versión nueva: %d", versiones)
	}
}
