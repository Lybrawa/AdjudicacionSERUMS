package integration

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/oferta"
	ofertapg "serums/backend/internal/oferta/postgres"
	"serums/backend/tests/testutil"
)

// T154, T177: carga de la oferta por institución (historia 6). Una fila de otra institución rechaza
// la carga (RN-008); ninguna institución ve ni descarga lo de otra (FR-033, RN-039); el
// Administrador funcional ve el avance y consolida la oferta nacional (FR-034).
func TestHistoria6CargaPorInstitucionYConsolidacion(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	aya := testutil.Sesion(t, a.base.API, "inst-diresa-aya")
	essalud := testutil.Sesion(t, a.base.API, "inst-essalud")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	pr := "/procesos/" + id

	// Escenario 1: una fila de EsSalud en el archivo de la DIRESA Ayacucho.
	code, r, cuerpo := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_aya_con_essalud.csv")), aya)
	if code != http.StatusUnprocessableEntity || r["estado"] != "CON_ERRORES" {
		t.Fatalf("fila ajena: %d %s", code, cuerpo)
	}
	errores := r["errores"].([]any)
	if len(errores) != 1 {
		t.Fatalf("solo la fila ajena tiene error: %s", cuerpo)
	}
	if e := errores[0].(map[string]any); e["codigo_motivo"] != "INSTITUCION_AJENA" || e["columna"] != "institucion" || e["valor"] != "ESSALUD" {
		t.Fatalf("error de la fila ajena: %v", e)
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE proceso_id = $1`, id); n != 0 {
		t.Fatal("una carga rechazada no crea versión (RN-014)")
	}

	// Cada institución carga sus propias plazas.
	code, r, cuerpo = a.subirOferta(id, "aya.csv", testutil.Leer(t, testutil.Testdata("oferta_diresa_aya.csv")), aya)
	if code != http.StatusCreated {
		t.Fatalf("carga de la DIRESA: %d %s", code, cuerpo)
	}
	cargaAya, versionAya := r["carga_id"].(string), r["version_id"].(string)
	code, r, cuerpo = a.subirOferta(id, "essalud.csv", testutil.Leer(t, testutil.Testdata("oferta_essalud.csv")), essalud)
	if code != http.StatusCreated {
		t.Fatalf("carga de EsSalud: %d %s", code, cuerpo)
	}
	cargaEssalud := r["carga_id"].(string)
	if n := a.contar(`SELECT count(*) FROM carga WHERE id = $1 AND institucion_id = 'DIRESA-AYACUCHO'`, cargaAya); n != 1 {
		t.Fatal("la carga queda ligada a la institución que la subió")
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE id = $1 AND ambito = 'DIRESA-AYACUCHO' AND estado = 'BORRADOR'`, versionAya); n != 1 {
		t.Fatal("la carga parcial crea una versión del ámbito de la institución")
	}

	// FR-033: EsSalud ve solo lo suyo.
	_, v, cuerpo := a.pedir(http.MethodGet, pr+"/oferta", nil, essalud)
	if v["ambito"] != "ESSALUD" || mapaEnteros(v["totales"].(map[string]any)["por_institucion"])["ESSALUD"] != 4 ||
		len(v["totales"].(map[string]any)["por_institucion"].(map[string]any)) != 1 {
		t.Fatalf("EsSalud ve su propia oferta: %s", cuerpo)
	}
	_, vs, _ := a.pedirLista(essalud, pr+"/oferta/versiones")
	if len(vs) != 1 || vs[0].(map[string]any)["ambito"] != "ESSALUD" {
		t.Fatalf("EsSalud ve solo sus versiones: %v", vs)
	}
	if code, _, _ := a.pedir(http.MethodGet, pr+"/oferta/versiones?ambito=DIRESA-AYACUCHO", nil, essalud); code != http.StatusForbidden {
		t.Fatalf("versiones de otra institución: %d", code)
	}
	if code, _, _ := a.pedir(http.MethodGet, pr+"/oferta/versiones?ambito=NACIONAL", nil, essalud); code != http.StatusForbidden {
		t.Fatalf("versiones nacionales: %d", code)
	}
	if code, _, _ := a.pedir(http.MethodGet, pr+"/oferta/versiones/"+versionAya+"/plazas", nil, essalud); code != http.StatusNotFound {
		t.Fatalf("plazas de otra institución: %d", code)
	}
	code, m, _ := a.pedir(http.MethodGet, pr+"/oferta/versiones/"+versionAya+"/plazas", nil, aya)
	if code != http.StatusOK || int(m["total"].(float64)) != 2 {
		t.Fatalf("la DIRESA ve sus plazas: %d %v", code, m)
	}

	// T177, RN-039: cada institución descarga sus archivos y nunca los de otra.
	if rec := a.descargar(cargaAya, essalud); rec.Code != http.StatusForbidden {
		t.Fatalf("descargar el archivo de otra institución: %d", rec.Code)
	}
	if rec := a.descargar(cargaEssalud, essalud); rec.Code != http.StatusOK {
		t.Fatalf("descargar el archivo propio: %d %s", rec.Code, rec.Body.String())
	}
	code, m, cuerpo = a.pedir(http.MethodGet, pr+"/cargas", nil, essalud)
	if code != http.StatusOK || int(m["total"].(float64)) != 1 {
		t.Fatalf("EsSalud ve solo sus cargas: %d %s", code, cuerpo)
	}
	if c := m["elementos"].([]any)[0].(map[string]any); c["id"] != cargaEssalud || c["puede_descargar"] != true {
		t.Fatalf("carga propia: %v", c)
	}
	_, m, _ = a.pedir(http.MethodGet, pr+"/cargas", nil, aya)
	if int(m["total"].(float64)) != 2 {
		t.Fatalf("la DIRESA ve sus dos intentos (el rechazado y el aceptado): %v", m["total"])
	}

	// Avance y consolidación: solo el Administrador funcional.
	if code, _, _ := a.pedir(http.MethodGet, pr+"/oferta/instituciones", nil, essalud); code != http.StatusForbidden {
		t.Fatalf("una institución no ve el avance: %d", code)
	}
	if code, _, _ := a.pedir(http.MethodPost, pr+"/oferta/consolidar", nil, essalud, "If-Match", "1"); code != http.StatusForbidden {
		t.Fatalf("una institución no consolida: %d", code)
	}
	code, nacional, cuerpo := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin)
	if code != http.StatusCreated {
		t.Fatalf("oferta nacional previa: %d %s", code, cuerpo)
	}
	code, avance, cuerpo := a.pedirLista(admin, pr+"/oferta/instituciones")
	if code != http.StatusOK || len(avance) != 31 {
		t.Fatalf("avance de las 31 instituciones: %d %s", code, cuerpo)
	}
	porId := map[string]map[string]any{}
	for _, x := range avance {
		porId[x.(map[string]any)["institucion_id"].(string)] = x.(map[string]any)
	}
	if porId["DIRESA-AYACUCHO"]["cargo"] != true || porId["DIRESA-AYACUCHO"]["total_plazas"] != float64(3) ||
		porId["ESSALUD"]["total_plazas"] != float64(4) || porId["MINSA"]["cargo"] != false || porId["MINSA"]["version_id"] != nil {
		t.Fatalf("avance: %v %v %v", porId["DIRESA-AYACUCHO"], porId["ESSALUD"], porId["MINSA"])
	}

	if code, _, _ := a.pedir(http.MethodPost, pr+"/oferta/consolidar", nil, admin); code != http.StatusPreconditionFailed {
		t.Fatalf("consolidar sin If-Match: %d", code)
	}
	version := a.versionProceso(admin, id)
	code, c, cuerpo := a.pedir(http.MethodPost, pr+"/oferta/consolidar", nil, admin, "If-Match", itoa(version))
	if code != http.StatusCreated || c["ambito"] != "NACIONAL" || c["estado"] != "BORRADOR" || c["creado_por"] != "admin1" {
		t.Fatalf("consolidar: %d %s", code, cuerpo)
	}
	tot := c["totales"].(map[string]any)
	if tot["total"] != float64(7) || mapaEnteros(tot["por_institucion"])["DIRESA-AYACUCHO"] != 3 || mapaEnteros(tot["por_institucion"])["ESSALUD"] != 4 {
		t.Fatalf("la oferta consolidada suma las cargas parciales: %v", tot)
	}
	sin := c["instituciones_sin_carga"].([]any)
	if len(sin) != 29 || !contiene(sin, "MINSA") || contiene(sin, "ESSALUD") {
		t.Fatalf("instituciones que no cargaron: %v", sin)
	}
	if code, _, _ := a.pedir(http.MethodPost, pr+"/oferta/consolidar", nil, admin, "If-Match", itoa(version)); code != http.StatusConflict {
		t.Fatalf("consolidar con una versión vieja del proceso: %d", code)
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE id = $1 AND estado = 'REEMPLAZADA'`, nacional["version_id"]); n != 1 {
		t.Fatal("la versión nacional anterior queda REEMPLAZADA")
	}
	if n := a.contar(`SELECT count(*) FROM carga WHERE id = $1 AND estado = 'NO_APROBADA'`, nacional["carga_id"]); n != 1 {
		t.Fatal("la carga de la versión reemplazada queda NO_APROBADA")
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE id = $1 AND carga_id IS NULL AND origen = 'NORMAL'`, c["id"]); n != 1 {
		t.Fatal("la versión consolidada no viene de una carga")
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE proceso_id = $1 AND ambito <> 'NACIONAL' AND estado = 'BORRADOR'`, id); n != 2 {
		t.Fatal("las cargas parciales siguen vigentes tras consolidar")
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'OFERTA_CONSOLIDAR' AND resultado = 'PERMITIDO'
		AND usuario = 'admin1' AND detalle->>'version_id' = $1 AND jsonb_array_length(detalle->'instituciones') = 2`, c["id"]); n != 1 {
		t.Fatal("la consolidación queda auditada con las instituciones incluidas")
	}

	// La oferta consolidada sigue el flujo de aprobación de siempre (historia 4).
	code, ap, cuerpo := a.pedir(http.MethodPost, pr+"/oferta/versiones/"+c["id"].(string)+"/aprobar",
		map[string]any{"resolucion": "RD 001-2026-DIGEP"}, aprobador)
	if code != http.StatusOK || ap["estado"] != "APROBADA" {
		t.Fatalf("aprobar la oferta consolidada: %d %s", code, cuerpo)
	}
	// Una versión parcial nunca se aprueba.
	if code, m, _ := a.pedir(http.MethodPost, pr+"/oferta/versiones/"+versionAya+"/aprobar",
		map[string]any{"resolucion": "RD 001-2026-DIGEP"}, aprobador); code != http.StatusConflict || m["codigo"] != "VERSION_NO_NACIONAL" {
		t.Fatalf("aprobar una carga parcial: %d %v", code, m)
	}
}

// Sin ninguna carga parcial no hay nada que consolidar.
func TestHistoria6ConsolidarSinCargas(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	code, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/oferta/consolidar", nil, admin, "If-Match", itoa(a.versionProceso(admin, id)))
	if code != http.StatusConflict || m["codigo"] != "SIN_CARGAS_INSTITUCION" {
		t.Fatalf("consolidar sin cargas: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'OFERTA_CONSOLIDAR' AND resultado = 'RECHAZADO'`); n != 1 {
		t.Fatal("el intento rechazado queda auditado")
	}
	// Una institución sin oferta propia recibe 404.
	essalud := testutil.Sesion(t, a.base.API, "inst-essalud")
	if code, _, _ := a.pedir(http.MethodGet, "/procesos/"+id+"/oferta", nil, essalud); code != http.StatusNotFound {
		t.Fatalf("sin carga propia: %d", code)
	}
}

func contiene(xs []any, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func itoa(n int) string { return strconv.Itoa(n) }

// FR-034: consolidar es una sola transacción; si falla cualquiera de sus consultas no queda una
// versión nacional a medias ni la anterior reemplazada.
func TestHistoria6ConsolidarSinNadaAMedias(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	for usuario, archivo := range map[string]string{"inst-diresa-aya": "oferta_diresa_aya.csv", "inst-essalud": "oferta_essalud.csv"} {
		if code, _, cuerpo := a.subirOferta(id, archivo, testutil.Leer(t, testutil.Testdata(archivo)), testutil.Sesion(t, a.base.API, usuario)); code != http.StatusCreated {
			t.Fatalf("%s: %d %s", usuario, code, cuerpo)
		}
	}
	estado := func() string {
		return strconv.Itoa(a.contar(`SELECT count(*) FROM oferta_version WHERE proceso_id = $1`, id)) + "|" +
			strconv.Itoa(a.contar(`SELECT count(*) FROM plaza`)) + "|" + strconv.Itoa(a.versionProceso(admin, id)) + "|" +
			strconv.Itoa(a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'OFERTA_CONSOLIDAR'`))
	}
	antes := estado()
	pool, fallas := a.base.PoolConFallas(t)
	visto := a.versionProceso(admin, id)
	var c *oferta.Consolidada
	n := testutil.RecorrerFallas(t, fallas, func() error {
		var err error
		c, err = ofertapg.NuevoServicio(pool, nil, nil).Consolidar(context.Background(), id, visto, auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional", IP: "127.0.0.1"})
		return err
	}, func() {
		if e := estado(); e != antes {
			t.Fatalf("una falla dejó cambios a medias: %s → %s", antes, e)
		}
	})
	if c == nil || c.Totales.Total != 7 {
		t.Fatalf("sin fallas se consolida (%d consultas): %+v", n, c)
	}
	t.Logf("consolidación: %d consultas, cada una probada con falla", n)
}

// Rechazos de la historia 6: un usuario de institución sin institución asignada no ve ni carga nada;
// peticiones mal formadas y procesos inexistentes se rechazan sin tocar la oferta.
func TestHistoria6Rechazos(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	sin := testutil.Sesion(t, a.base.API, "inst-sin-asignar")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	pr := "/procesos/" + id
	otraVersion := "00000000-0000-0000-0000-000000000001"

	for _, ruta := range []string{pr + "/oferta", pr + "/oferta/versiones", pr + "/oferta/versiones/" + otraVersion + "/plazas"} {
		if code, _, cuerpo := a.pedir(http.MethodGet, ruta, nil, sin); code != http.StatusForbidden {
			t.Fatalf("%s sin institución asignada: %d %s", ruta, code, cuerpo)
		}
	}
	code, _, cuerpo := a.subir(pr+"/oferta/cargas", "essalud.csv", testutil.Leer(t, testutil.Testdata("oferta_essalud.csv")), sin, a.versionProceso(admin, id))
	if code != http.StatusForbidden {
		t.Fatalf("carga sin institución asignada: %d %s", code, cuerpo)
	}

	v := strconv.Itoa(a.versionProceso(admin, id))
	if code, _, cuerpo := a.pedir(http.MethodPost, pr+"/oferta/cargas", map[string]any{}, admin, "If-Match", v); code != http.StatusBadRequest {
		t.Fatalf("carga sin archivo: %d %s", code, cuerpo)
	}
	if code, _, cuerpo := a.pedir(http.MethodGet, pr+"/oferta/versiones/"+otraVersion+"/plazas?pagina=0", nil, admin); code != http.StatusBadRequest {
		t.Fatalf("página inválida: %d %s", code, cuerpo)
	}
	if code, _, cuerpo := a.pedir(http.MethodGet, "/procesos/"+otraVersion+"/oferta/instituciones", nil, admin); code != http.StatusNotFound {
		t.Fatalf("avance de un proceso inexistente: %d %s", code, cuerpo)
	}
	for _, accion := range []string{"aprobar", "devolver"} {
		ruta := pr + "/oferta/versiones/" + otraVersion + "/" + accion
		if code, _, cuerpo := a.pedir(http.MethodPost, ruta, []int{1}, aprobador); code != http.StatusBadRequest {
			t.Fatalf("%s con cuerpo inválido: %d %s", accion, code, cuerpo)
		}
	}
	if n := a.contar(`SELECT count(*) FROM oferta_version WHERE proceso_id = $1`, id); n != 0 {
		t.Fatal("ningún rechazo crea versiones")
	}
}
