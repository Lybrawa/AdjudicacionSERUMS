package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"serums/backend/internal/antivirus"
	correccionpg "serums/backend/internal/correccion/postgres"
	"serums/backend/internal/httpapi"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

// pdfPrueba es un PDF mínimo sintético.
var pdfPrueba = []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n")

type alcance struct {
	Elemento string `json:"elemento"`
	Clave    string `json:"clave"`
	Accion   string `json:"accion"`
}

// enviarMultipart envía un multipart con campos de texto y un archivo en el campo dado.
func (a *api) enviarMultipart(metodo, ruta string, campos map[string]string, campoArchivo, nombre string, archivo []byte, s testutil.SesionPrueba, cabeceras ...string) (int, map[string]any, []byte) {
	a.t.Helper()
	cuerpo, tipo := testutil.MultipartCampo(a.t, campoArchivo, nombre, archivo, campos)
	req := httptest.NewRequest(metodo, httpapi.Prefijo+ruta, bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", tipo)
	for i := 0; i+1 < len(cabeceras); i += 2 {
		req.Header.Set(cabeceras[i], cabeceras[i+1])
	}
	s.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m, rec.Body.Bytes()
}

func (a *api) registrarResolucion(id, numero string, cambios []alcance, s testutil.SesionPrueba) string {
	a.t.Helper()
	datos, _ := json.Marshal(map[string]any{"numero": numero, "fecha": "2026-12-05", "tipo": "RECTIFICACION",
		"motivo": "Corrige la nota de un postulante", "alcance": cambios})
	code, m, cuerpo := a.enviarMultipart(http.MethodPost, "/procesos/"+id+"/resoluciones", map[string]string{"datos": string(datos)},
		"documento", "resolucion.pdf", pdfPrueba, s)
	if code != http.StatusCreated {
		a.t.Fatalf("registrar resolución: %d %s", code, cuerpo)
	}
	return m["id"].(string)
}

func (a *api) confirmar(reapertura string, s testutil.SesionPrueba, procesoID string) (int, map[string]any, []byte) {
	return a.pedir(http.MethodPost, "/reaperturas/"+reapertura+"/confirmar", nil, s, "If-Match", strconv.Itoa(a.versionProceso(s, procesoID)))
}

// corregirPadron hace la doble carga de un padrón y lo aprueba; devuelve el código de la aprobación.
func (a *api) corregirPadron(id, contenido string) int {
	a.t.Helper()
	admin1 := testutil.Sesion(a.t, a.base.API, "admin1")
	admin2 := testutil.Sesion(a.t, a.base.API, "admin2")
	aprobador := testutil.Sesion(a.t, a.base.API, "aprobador1")
	if code, _, cuerpo := a.subirPadron(id, "padron.csv", []byte(contenido), admin1, ""); code != http.StatusCreated {
		a.t.Fatalf("primera carga en corrección: %d %s", code, cuerpo)
	}
	code, r, cuerpo := a.subirPadron(id, "padron.csv", []byte(contenido), admin2, "")
	if code != http.StatusCreated {
		a.t.Fatalf("segunda carga en corrección: %d %s", code, cuerpo)
	}
	code, _, _ = a.pedir(http.MethodPost, "/procesos/"+id+"/padron/versiones/"+idVersion(r)+"/aprobar", nil, aprobador)
	return code
}

func usuarioDoble(t *testing.T) {
	testutil.Usuarios["admin-aprobador"] = testutil.UsuarioPrueba{Roles: []string{"administrador_funcional", "aprobador_digep"}}
	t.Cleanup(func() { delete(testutil.Usuarios, "admin-aprobador") })
}

// T138: historia 7, escenarios 1 a 11 (RN-030 a RN-038, SC-012, SC-013).
func TestHistoria7CorreccionPorResolucion(t *testing.T) {
	usuarioDoble(t)
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	doble := testutil.Sesion(t, a.base.API, "admin-aprobador")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := a.cerrado()

	// 1. Sin resolución no se reabre (RN-030).
	if code, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{}, admin); code != http.StatusUnprocessableEntity || m["codigo"] != "RESOLUCION_REQUERIDA" {
		t.Fatalf("reabrir sin resolución: %d %v", code, m)
	}
	cambio := []alcance{{"PADRON", "90000001|MEDICINA", "MODIFICAR"}}
	res := a.registrarResolucion(id, "RD N.º 045-2026-DIGEP", cambio, admin)
	otra := a.registrarResolucion(id, "RD N.º 046-2026-DIGEP", cambio, admin)

	// 2 y 3. La solicita quien tiene ambos roles; no puede confirmarla él mismo (RN-031, RN-056).
	code, m, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": res}, doble)
	if code != http.StatusCreated || m["estado"] != "SOLICITADA" {
		t.Fatalf("solicitar: %d %s", code, cuerpo)
	}
	reap := m["id"].(string)
	if code, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": otra}, admin); code != http.StatusConflict || m["codigo"] != "REAPERTURA_PENDIENTE" {
		t.Fatalf("segunda solicitud con una pendiente (RN-050): %d %v", code, m)
	}
	if code, m, _ := a.confirmar(reap, doble, id); code != http.StatusForbidden || m["codigo"] != "SOLICITANTE_NO_PUEDE_CONFIRMAR" {
		t.Fatalf("el solicitante confirma: %d %v", code, m)
	}
	code, m, cuerpo = a.confirmar(reap, aprobador, id)
	if code != http.StatusOK || m["estado"] != "CONFIRMADA" || len(m["elementos_desbloqueados"].([]any)) != 1 {
		t.Fatalf("confirmar: %d %s", code, cuerpo)
	}
	_, p, _ := a.pedir(http.MethodGet, "/procesos/"+id, nil, auditor)
	if p["estado"] != proceso.EnCorreccion {
		t.Fatalf("estado tras confirmar: %v", p["estado"])
	}

	// 11. Confirmada, la resolución no cambia (RN-038).
	datos, _ := json.Marshal(map[string]any{"numero": "RD N.º 045-2026-DIGEP", "fecha": "2026-12-05", "tipo": "RECTIFICACION",
		"motivo": "Otro motivo", "alcance": cambio})
	if code, m, _ := a.enviarMultipart(http.MethodPut, "/resoluciones/"+res, map[string]string{"datos": string(datos)}, "documento", "otra.pdf", pdfPrueba, admin); code != http.StatusConflict || m["codigo"] != "RESOLUCION_INMUTABLE" {
		t.Fatalf("modificar la resolución confirmada: %d %v", code, m)
	}

	// 4. Solo el padrón admite cargas (RN-032).
	if code, m, _ := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin); code != http.StatusConflict || m["codigo"] != "ELEMENTO_NO_AUTORIZADO" {
		t.Fatalf("oferta en corrección: %d %v", code, m)
	}

	// 9. Sin el cambio declarado no se cierra (CAMBIO_DECLARADO_FALTANTE).
	code, m, cuerpo = a.marcarListo(admin, id)
	if code != http.StatusUnprocessableEntity || m["codigo"] != "CAMBIO_DECLARADO_FALTANTE" || m["informe"] == nil {
		t.Fatalf("cierre sin el cambio declarado: %d %s", code, cuerpo)
	}

	// 8. Un cambio de más no se cierra (CAMBIO_FUERA_DE_ALCANCE).
	deMas := strings.Replace(strings.Replace(testutil.PadronMinimo, "14.2500", "15.0000", 1), "12.7000", "13.0000", 1)
	if code := a.corregirPadron(id, deMas); code != http.StatusOK {
		t.Fatalf("aprobar el padrón corregido: %d", code)
	}
	code, m, cuerpo = a.marcarListo(admin, id)
	if code != http.StatusUnprocessableEntity || m["codigo"] != "CAMBIO_FUERA_DE_ALCANCE" || !strings.Contains(string(cuerpo), "******678|ENFERMERIA") || strings.Contains(string(cuerpo), "X12345678") {
		t.Fatalf("cierre con un cambio de más: %d %s", code, cuerpo)
	}

	// 5 y 10. El cambio exacto cierra con huellas nuevas ligadas a la reapertura (RN-035, RN-037).
	exacto := strings.Replace(testutil.PadronMinimo, "14.2500", "15.0000", 1)
	if code := a.corregirPadron(id, exacto); code != http.StatusOK {
		t.Fatalf("aprobar el padrón exacto: %d", code)
	}
	code, m, cuerpo = a.marcarListo(admin, id)
	if code != http.StatusOK || m["proceso"].(map[string]any)["estado"] != proceso.ListoParaConvocar {
		t.Fatalf("cierre exacto: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM huella WHERE proceso_id = $1 AND cierre = 2 AND reapertura_id = $2`, id, reap); n != 3 {
		t.Fatalf("huellas del cierre 2 ligadas a la reapertura: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM huella WHERE proceso_id = $1 AND cierre = 1`, id); n != 3 {
		t.Fatal("las huellas del cierre 1 siguen consultables")
	}
	if n := a.contar(`SELECT count(*) FROM informe_cambio WHERE reapertura_id = $1 AND en_alcance AND clave = '90000001|MEDICINA'`, reap); n != 1 {
		t.Fatal("el informe de cambios queda guardado")
	}
	if n := a.contar(`SELECT count(*) FROM publicacion WHERE proceso_id = $1 AND tipo = 'CORRECCION'
		AND contenido->>'resolucion' = 'RD N.º 045-2026-DIGEP'`, id); n != 1 {
		t.Fatal("se encola la fila CORRECCION con la resolución")
	}
	// FR-062: el informe guardado de la reapertura cerrada coincide con el alcance.
	_, inf, cuerpo := a.pedir(http.MethodGet, "/reaperturas/"+reap+"/informe-cambios", nil, auditor)
	if inf["coincide_con_alcance"] != true || len(inf["cambios"].([]any)) != 1 || !strings.Contains(string(cuerpo), `"nota"`) {
		t.Fatalf("informe guardado: %s", cuerpo)
	}
	_, reaps, _ := a.pedirLista(auditor, "/procesos/"+id+"/reaperturas")
	r := reaps[0].(map[string]any)
	if r["estado"] != "CERRADA" || len(r["huellas_nuevas"].([]any)) != 3 || len(r["huellas_anteriores"].([]any)) != 3 {
		t.Fatalf("historial de reaperturas: %v", r)
	}

	// 7. Una resolución sirve para una sola reapertura (RN-034).
	if code, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": res}, admin); code != http.StatusConflict || m["codigo"] != "RESOLUCION_YA_USADA" {
		t.Fatalf("reusar la resolución: %d %v", code, m)
	}
	// 6. No se reabre un proceso que no está listo para convocar (RN-033).
	otroProceso := testutil.ProcesoConfigurado(t, a.base.API, 2027, "I")
	resOtro := a.registrarResolucion(otroProceso, "RD N.º 001-2027-DIGEP", cambio, admin)
	if code, m, _ := a.pedir(http.MethodPost, "/procesos/"+otroProceso+"/reaperturas", map[string]any{"resolucion_id": resOtro}, admin); code != http.StatusConflict || m["codigo"] != "PROCESO_NO_REABRIBLE" {
		t.Fatalf("reabrir en preparación: %d %v", code, m)
	}
	// SC-012: los tres rechazos quedan auditados.
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE resultado = 'RECHAZADO'
		AND detalle->>'codigo' IN ('RESOLUCION_REQUERIDA', 'RESOLUCION_YA_USADA', 'PROCESO_NO_REABRIBLE')`); n != 3 {
		t.Fatalf("rechazos auditados: %d", n)
	}
	// Tras la corrección, las huellas verifican.
	if code, v, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, auditor); code != http.StatusOK || v["incidente_id"] != nil {
		t.Fatalf("verificar tras la corrección: %d %s", code, cuerpo)
	}
}

// T139: el informe de cambios enmascara el documento para el Administrador funcional.
func TestHistoria7InformeEnmascarado(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := a.cerrado()
	res := a.registrarResolucion(id, "RD 060-2026", []alcance{{"PADRON", "90000001|MEDICINA", "MODIFICAR"}}, admin)
	_, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": res}, admin)
	reap := m["id"].(string)
	a.confirmar(reap, aprobador, id)
	a.corregirPadron(id, strings.Replace(testutil.PadronMinimo, "14.2500", "15.0000", 1))

	_, inf, cuerpo := a.pedir(http.MethodGet, "/reaperturas/"+reap+"/informe-cambios", nil, admin)
	if inf["coincide_con_alcance"] != true || strings.Contains(string(cuerpo), "90000001") || !strings.Contains(string(cuerpo), "*****001|MEDICINA") {
		t.Fatalf("el administrador ve el documento enmascarado: %s", cuerpo)
	}
	for _, s := range []testutil.SesionPrueba{aprobador, auditor} {
		if _, _, cuerpo := a.pedir(http.MethodGet, "/reaperturas/"+reap+"/informe-cambios", nil, s); !strings.Contains(string(cuerpo), "90000001|MEDICINA") {
			t.Fatalf("%s ve el documento completo: %s", s.Usuario, cuerpo)
		}
	}
}

// T175: cancelar una corrección (RN-051, FR-079) y rechazar una solicitud (RN-034).
func TestHistoria7CancelarCorreccion(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := a.cerrado()
	cambio := []alcance{{"PADRON", "90000001|MEDICINA", "MODIFICAR"}}

	// Una solicitud rechazada no consume la resolución.
	res := a.registrarResolucion(id, "RD 070-2026", cambio, admin)
	_, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": res}, admin)
	if code, m, _ := a.pedir(http.MethodPost, "/reaperturas/"+m["id"].(string)+"/rechazar", map[string]any{"motivo": "Falta firmar el documento"}, aprobador); code != http.StatusOK || m["estado"] != "RECHAZADA" {
		t.Fatalf("rechazar: %d %v", code, m)
	}
	code, m, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": res}, admin)
	if code != http.StatusCreated {
		t.Fatalf("tras un rechazo la resolución se puede presentar de nuevo: %d %s", code, cuerpo)
	}
	reap := m["id"].(string)
	a.confirmar(reap, aprobador, id)
	a.corregirPadron(id, strings.Replace(testutil.PadronMinimo, "14.2500", "15.0000", 1))

	// Solo un Aprobador cancela, con motivo y documento.
	if code, _, _ := a.enviarMultipart(http.MethodPost, "/reaperturas/"+reap+"/cancelar", map[string]string{"motivo": "La DIGEP anuló la resolución"},
		"documento", "anulacion.pdf", pdfPrueba, admin); code != http.StatusForbidden {
		t.Fatalf("un administrador no cancela: %d", code)
	}
	code, m, cuerpo = a.enviarMultipart(http.MethodPost, "/reaperturas/"+reap+"/cancelar", map[string]string{"motivo": "La DIGEP anuló la resolución"},
		"documento", "anulacion.pdf", pdfPrueba, aprobador)
	if code != http.StatusOK || m["estado"] != "CANCELADA" {
		t.Fatalf("cancelar: %d %s", code, cuerpo)
	}
	_, p, _ := a.pedir(http.MethodGet, "/procesos/"+id, nil, auditor)
	if p["estado"] != proceso.ListoParaConvocar {
		t.Fatalf("vuelve a listo para convocar: %v", p["estado"])
	}
	if n := a.contar(`SELECT count(*) FROM padron_version WHERE proceso_id = $1 AND estado = 'APROBADO' AND origen = 'RESTAURACION'`, id); n != 1 {
		t.Fatal("el padrón congelado vuelve a ser el vigente")
	}
	if n := a.contar(`SELECT count(*) FROM huella WHERE proceso_id = $1`, id); n != 3 {
		t.Fatal("cancelar no calcula huellas nuevas: siguen las del cierre vigente")
	}
	if code, v, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, auditor); code != http.StatusOK || v["incidente_id"] != nil {
		t.Fatalf("tras cancelar, las huellas verifican: %d %s", code, cuerpo)
	}
	if code, m, _ := a.pedir(http.MethodPost, "/procesos/"+id+"/reaperturas", map[string]any{"resolucion_id": res}, admin); code != http.StatusConflict || m["codigo"] != "RESOLUCION_YA_USADA" {
		t.Fatalf("la resolución queda usada: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'REAPERTURA_CANCELAR' AND resultado = 'PERMITIDO'`); n != 1 {
		t.Fatal("la cancelación queda auditada")
	}
}

// T183, FR-083: el documento de la resolución debe ser PDF y solo se descarga analizado y limpio.
func TestHistoria7DocumentoConAntivirus(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := a.cerrado()
	datos, _ := json.Marshal(map[string]any{"numero": "RD 080-2026", "fecha": "2026-12-05", "tipo": "MODIFICACION",
		"motivo": "Prueba de documento", "alcance": []alcance{{"PADRON", "90000001|MEDICINA", "MODIFICAR"}}})
	if code, m, _ := a.enviarMultipart(http.MethodPost, "/procesos/"+id+"/resoluciones", map[string]string{"datos": string(datos)},
		"documento", "resolucion.pdf", []byte("no es un pdf"), admin); code != http.StatusUnprocessableEntity || m["codigo"] != "DOCUMENTO_INVALIDO" {
		t.Fatalf("documento que no es PDF: %d %v", code, m)
	}
	res := a.registrarResolucion(id, "RD 081-2026", []alcance{{"PADRON", "90000001|MEDICINA", "MODIFICAR"}}, admin)
	req := httptest.NewRequest(http.MethodGet, httpapi.Prefijo+"/resoluciones/"+res+"/documento", nil)
	aprobador.Preparar(req)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), pdfPrueba) || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("descargar el documento analizado: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'ARCHIVO_DESCARGAR' AND elemento_tipo = 'resolucion'`); n != 1 {
		t.Fatal("la descarga del documento queda auditada")
	}

	// Sin antivirus disponible el documento queda pendiente y no se descarga hasta reanalizarlo.
	a.base.EjecutarSQL(t, `UPDATE resolucion SET documento_analisis = 'PENDIENTE' WHERE id = '`+res+`'`)
	rec = httptest.NewRecorder()
	a.h.ServeHTTP(rec, req.Clone(req.Context()))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "ARCHIVO_SIN_ANALIZAR") {
		t.Fatalf("documento pendiente: %d %s", rec.Code, rec.Body.String())
	}
	n, err := correccionpg.ReanalizarDocumentos(context.Background(), a.base.API, testutil.Cifrador(t), &antivirus.Simulado{}, 10)
	if err != nil || n != 1 {
		t.Fatalf("reanalizar: %d %v", n, err)
	}
	if a.contar(`SELECT count(*) FROM resolucion WHERE id = $1 AND documento_analisis = 'LIMPIO'`, res) != 1 {
		t.Fatal("tras reanalizar el documento queda limpio")
	}
}
