package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serums/backend/internal/acceso"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
)

type sesionesMock map[string]*acceso.Sesion

func (s sesionesMock) Obtener(_ context.Context, id string) (*acceso.Sesion, error) {
	return s[id], nil
}
func (s sesionesMock) Crear(context.Context, acceso.Sesion, []byte, time.Duration) (string, *acceso.Sesion, error) {
	return "", nil, nil
}
func (s sesionesMock) Borrar(context.Context, string) error                        { return nil }
func (s sesionesMock) GuardarInicio(context.Context, string, string, string) error { return nil }
func (s sesionesMock) TomarInicio(context.Context, string) (string, string, bool, error) {
	return "", "", false, nil
}
func (s sesionesMock) Auditar(context.Context, auditoria.Entrada) error { return nil }
func (s sesionesMock) AlCerrarSesion(func(context.Context, []byte))     {}

type idemMock struct{}

func (idemMock) Buscar(context.Context, string, string) (*RespuestaGuardada, error) {
	return nil, nil
}
func (idemMock) Guardar(context.Context, string, string, RespuestaGuardada) error {
	return nil
}

type procMock struct{ err error }

func (p procMock) Obtener(context.Context, string) (*proceso.Proceso, error) {
	if p.err != nil {
		return nil, p.err
	}
	return &proceso.Proceso{Version: 2, Estado: proceso.ListoParaConvocar}, nil
}

type verifMock struct{}

func (verifMock) Verificar(context.Context, string, string, auditoria.Entrada) ([]integridad.Resultado, *string, error) {
	pub := "ok"
	return []integridad.Resultado{
		{Elemento: proceso.ElementoConfiguracion, Coincide: true, Publicada: &pub},
		{Elemento: proceso.ElementoOferta, Coincide: true, Publicada: &pub},
		{Elemento: proceso.ElementoPadron, Coincide: true, Publicada: &pub},
	}, nil, nil
}

type aperturaMock struct{ err error }

func (a *aperturaMock) FechaApertura(context.Context, string) (*time.Time, error) {
	if a.err != nil {
		return nil, a.err
	}
	now := time.Now().UTC()
	return &now, nil
}
func (a *aperturaMock) Abrir(_ context.Context, id string, v int, _ auditoria.Entrada) (casosdeuso.Apertura, error) {
	if a.err != nil {
		return casosdeuso.Apertura{}, a.err
	}
	return casosdeuso.Apertura{ProcesoID: id, Version: v + 1, AbiertaEn: time.Now().UTC().Format(time.RFC3339)}, nil
}

type postulanteMock struct {
	err      error
	borrador casosdeuso.Borrador
}

func (p *postulanteMock) MisProcesos(context.Context, string) ([]casosdeuso.ProcesoParaRevision, error) {
	return []casosdeuso.ProcesoParaRevision{}, p.err
}
func (p *postulanteMock) Perfil(context.Context, string, string) (casosdeuso.Perfil, error) {
	if p.err != nil {
		return casosdeuso.Perfil{}, p.err
	}
	return casosdeuso.Perfil{Nombre: "Ana", Profesiones: []string{"MEDICINA"}}, nil
}
func (p *postulanteMock) Borrador(context.Context, string, string) (casosdeuso.Borrador, error) {
	if p.err != nil {
		return casosdeuso.Borrador{}, p.err
	}
	return p.borrador, nil
}
func (p *postulanteMock) Guardar(context.Context, string, string, casosdeuso.Datos, int, string) (casosdeuso.Borrador, error) {
	if p.err != nil {
		return casosdeuso.Borrador{}, p.err
	}
	return p.borrador, nil
}

type docMock struct{ err error }

func (d *docMock) VerificarTitular(context.Context, casosdeuso.AccionExpediente) error { return nil }
func (d *docMock) GuardarArchivo(_ context.Context, _ casosdeuso.AccionExpediente, tipo string, _ []byte) (casosdeuso.Archivo, int, error) {
	if d.err != nil {
		return casosdeuso.Archivo{}, 0, d.err
	}
	return casosdeuso.Archivo{ID: "6f1c1b7e-0000-4000-8000-000000000001", Tipo: tipo, Estado: "VALIDADO"}, 2, nil
}
func (d *docMock) Subsanar(context.Context, casosdeuso.AccionExpediente, []string) (casosdeuso.Recepcion, int, error) {
	if d.err != nil {
		return casosdeuso.Recepcion{}, 0, d.err
	}
	return casosdeuso.Recepcion{ID: "c2", Instante: time.Now().UTC(), Clase: "CONSTANCIA"}, 5, nil
}
func (d *docMock) Confirmar(context.Context, casosdeuso.AccionExpediente, casosdeuso.Confirmacion) (casosdeuso.Recepcion, int, error) {
	if d.err != nil {
		return casosdeuso.Recepcion{}, 0, d.err
	}
	return casosdeuso.Recepcion{ID: "c1", Instante: time.Now().UTC(), Clase: "CARGO"}, 3, nil
}
func (d *docMock) Cargo(context.Context, casosdeuso.AccionExpediente, string) ([]byte, error) {
	if d.err != nil {
		return nil, d.err
	}
	return []byte("%PDF-1.4 cargo"), nil
}
func (d *docMock) Archivo(context.Context, casosdeuso.AccionExpediente, string, bool, bool) ([]byte, error) {
	if d.err != nil {
		return nil, d.err
	}
	return []byte("%PDF-1.4 archivo"), nil
}

type revMock struct{ err error }

func (r *revMock) Resumen(context.Context, string) (casosdeuso.ResumenRevision, error) {
	if r.err != nil {
		return casosdeuso.ResumenRevision{}, r.err
	}
	return casosdeuso.ResumenRevision{InscripcionTerminada: true}, nil
}
func (r *revMock) Cerrar(context.Context, casosdeuso.AccionExpediente) (casosdeuso.Cierre, error) {
	if r.err != nil {
		return casosdeuso.Cierre{}, r.err
	}
	return casosdeuso.Cierre{ID: "ent-1", Version: 2, Inscritos: 1, Aptos: 1}, nil
}
func (r *revMock) MisProcesos(context.Context, string) ([]casosdeuso.ProcesoParaRevision, error) {
	if r.err != nil {
		return nil, r.err
	}
	return []casosdeuso.ProcesoParaRevision{{ID: "p1", Nombre: "2026-II"}}, nil
}
func (r *revMock) Bandeja(context.Context, string, string, bool, string, string) (casosdeuso.Bandeja, error) {
	if r.err != nil {
		return casosdeuso.Bandeja{}, r.err
	}
	return casosdeuso.Bandeja{Items: []casosdeuso.EntradaBandeja{{Expediente: "e1", Estado: "INSCRITO", Version: "2"}}}, nil
}
func (r *revMock) Detalle(context.Context, casosdeuso.AccionExpediente) (casosdeuso.DetalleRevision, error) {
	if r.err != nil {
		return casosdeuso.DetalleRevision{}, r.err
	}
	return casosdeuso.DetalleRevision{ID: "e1", Version: 3}, nil
}
func (r *revMock) RegistrarRevision(context.Context, casosdeuso.AccionExpediente, casosdeuso.Revision) error {
	return r.err
}
func (r *revMock) Devolver(context.Context, casosdeuso.AccionExpediente) error { return r.err }
func (r *revMock) Dictaminar(context.Context, casosdeuso.AccionExpediente, casosdeuso.Decision) error {
	return r.err
}
func (r *revMock) Reasignar(context.Context, casosdeuso.AccionExpediente, casosdeuso.Reasignacion) (casosdeuso.EntradaBandeja, error) {
	if r.err != nil {
		return casosdeuso.EntradaBandeja{}, r.err
	}
	return casosdeuso.EntradaBandeja{Expediente: "e1", Revisor: "rev2", Version: "4"}, nil
}

func TestRutasHTTPInscripcion003(t *testing.T) {
	sesiones := sesionesMock{
		"s-admin": {Usuario: "admin1", Roles: []string{acceso.RolAdministrador}, CSRF: "csrf-a"},
		"s-post":  {Usuario: "post1", Roles: []string{acceso.RolPostulante}, CSRF: "csrf-p"},
		"s-rev":   {Usuario: "rev1", Roles: []string{acceso.RolRevisor}, CSRF: "csrf-r"},
	}
	apRepo := &aperturaMock{}
	rec := casosdeuso.Recepcion{ID: "c1", Instante: time.Now().UTC(), Clase: "CARGO"}
	constancia := casosdeuso.Recepcion{ID: "c2", Instante: time.Now().UTC(), Clase: "CONSTANCIA"}
	postRepo := &postulanteMock{
		borrador: casosdeuso.Borrador{
			ID: "e1", Version: 2,
			Datos:              casosdeuso.Datos{Profesion: "MEDICINA", Correo: "a@b.pe", Paso: 2},
			Recepcion:          &rec,
			Constancia:         &constancia,
			Observaciones:      []casosdeuso.Revision{{Documento: "d1", Decision: "OBSERVADO", Explicacion: "x"}},
			Dictamen:           casosdeuso.Decision{Resultado: "APTO", PPP: "15.5000", Causal: "NINGUNA"},
			VentanaSubsanacion: &inscripcion.Periodo{Inicio: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC), Fin: time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)},
			PuedeSubsanar:      true,
			Reemplazos:         []casosdeuso.Archivo{{ID: "d2", Tipo: "PPP"}},
		},
	}
	dRepo := &docMock{}
	rRepo := &revMock{}

	h, err := NuevoServidor(Dependencias{
		Config: ConfigPrueba(),
		Servicios: Servicios{
			Sesiones:     sesiones,
			Idempotencia: idemMock{},
		},
		Extensiones: []func(*Servidor){
			func(s *Servidor) {
				RegistrarAperturaInscripcion(s, casosdeuso.Aperturas{Procesos: procMock{}, Verificador: verifMock{}, Repo: apRepo})
				RegistrarPostulantes(s, casosdeuso.Postulantes{Repo: postRepo})
				RegistrarDocumentosInscripcion(s, casosdeuso.Documentos{
					Repo:       dRepo,
					Escaner:    &antivirus.Simulado{},
					ValidarPDF: func(context.Context, []byte) error { return nil },
				})
				RegistrarRevisionInscripcion(s, casosdeuso.Revisores{Repo: rRepo})
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	pedir := func(metodo, ruta, sid, csrf, body, ct string, headers ...string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(metodo, Prefijo+ruta, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: accesoweb.NombreCookie, Value: sid})
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}

	pid := "6f1c1b7e-0000-4000-8000-000000000001"
	eid := "6f1c1b7e-0000-4000-8000-000000000002"
	u1 := "6f1c1b7e-0000-4000-8000-000000000011"
	u2 := "6f1c1b7e-0000-4000-8000-000000000012"

	// 1. Apertura (GET/POST + errores)
	if w := pedir("GET", "/procesos/"+pid+"/inscripcion/apertura", "s-admin", "", "", ""); w.Code != 200 {
		t.Fatalf("GET apertura: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("POST", "/procesos/"+pid+"/inscripcion/apertura", "s-admin", "csrf-a", "", ""); w.Code != 412 {
		t.Fatalf("POST apertura sin If-Match: %d", w.Code)
	}
	if w := pedir("POST", "/procesos/"+pid+"/inscripcion/apertura", "s-admin", "csrf-a", "", "", "If-Match", `"2"`); w.Code != 400 {
		t.Fatalf("POST apertura sin Idempotency-Key: %d", w.Code)
	}
	if w := pedir("POST", "/procesos/"+pid+"/inscripcion/apertura", "s-admin", "csrf-a", "", "", "If-Match", `"2"`, "Idempotency-Key", "k1"); w.Code != 200 {
		t.Fatalf("POST apertura ok: %d %s", w.Code, w.Body.String())
	}
	apRepo.err = errors.New("fallo")
	if w := pedir("GET", "/procesos/"+pid+"/inscripcion/apertura", "s-admin", "", "", ""); w.Code != 500 {
		t.Fatalf("GET apertura err: %d", w.Code)
	}
	if w := pedir("POST", "/procesos/"+pid+"/inscripcion/apertura", "s-admin", "csrf-a", "", "", "If-Match", `"2"`, "Idempotency-Key", "k2"); w.Code != 500 {
		t.Fatalf("POST apertura err: %d", w.Code)
	}
	apRepo.err = nil

	// 2. Postulante: perfil, borrador GET/PUT + errores
	if w := pedir("GET", "/inscripcion/mis-procesos", "s-post", "", "", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := pedir("GET", "/procesos/"+pid+"/inscripcion/perfil", "s-post", "", "", ""); w.Code != 200 {
		t.Fatalf("GET perfil: %d", w.Code)
	}
	if w := pedir("GET", "/procesos/"+pid+"/mi-expediente", "s-post", "", "", ""); w.Code != 200 {
		t.Fatalf("GET borrador: %d", w.Code)
	}
	if w := pedir("PUT", "/procesos/"+pid+"/mi-expediente", "s-post", "csrf-p", `{"profesion":"MEDICINA","paso":1}`, "application/json"); w.Code != 412 {
		t.Fatalf("PUT borrador sin precondición: %d", w.Code)
	}
	if w := pedir("PUT", "/procesos/"+pid+"/mi-expediente", "s-post", "csrf-p", `{mal`, "application/json", "If-None-Match", "*"); w.Code != 400 {
		t.Fatalf("PUT borrador JSON malo: %d", w.Code)
	}
	if w := pedir("PUT", "/procesos/"+pid+"/mi-expediente", "s-post", "csrf-p", `{"profesion":"MEDICINA","paso":2}`, "application/json", "If-Match", `"2"`, "Idempotency-Key", "kb1"); w.Code != 200 {
		t.Fatalf("PUT borrador ok: %d %s", w.Code, w.Body.String())
	}
	postRepo.err = casosdeuso.SinBorrador()
	if w := pedir("GET", "/inscripcion/mis-procesos", "s-post", "", "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := pedir("GET", "/procesos/"+pid+"/inscripcion/perfil", "s-post", "", "", ""); w.Code != 404 {
		t.Fatalf("GET perfil err: %d", w.Code)
	}
	if w := pedir("GET", "/procesos/"+pid+"/mi-expediente", "s-post", "", "", ""); w.Code != 404 {
		t.Fatalf("GET borrador err: %d", w.Code)
	}
	if w := pedir("PUT", "/procesos/"+pid+"/mi-expediente", "s-post", "csrf-p", `{"profesion":"MEDICINA","paso":2}`, "application/json", "If-None-Match", "*", "Idempotency-Key", "kb2"); w.Code != 404 {
		t.Fatalf("PUT borrador err: %d", w.Code)
	}
	postRepo.err = nil

	// 3. Documentos: archivos, PDF PUT, confirmación, subsanación, cargos + errores 503
	baseExp := "/procesos/" + pid + "/expedientes/" + eid
	if w := pedir("GET", baseExp+"/archivos/"+u1, "s-post", "", "", ""); w.Code != 200 || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("GET archivo: %d", w.Code)
	}
	if w := pedir("PUT", baseExp+"/documentos/COLEGIATURA", "s-post", "csrf-p", "x", "text/plain", "If-Match", `"1"`, "Idempotency-Key", "kd1"); w.Code != 415 {
		t.Fatalf("PUT pdf tipo inválido: %d", w.Code)
	}
	if w := pedir("PUT", baseExp+"/documentos/COLEGIATURA", "s-post", "csrf-p", "%PDF-1.7", "application/pdf", "If-Match", `"1"`, "Idempotency-Key", "kd2"); w.Code != 200 {
		t.Fatalf("PUT pdf ok: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("PUT", baseExp+"/documentos/COLEGIATURA", "s-post", "csrf-p", "%PDF-1.7", "application/pdf", "If-Match", `"1"`); w.Code != 400 {
		t.Fatalf("PUT pdf sin Idempotency-Key: %d", w.Code)
	}
	if w := pedir("POST", baseExp+"/confirmacion", "s-post", "csrf-p", `{"declaracion":true,"autorizaNotificacionCorreo":true,"documentos":["`+u1+`","`+u2+`"]}`, "application/json", "If-Match", `"2"`, "Idempotency-Key", "kc1"); w.Code != 200 {
		t.Fatalf("POST confirmacion: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("POST", baseExp+"/subsanacion", "s-post", "csrf-p", `{"documentos":["`+u1+`"]}`, "application/json", "If-Match", `"3"`, "Idempotency-Key", "ks1"); w.Code != 200 {
		t.Fatalf("POST subsanacion: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("GET", baseExp+"/cargos/c1", "s-post", "", "", ""); w.Code != 200 {
		t.Fatalf("GET cargo: %d", w.Code)
	}
	for _, errCaso := range []error{antivirus.ErrNoDisponible, casosdeuso.ErrCustodia, casosdeuso.ErrFirma} {
		dRepo.err = errCaso
		if w := pedir("POST", baseExp+"/subsanacion", "s-post", "csrf-p", `{"documentos":["`+u1+`"]}`, "application/json", "If-Match", `"3"`, "Idempotency-Key", "ks-err"); w.Code != 503 {
			t.Fatalf("esperaba 503 para %v, obtuve %d", errCaso, w.Code)
		}
	}
	if w := pedir("GET", baseExp+"/archivos/"+u1, "s-post", "", "", ""); w.Code != 503 {
		t.Fatalf("GET archivo err: %d", w.Code)
	}
	if w := pedir("GET", baseExp+"/cargos/c1", "s-post", "", "", ""); w.Code != 503 {
		t.Fatalf("GET cargo err: %d", w.Code)
	}
	if w := pedir("PUT", baseExp+"/documentos/COLEGIATURA", "s-post", "csrf-p", "%PDF-1.7", "application/pdf", "If-Match", `"1"`, "Idempotency-Key", "kd-err"); w.Code != 503 {
		t.Fatalf("PUT pdf err: %d", w.Code)
	}
	if w := pedir("POST", baseExp+"/confirmacion", "s-post", "csrf-p", `{"declaracion":true,"autorizaNotificacionCorreo":true,"documentos":["`+u1+`","`+u2+`"]}`, "application/json", "If-Match", `"2"`, "Idempotency-Key", "kc-err"); w.Code != 503 {
		t.Fatalf("POST confirmacion err: %d", w.Code)
	}
	dRepo.err = nil
	if w := pedir("POST", baseExp+"/confirmacion", "s-post", "csrf-p", `{mal`, "application/json", "If-Match", `"2"`, "Idempotency-Key", "kc-mal"); w.Code != 400 {
		t.Fatalf("POST confirmacion JSON malo: %d", w.Code)
	}
	if w := pedir("POST", baseExp+"/subsanacion", "s-post", "csrf-p", `{mal`, "application/json", "If-Match", `"3"`, "Idempotency-Key", "ks-mal"); w.Code != 400 {
		t.Fatalf("POST subsanacion JSON malo: %d", w.Code)
	}
	if w := pedir("POST", baseExp+"/confirmacion", "s-post", "csrf-p", `{}`, "application/json"); w.Code != 412 {
		t.Fatalf("POST confirmacion sin If-Match: %d", w.Code)
	}

	// 4. Revisión y cierre
	if w := pedir("GET", "/procesos/"+pid+"/inscripcion/cierre-revision", "s-admin", "", "", ""); w.Code != 200 {
		t.Fatalf("GET cierre-revision: %d", w.Code)
	}
	if w := pedir("POST", "/procesos/"+pid+"/inscripcion/cierre-revision", "s-admin", "csrf-a", "", "", "If-Match", `"2"`, "Idempotency-Key", "kcr1"); w.Code != 200 {
		t.Fatalf("POST cierre-revision: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("GET", "/inscripcion/revision/mis-procesos", "s-rev", "", "", ""); w.Code != 200 {
		t.Fatalf("GET mis-procesos: %d", w.Code)
	}
	if w := pedir("GET", "/procesos/"+pid+"/expedientes?estado=INSCRITO", "s-rev", "", "", ""); w.Code != 200 {
		t.Fatalf("GET bandeja: %d", w.Code)
	}
	if w := pedir("GET", baseExp, "s-rev", "", "", ""); w.Code != 200 {
		t.Fatalf("GET detalle: %d", w.Code)
	}
	if w := pedir("PUT", baseExp+"/revision", "s-rev", "csrf-r", `{"documentoId":"`+u1+`","decision":"CONFORME"}`, "application/json", "If-Match", `"3"`, "Idempotency-Key", "kr1"); w.Code != 200 {
		t.Fatalf("PUT revision: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("POST", baseExp+"/devolucion", "s-rev", "csrf-r", "", "", "If-Match", `"3"`, "Idempotency-Key", "kdev1"); w.Code != 200 {
		t.Fatalf("POST devolucion: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("POST", baseExp+"/dictamen", "s-rev", "csrf-r", `{"resultado":"APTO","ppp":"15.5000"}`, "application/json", "If-Match", `"3"`, "Idempotency-Key", "kdic1"); w.Code != 200 {
		t.Fatalf("POST dictamen: %d %s", w.Code, w.Body.String())
	}
	if w := pedir("POST", baseExp+"/reasignacion", "s-admin", "csrf-a", `{"revisorId":"rev2","motivo":"carga"}`, "application/json", "If-Match", `"3"`, "Idempotency-Key", "krea1"); w.Code != 200 {
		t.Fatalf("POST reasignacion: %d %s", w.Code, w.Body.String())
	}
	rRepo.err = errors.New("fallo")
	if w := pedir("GET", "/procesos/"+pid+"/inscripcion/cierre-revision", "s-admin", "", "", ""); w.Code != 500 {
		t.Fatalf("GET cierre err: %d", w.Code)
	}
	if w := pedir("GET", "/inscripcion/revision/mis-procesos", "s-rev", "", "", ""); w.Code != 500 {
		t.Fatalf("GET mis-procesos err: %d", w.Code)
	}
	if w := pedir("GET", "/procesos/"+pid+"/expedientes", "s-rev", "", "", ""); w.Code != 500 {
		t.Fatalf("GET bandeja err: %d", w.Code)
	}
	if w := pedir("GET", baseExp, "s-rev", "", "", ""); w.Code != 500 {
		t.Fatalf("GET detalle err: %d", w.Code)
	}
}
