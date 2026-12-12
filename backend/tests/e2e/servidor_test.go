// Package e2e levanta la API real para las pruebas de extremo a extremo con Playwright (T161).
//
// No es una prueba: TestServidorE2E solo corre con E2E_SERVIDOR=1 y queda escuchando hasta que
// Playwright la detiene. Usa la API completa sobre PostgreSQL 17 real (testcontainers) con los
// datos sintéticos de gendatos. Lo único que reemplaza es Keycloak: la ruta de prueba
// /api/v1/e2e/sesion abre la sesión de un usuario de testutil.Usuarios. Ese código vive en tests/
// y nunca entra en el binario de producción (cmd/api).
package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"serums/backend/internal/composicion"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
	publicacionpg "serums/backend/internal/publicacion/postgres"
	"strconv"
	"strings"
	"testing"
	"time"

	esquema "serums/backend/db"
	"serums/backend/internal/acceso"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/gendatos"
	"serums/backend/internal/httpapi"
	ofertacu "serums/backend/internal/oferta/casosdeuso"
	ofertapg "serums/backend/internal/oferta/postgres"
	padroncu "serums/backend/internal/padron/casosdeuso"
	padronpg "serums/backend/internal/padron/postgres"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

func TestServidorE2E(t *testing.T) {
	if os.Getenv("E2E_SERVIDOR") != "1" {
		t.Skip("solo para Playwright: defina E2E_SERVIDOR=1")
	}
	datos := os.Getenv("E2E_DATOS")
	if datos == "" {
		t.Fatal("defina E2E_DATOS con la carpeta de los datos sintéticos")
	}
	// Volúmenes pequeños: el rendimiento lo miden las pruebas de integración (SC-002, SC-003).
	if _, err := gendatos.Generar(gendatos.Opciones{Semilla: 2026, Proceso: "2026-II", Oferta: 60, ErroresOferta: 5,
		Padron: 80, ErroresPadron: 5, Salida: datos}, esquema.Semillas); err != nil {
		t.Fatalf("generar datos: %v", err)
	}

	base := testutil.Postgres(t)
	publico := &testutil.DestinoMemoria{}
	firmante := testutil.Firmante(t)
	_, clavePublica, _ := firmante.PEM()
	enviador := &publicacioncu.Enviador{Envios: publicacionpg.Envios{Pool: base.API}, Destino: publico, ClavePublica: clavePublica}
	api, err := composicion.NuevoServidor(composicion.Dependencias{
		Pool: base.API, Cifrador: testutil.Cifrador(t), Config: httpapi.ConfigPrueba(),
		Firmante: firmante, Publico: publico, Antivirus: &antivirus.Simulado{},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := &prueba{t: t, base: base, api: api, publico: publico, enviador: enviador}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/e2e/sesion", p.sesion)
	mux.HandleFunc("POST /api/v1/e2e/proceso-cerrado", p.procesoCerrado)
	mux.HandleFunc("POST /api/v1/e2e/proceso-configurado", func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Anio    int    `json:"anio"`
			Periodo string `json:"periodo"`
		}
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			responder(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		id := testutil.ProcesoConfigurado(t, base.API, c.Anio, c.Periodo)
		responder(w, http.StatusCreated, map[string]string{"id": id, "nombre": strconv.Itoa(c.Anio) + "-" + c.Periodo})
	})
	mux.HandleFunc("POST /api/v1/e2e/alterar-nota", p.alterarNota)
	mux.HandleFunc("GET /api/v1/e2e/publico", p.leerPublico)
	// Escenario 40: simula 16 minutos sin actividad en todas las sesiones abiertas (RNF-22).
	mux.HandleFunc("POST /api/v1/e2e/inactividad", func(w http.ResponseWriter, r *http.Request) {
		if _, err := p.base.Duenio.Exec(r.Context(), `UPDATE sesion SET ultimo_uso = now() - interval '16 minutes'`); err != nil {
			fallar(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/v1/e2e/configuracion-ejemplo", func(w http.ResponseWriter, _ *http.Request) {
		responder(w, http.StatusOK, proceso.ConfiguracionDeEjemplo())
	})
	mux.Handle("/", api)

	puerto := os.Getenv("E2E_PUERTO")
	if puerto == "" {
		puerto = "8080"
	}
	srv := &http.Server{Addr: "127.0.0.1:" + puerto, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt)
	defer detener()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	t.Logf("servidor e2e en http://%s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		t.Fatal(err)
	}
}

type prueba struct {
	t        *testing.T
	base     *testutil.BaseDePrueba
	api      http.Handler
	publico  *testutil.DestinoMemoria
	enviador *publicacioncu.Enviador
}

func responder(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fallar(w http.ResponseWriter, err error) {
	responder(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// sesion abre la sesión del usuario de prueba pedido y devuelve la cookie que pondría el BFF.
func (p *prueba) sesion(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Usuario string `json:"usuario"`
	}
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responder(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if _, ok := testutil.Usuarios[c.Usuario]; !ok {
		responder(w, http.StatusBadRequest, map[string]string{"error": "usuario de prueba desconocido"})
		return
	}
	// Playwright pone la cookie en el navegador con el nombre y el valor que devuelve.
	s := testutil.Sesion(p.t, p.base.API, c.Usuario)
	responder(w, http.StatusOK, map[string]string{"nombre": accesoweb.NombreCookie, "valor": s.Cookie.Value})
}

// procesoCerrado deja un proceso con oferta y padrón aprobados (padrón mínimo de testutil) y lo
// marca como listo para convocar por la API, para empezar la corrección y la integridad.
func (p *prueba) procesoCerrado(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Anio    int    `json:"anio"`
		Periodo string `json:"periodo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responder(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ctx := r.Context()
	nombre := strconv.Itoa(c.Anio) + "-" + c.Periodo
	id := testutil.ProcesoConfigurado(p.t, p.base.API, c.Anio, c.Periodo)
	e := auditoria.Entrada{Usuario: "admin1", Rol: acceso.RolAdministrador, IP: "127.0.0.1"}
	ea := auditoria.Entrada{Usuario: "aprobador1", Rol: acceso.RolAprobador, IP: "127.0.0.1"}

	contenido := []byte(strings.ReplaceAll(string(testutil.Leer(p.t, testutil.Testdata("oferta_tildes.csv"))), "2026-II", nombre))
	res, err := ofertapg.NuevoServicio(p.base.API, testutil.Cifrador(p.t), nil).Cargar(ctx, ofertacu.Entrada{ProcesoID: id,
		VersionVista: testutil.VersionProceso(p.t, p.base.API, id), NombreArchivo: "oferta.csv", Contenido: contenido,
		Tamano: int64(len(contenido)), Auditoria: e})
	if err != nil || !res.Aceptada() {
		fallar(w, errors.Join(err, errors.New("cargar la oferta")))
		return
	}
	if _, err := ofertapg.NuevoServicio(p.base.API, nil, nil).Aprobar(ctx, id, *res.VersionID, "RD 001-"+nombre, ea); err != nil {
		fallar(w, err)
		return
	}

	padronCSV := strings.ReplaceAll(testutil.PadronMinimo, "2026-II", nombre)
	s := padronpg.NuevoServicio(p.base.API, testutil.Cifrador(p.t), nil)
	var version string
	for _, u := range []string{"admin1", "admin2"} {
		eu := auditoria.Entrada{Usuario: u, Rol: acceso.RolAdministrador, IP: "127.0.0.1"}
		q := testutil.Usuarios[u]
		rp, err := s.Cargar(ctx, padroncu.Entrada{ProcesoID: id, VersionVista: testutil.VersionProceso(p.t, p.base.API, id),
			NombreArchivo: "padron.csv", Contenido: []byte(padronCSV), Tamano: int64(len(padronCSV)), Auditoria: eu,
			Quien: quien(u, q)})
		if err != nil || !rp.Aceptada() {
			fallar(w, errors.Join(err, errors.New("cargar el padrón")))
			return
		}
		version = rp.PadronVersion.(*padroncu.VersionJSON).ID
	}
	if _, err := s.Aprobar(ctx, id, version, ea, quien("aprobador1", testutil.Usuarios["aprobador1"])); err != nil {
		fallar(w, err)
		return
	}

	// El cierre va por la API, como lo haría el Administrador funcional.
	admin := testutil.Sesion(p.t, p.base.API, "admin1")
	req := httptest.NewRequest(http.MethodPost, httpapi.Prefijo+"/procesos/"+id+"/listo-para-convocar", nil)
	req.Header.Set("If-Match", strconv.Itoa(testutil.VersionProceso(p.t, p.base.API, id)))
	admin.Preparar(req)
	rec := httptest.NewRecorder()
	p.api.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		fallar(w, errors.New("cierre: "+rec.Body.String()))
		return
	}
	if err := p.enviador.EnviarPendientes(ctx); err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusCreated, map[string]string{"id": id, "nombre": nombre})
}

// alterarNota cambia una nota del padrón congelado fuera del sistema, como un superusuario de la
// base (escenario 32).
func (p *prueba) alterarNota(w http.ResponseWriter, r *http.Request) {
	var c struct {
		ProcesoID string `json:"proceso_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responder(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if _, err := p.base.Duenio.Exec(r.Context(), `UPDATE postulante_habilitado SET nota = 20
		WHERE numero_documento = '90000001'
		AND carga_id = (SELECT carga_a_id FROM padron_version WHERE proceso_id = $1 AND estado = 'APROBADO')`, c.ProcesoID); err != nil {
		fallar(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// leerPublico envía las filas pendientes y devuelve un archivo de la página pública (en memoria).
func (p *prueba) leerPublico(w http.ResponseWriter, r *http.Request) {
	if err := p.enviador.EnviarPendientes(r.Context()); err != nil {
		fallar(w, err)
		return
	}
	b, err := p.publico.Leer(r.Context(), r.URL.Query().Get("ruta"))
	if err != nil {
		responder(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(b)
}

func quien(usuario string, u testutil.UsuarioPrueba) carga.Quien {
	return carga.Quien{Usuario: usuario, Roles: u.Roles, InstitucionID: u.InstitucionID}
}
