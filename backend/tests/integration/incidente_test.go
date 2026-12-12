package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	integridadcu "serums/backend/internal/integridad/casosdeuso"
	integridadpg "serums/backend/internal/integridad/postgres"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
	publicacionpg "serums/backend/internal/publicacion/postgres"
	"strings"
	"testing"

	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

// cerrado deja un proceso completo, cerrado y con su fila publicada en la copia pública.
func (a *api) cerrado() string {
	a.t.Helper()
	admin := testutil.Sesion(a.t, a.base.API, "admin1")
	id := testutil.ProcesoCompleto(a.t, a.base.API)
	if code, _, cuerpo := a.marcarListo(admin, id); code != http.StatusOK {
		a.t.Fatalf("cierre: %d %s", code, cuerpo)
	}
	_, publica, _ := testutil.Firmante(a.t).PEM()
	env := &publicacioncu.Enviador{Envios: publicacionpg.Envios{Pool: a.base.API}, Destino: a.publico, ClavePublica: publica}
	if err := env.EnviarPendientes(context.Background()); err != nil {
		a.t.Fatal(err)
	}
	return id
}

func (a *api) servicioIntegridad() *integridadcu.Servicio {
	return integridadpg.NuevoServicio(a.base.API, testutil.Cifrador(a.t), testutil.Firmante(a.t), a.publico, nil)
}

// alterarNota cambia una nota del padrón congelado fuera del sistema (superusuario).
func (a *api) alterarNota(id string) {
	a.base.EjecutarSQL(a.t, `UPDATE postulante_habilitado SET nota = 20 WHERE numero_documento = '90000001'
		AND carga_id = (SELECT carga_a_id FROM padron_version WHERE proceso_id = '`+id+`' AND estado = 'APROBADO')`)
}

// T112, T174: alteración detectada antes de un paso de no retorno, restauración desde el snapshot
// y resolución (RN-044 a RN-046, SC-015, FR-080).
func TestHistoria8IncidenteYRestauracionDesdeSnapshot(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := a.cerrado()
	a.alterarNota(id)

	err := a.servicioIntegridad().VerificarAntesDe(context.Background(), id, integridad.PasoAbrirInscripcion)
	var r *proceso.Rechazo
	if !errors.As(err, &r) || r.Codigo != "INTEGRIDAD_COMPROMETIDA" {
		t.Fatalf("el paso de no retorno no debe abrirse: %v", err)
	}
	_, p, _ := a.pedir(http.MethodGet, "/procesos/"+id, nil, auditor)
	if p["estado"] != proceso.IntegridadComprometida {
		t.Fatalf("estado del proceso: %v", p["estado"])
	}
	if n := a.contar(`SELECT count(*) FROM incidente WHERE proceso_id = $1 AND estado = 'ABIERTO' AND origen = 'PASO:ABRIR_INSCRIPCION'
		AND estado_proceso_previo = 'LISTO_PARA_CONVOCAR' AND elementos = '{PADRON}' AND length(evidencia) > 0`, id); n != 1 {
		t.Fatal("debe abrirse un incidente con su evidencia")
	}
	if n := a.contar(`SELECT count(*) FROM aviso WHERE proceso_id = $1`, id); n != 2 {
		t.Fatalf("avisos para el Aprobador y el Auditor: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM publicacion WHERE proceso_id = $1 AND tipo = 'INCIDENTE'`, id); n != 1 {
		t.Fatal("se encola la fila INCIDENTE")
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'INCIDENTE_DETECTAR' AND usuario = 'sistema'`); n != 1 {
		t.Fatal("el incidente lo registra el usuario sistema")
	}

	_, incs, _ := a.pedirLista(auditor, "/procesos/"+id+"/incidentes")
	inc := incs[0].(map[string]any)
	incID := inc["id"].(string)
	informe, _ := json.Marshal(inc["informe_impacto"])
	if !strings.Contains(string(informe), `"clave":"90000001|MEDICINA"`) || !strings.Contains(string(informe), "MODIFICAR") {
		t.Fatalf("el informe de impacto señala el registro alterado: %s", informe)
	}

	// Bloqueado: cualquier cambio da INTEGRIDAD_COMPROMETIDA.
	if code, m, _ := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin); code != http.StatusConflict || m["codigo"] != "INTEGRIDAD_COMPROMETIDA" {
		t.Fatalf("cambio con el proceso comprometido: %d %v", code, m)
	}
	// Avisos al iniciar sesión, y se pueden marcar como leídos (también el Auditor).
	_, avisos, _ := a.pedirLista(auditor, "/avisos")
	if len(avisos) != 1 {
		t.Fatalf("avisos del auditor: %v", avisos)
	}
	if code, _, _ := a.pedir(http.MethodPost, "/avisos/"+avisos[0].(map[string]any)["id"].(string)+"/leer", nil, auditor); code != http.StatusNoContent {
		t.Fatalf("marcar leído: %d", code)
	}
	if _, avisos, _ = a.pedirLista(auditor, "/avisos"); len(avisos) != 0 {
		t.Fatal("el aviso leído ya no aparece como no leído")
	}

	// Restaurar desde el snapshot.
	code, m, cuerpo := a.pedir(http.MethodPost, "/incidentes/"+incID+"/restaurar", nil, aprobador)
	if code != http.StatusOK || m["estado"] != "RESTAURADO" || m["fuente_restauracion"] != "SNAPSHOT" || m["restaurado_por"] != "aprobador1" {
		t.Fatalf("restaurar: %d %s", code, cuerpo)
	}
	_, p, _ = a.pedir(http.MethodGet, "/procesos/"+id, nil, auditor)
	if p["estado"] != proceso.ListoParaConvocar {
		t.Fatalf("el proceso vuelve a su estado previo: %v", p["estado"])
	}
	if n := a.contar(`SELECT count(*) FROM padron_version v JOIN carga c ON c.id = v.carga_a_id
		WHERE v.proceso_id = $1 AND v.estado = 'APROBADO' AND v.origen = 'RESTAURACION' AND c.origen = 'RESTAURACION'
		AND c.subido_por = 'sistema' AND c.incidente_id = $2 AND v.decidido_por = 'aprobador1'`, id, incID); n != 1 {
		t.Fatal("el padrón restaurado queda APROBADO sobre una carga técnica del sistema")
	}
	if n := a.contar(`SELECT count(*) FROM huella h2 JOIN huella h1 ON h1.proceso_id = h2.proceso_id AND h1.elemento = h2.elemento
		AND h1.cierre = 1 WHERE h2.proceso_id = $1 AND h2.cierre = 2 AND h2.valor = h1.valor AND h2.incidente_id = $2`, id, incID); n != 3 {
		t.Fatalf("el cierre 2 repite los valores publicados con el incidente: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM postulante_habilitado WHERE numero_documento = '90000001' AND nota = 20`); n != 1 {
		t.Fatal("la versión alterada se conserva como evidencia")
	}
	if n := a.contar(`SELECT count(*) FROM publicacion WHERE proceso_id = $1`, id); n != 2 {
		t.Fatalf("restaurar no publica una fila nueva: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'INCIDENTE_RESTAURAR' AND resultado = 'PERMITIDO'
		AND detalle->>'ordenado_por' = 'aprobador1' AND detalle->'versiones_restauradas' ? 'PADRON'`); n != 1 {
		t.Fatal("FR-080: la restauración queda auditada con la versión restaurada y quién la ordenó")
	}
	code, v, cuerpo := a.pedir(http.MethodPost, "/procesos/"+id+"/huellas/verificar", nil, auditor)
	if code != http.StatusOK || v["incidente_id"] != nil {
		t.Fatalf("tras restaurar, la verificación coincide: %d %s", code, cuerpo)
	}

	// Resolución.
	code, m, cuerpo = a.pedir(http.MethodPost, "/incidentes/"+incID+"/resolver",
		map[string]any{"resolucion_numero": "RD N.º 050-2026-DIGEP", "descripcion": "Se restauró el padrón publicado"}, aprobador)
	if code != http.StatusOK || m["estado"] != "RESUELTO" {
		t.Fatalf("resolver: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM publicacion WHERE proceso_id = $1 AND tipo = 'INCIDENTE_RESUELTO'
		AND contenido->>'resolucion' = 'RD N.º 050-2026-DIGEP'`, id); n != 1 {
		t.Fatal("se encola la fila INCIDENTE_RESUELTO")
	}
}

// T112: con el snapshot también alterado, restaura desde el archivo original de la carga aprobada.
func TestHistoria8RestauracionDesdeArchivoOriginal(t *testing.T) {
	a := nuevaAPI(t)
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := a.cerrado()
	a.alterarNota(id)
	a.base.EjecutarSQL(t, `ALTER TABLE huella DISABLE TRIGGER huella_inmutable;
		UPDATE huella SET snapshot = '\x00' WHERE proceso_id = '`+id+`' AND elemento = 'PADRON';
		ALTER TABLE huella ENABLE TRIGGER huella_inmutable`)
	_, incidente, err := a.servicioIntegridad().Verificar(context.Background(), id, integridad.OrigenManual, testutil.EntradaSistema())
	if err != nil || incidente == nil {
		t.Fatalf("verificar: %v", err)
	}
	code, m, cuerpo := a.pedir(http.MethodPost, "/incidentes/"+*incidente+"/restaurar", nil, aprobador)
	if code != http.StatusOK || m["fuente_restauracion"] != "ARCHIVO_ORIGINAL" {
		t.Fatalf("restaurar desde el archivo original: %d %s", code, cuerpo)
	}
	if _, inc, err := a.servicioIntegridad().Verificar(context.Background(), id, integridad.OrigenManual, testutil.EntradaSistema()); err != nil || inc != nil {
		t.Fatalf("tras restaurar, la verificación coincide: %v %v", err, inc)
	}
}

// T112: sin ninguna fuente válida, el incidente espera una resolución.
func TestHistoria8SinFuenteValida(t *testing.T) {
	a := nuevaAPI(t)
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	id := a.cerrado()
	// La configuración no viene de un archivo: si se alteran los datos y el snapshot, no hay fuente.
	a.base.EjecutarSQL(t, `UPDATE regla_proceso SET valor = '99' WHERE clave = 'tiempo_turno_segundos';
		ALTER TABLE huella DISABLE TRIGGER huella_inmutable;
		UPDATE huella SET snapshot = '\x00' WHERE proceso_id = '`+id+`' AND elemento = 'CONFIGURACION';
		ALTER TABLE huella ENABLE TRIGGER huella_inmutable`)
	_, incidente, err := a.servicioIntegridad().Verificar(context.Background(), id, integridad.OrigenPeriodica, testutil.EntradaSistema())
	if err != nil || incidente == nil {
		t.Fatalf("verificar: %v", err)
	}
	code, m, _ := a.pedir(http.MethodPost, "/incidentes/"+*incidente+"/restaurar", nil, aprobador)
	if code != http.StatusConflict || m["codigo"] != "SIN_FUENTE_VALIDA" {
		t.Fatalf("sin fuente válida: %d %v", code, m)
	}
	if n := a.contar(`SELECT count(*) FROM incidente WHERE id = $1 AND estado = 'ESPERANDO_RESOLUCION'`, *incidente); n != 1 {
		t.Fatal("el incidente queda esperando una resolución")
	}
	code, m, _ = a.pedir(http.MethodPost, "/incidentes/"+*incidente+"/resolver",
		map[string]any{"resolucion_numero": "RD 051-2026", "descripcion": "Restauración manual desde el respaldo"}, aprobador)
	if code != http.StatusOK || m["estado"] != "RESUELTO" {
		t.Fatalf("resolver: %d %v", code, m)
	}
}
