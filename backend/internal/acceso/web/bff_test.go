package web_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/jackc/pgx/v5/pgxpool"

	accesopg "serums/backend/internal/acceso/postgres"
	"serums/backend/internal/acceso/web"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/tests/testutil"
)

// proveedorFalso es un proveedor OIDC mínimo: descubrimiento, JWKS y token con PKCE.
type proveedorFalso struct {
	srv   *httptest.Server
	clave *rsa.PrivateKey

	mu       sync.Mutex
	desafios map[string]string // code → code_challenge
	nonces   map[string]string // code → nonce que irá en el id_token
	extra    map[string]any    // claims que reemplazan a los del id_token (nil borra el claim)
	invalido bool              // entrega un id_token que no es un JWT

	cierres     []url.Values // formularios recibidos en el cierre de sesión del proveedor
	fallaCierre bool         // el cierre de sesión del proveedor responde 500
}

// cierresRecibidos devuelve una copia de los cierres de sesión que recibió el proveedor.
func (p *proveedorFalso) cierresRecibidos() []url.Values {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]url.Values(nil), p.cierres...)
}

func nuevoProveedor(t *testing.T) *proveedorFalso {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &proveedorFalso{clave: clave, desafios: map[string]string{}, nonces: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                p.srv.URL,
			"authorization_endpoint":                p.srv.URL + "/auth",
			"token_endpoint":                        p.srv.URL + "/token",
			"jwks_uri":                              p.srv.URL + "/jwks",
			"end_session_endpoint":                  p.srv.URL + "/logout",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
			{Key: &p.clave.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"},
		}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		code := r.PostForm.Get("code")
		p.mu.Lock()
		desafio, okCode := p.desafios[code]
		nonce := p.nonces[code]
		extra, invalido := p.extra, p.invalido
		p.mu.Unlock()
		suma := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !okCode || base64.RawURLEncoding.EncodeToString(suma[:]) != desafio {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		claims := map[string]any{
			"iss": p.srv.URL, "aud": "serums-bff", "sub": "u-1",
			"preferred_username": "admin1", "name": "Admin Uno",
			"roles": []string{"administrador_funcional"}, "nonce": nonce,
			"iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
		}
		for k, v := range extra {
			if v == nil {
				delete(claims, k)
			} else {
				claims[k] = v
			}
		}
		idToken := p.firmar(t, claims)
		if invalido {
			idToken = "esto.no.es-un-jwt"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "acceso-secreto-xyz", "token_type": "Bearer",
			"refresh_token": "refresco-secreto-xyz", "expires_in": 300, "id_token": idToken,
		})
	})
	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		p.mu.Lock()
		p.cierres = append(p.cierres, r.PostForm)
		falla := p.fallaCierre
		p.mu.Unlock()
		if falla {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	return p
}

func (p *proveedorFalso) firmar(t *testing.T, claims map[string]any) string {
	firmador, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: p.clave},
		(&jose.SignerOptions{}).WithHeader("kid", "k1"))
	if err != nil {
		t.Fatal(err)
	}
	carga, _ := json.Marshal(claims)
	jws, err := firmador.Sign(carga)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := jws.CompactSerialize()
	return s
}

// autorizar simula que el usuario inicia sesión en el proveedor: liga un código al desafío PKCE.
func (p *proveedorFalso) autorizar(code, desafio, nonce string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.desafios[code] = desafio
	p.nonces[code] = nonce
}

type entorno struct {
	base *testutil.BaseDePrueba
	idp  *proveedorFalso
	mux  *http.ServeMux
}

func preparar(t *testing.T) *entorno {
	t.Helper()
	return prepararCon(t, testutil.Postgres(t), nil)
}

// prepararCon arma el BFF sobre pool (o el del rol de la API si es nil).
func prepararCon(t *testing.T, base *testutil.BaseDePrueba, pool *pgxpool.Pool) *entorno {
	t.Helper()
	if pool == nil {
		pool = base.API
	}
	idp := nuevoProveedor(t)
	almacen := accesopg.NuevoAlmacen(pool, testutil.Cifrador(t))
	bff, err := web.NuevoBFF(context.Background(), web.ConfigBFF{
		Emisor: idp.srv.URL, ClienteID: "serums-bff", Secreto: "secreto-prueba",
		URLRetorno: "http://api.prueba/api/v1/auth/callback", URLWeb: "http://web.prueba/",
		DuracionSesion: time.Hour,
	}, almacen)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	g := &web.Guardia{Sesiones: almacen, Auditor: auditoriapg.NuevoRegistrador(pool)}
	bff.Registrar(mux, g, "/api/v1")
	return &entorno{base: base, idp: idp, mux: mux}
}

func (e *entorno) hacer(r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, r)
	return rec
}

// iniciar ejecuta GET /auth/login y devuelve los parámetros enviados al proveedor.
func (e *entorno) iniciar(t *testing.T) url.Values {
	t.Helper()
	rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("login: esperaba 302, obtuve %d", rec.Code)
	}
	destino, err := url.Parse(rec.Header().Get("Location"))
	if err != nil || !strings.HasPrefix(destino.String(), e.idp.srv.URL+"/auth") {
		t.Fatalf("login debe redirigir al proveedor: %q", rec.Header().Get("Location"))
	}
	q := destino.Query()
	if q.Get("state") == "" || q.Get("nonce") == "" || q.Get("code_challenge") == "" || q.Get("code_challenge_method") != "S256" {
		t.Fatalf("faltan state, nonce o PKCE S256: %v", q)
	}
	return q
}

func (e *entorno) sesiones(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.base.API.QueryRow(context.Background(), "SELECT count(*) FROM sesion").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func cookieSesion(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == web.NombreCookie {
			return c
		}
	}
	return nil
}

// R-02
func TestFlujoCompletoYCierre(t *testing.T) {
	e := preparar(t)
	q := e.iniciar(t)
	e.idp.autorizar("c1", q.Get("code_challenge"), q.Get("nonce"))

	rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1&state="+url.QueryEscape(q.Get("state")), nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("callback: esperaba 302, obtuve %d: %s", rec.Code, rec.Body.String())
	}
	c := cookieSesion(rec)
	if c == nil {
		t.Fatal("el callback debe emitir la cookie sesion")
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Fatalf("atributos de cookie incorrectos: %+v", c)
	}

	// En la base, el identificador se guarda como hash y los tokens cifrados.
	suma := sha256.Sum256([]byte(c.Value))
	var tokens []byte
	var usuario string
	err := e.base.API.QueryRow(context.Background(),
		"SELECT usuario, tokens_cifrados FROM sesion WHERE id_hash = $1", hex.EncodeToString(suma[:])).Scan(&usuario, &tokens)
	if err != nil {
		t.Fatalf("la sesión debe guardarse con el hash del identificador: %v", err)
	}
	if usuario != "admin1" {
		t.Fatalf("usuario %q", usuario)
	}
	if strings.Contains(string(tokens), "acceso-secreto-xyz") || strings.Contains(string(tokens), "refresco-secreto-xyz") {
		t.Fatal("los tokens deben guardarse cifrados")
	}

	// /me con la cookie
	me := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	me.AddCookie(c)
	recMe := e.hacer(me)
	if recMe.Code != http.StatusOK || !strings.Contains(recMe.Body.String(), `"administrador_funcional"`) {
		t.Fatalf("/me: %d %s", recMe.Code, recMe.Body.String())
	}
	csrf := recMe.Header().Get("X-CSRF-Token")
	if csrf == "" {
		t.Fatal("/me debe entregar el token CSRF en la cabecera X-CSRF-Token")
	}

	// Cerrar sesión sin CSRF → 403
	sinCSRF := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	sinCSRF.AddCookie(c)
	if r := e.hacer(sinCSRF); r.Code != http.StatusForbidden {
		t.Fatalf("logout sin X-CSRF-Token: esperaba 403, obtuve %d", r.Code)
	}

	salir := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	salir.AddCookie(c)
	salir.Header.Set("X-CSRF-Token", csrf)
	if r := e.hacer(salir); r.Code != http.StatusNoContent {
		t.Fatalf("logout: esperaba 204, obtuve %d", r.Code)
	}
	if n := e.sesiones(t); n != 0 {
		t.Fatalf("tras el cierre la sesión no debe existir en la base, hay %d", n)
	}
	otra := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	otra.AddCookie(c)
	if r := e.hacer(otra); r.Code != http.StatusUnauthorized {
		t.Fatalf("la cookie no debe servir tras el cierre: obtuve %d", r.Code)
	}

	// La sesión del proveedor también se cierra; si no, el siguiente inicio de sesión entraría
	// sin pedir la contraseña.
	cierres := e.idp.cierresRecibidos()
	if len(cierres) != 1 {
		t.Fatalf("el cierre debe cerrar la sesión del proveedor una vez, hubo %d", len(cierres))
	}
	f := cierres[0]
	if f.Get("refresh_token") != "refresco-secreto-xyz" || f.Get("client_id") != "serums-bff" || f.Get("client_secret") != "secreto-prueba" {
		t.Fatalf("cierre en el proveedor sin las credenciales del cliente o el refresh_token: %v", f)
	}
}

// entrar completa el inicio de sesión y devuelve la cookie y el token CSRF.
func (e *entorno) entrar(t *testing.T) (*http.Cookie, string) {
	t.Helper()
	c := cookieSesion(e.callback(t))
	me := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	me.AddCookie(c)
	return c, e.hacer(me).Header().Get("X-CSRF-Token")
}

// Si el proveedor no puede cerrar su sesión, la de la API se cierra igual.
func TestCierreConProveedorCaido(t *testing.T) {
	e := preparar(t)
	c, csrf := e.entrar(t)
	e.idp.mu.Lock()
	e.idp.fallaCierre = true
	e.idp.mu.Unlock()
	salir := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	salir.AddCookie(c)
	salir.Header.Set("X-CSRF-Token", csrf)
	if r := e.hacer(salir); r.Code != http.StatusNoContent {
		t.Fatalf("logout con el proveedor caído: esperaba 204, obtuve %d", r.Code)
	}
	if n := e.sesiones(t); n != 0 {
		t.Fatalf("la sesión de la API debe cerrarse aunque falle el proveedor, hay %d", n)
	}
	if len(e.idp.cierresRecibidos()) != 1 {
		t.Fatal("debe intentarse el cierre en el proveedor")
	}
}

// Con el proveedor fuera de línea la sesión de la API también se cierra.
func TestCierreSinProveedor(t *testing.T) {
	e := preparar(t)
	c, csrf := e.entrar(t)
	e.idp.srv.Close()
	salir := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	salir.AddCookie(c)
	salir.Header.Set("X-CSRF-Token", csrf)
	if r := e.hacer(salir); r.Code != http.StatusNoContent || e.sesiones(t) != 0 {
		t.Fatalf("logout sin proveedor: %d, sesiones %d", r.Code, e.sesiones(t))
	}
}

// RNF-22: la sesión cerrada por inactividad también cierra la del proveedor; si no, al volver a
// entrar no se pediría la contraseña.
func TestInactividadCierraLaSesionDelProveedor(t *testing.T) {
	e := preparar(t)
	c, _ := e.entrar(t)
	if _, err := e.base.Duenio.Exec(context.Background(),
		"UPDATE sesion SET ultimo_uso = now() - interval '16 minutes'"); err != nil {
		t.Fatal(err)
	}
	me := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	me.AddCookie(c)
	if r := e.hacer(me); r.Code != http.StatusUnauthorized || !strings.Contains(r.Body.String(), "SESION_EXPIRADA") {
		t.Fatalf("/me tras 16 minutos: %d %s", r.Code, r.Body.String())
	}
	cierres := e.idp.cierresRecibidos()
	if len(cierres) != 1 || cierres[0].Get("refresh_token") != "refresco-secreto-xyz" {
		t.Fatalf("la inactividad debe cerrar la sesión del proveedor: %v", cierres)
	}
}

func TestCallbackConStateDistintoNoCreaSesion(t *testing.T) {
	e := preparar(t)
	q := e.iniciar(t)
	e.idp.autorizar("c1", q.Get("code_challenge"), q.Get("nonce"))
	rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1&state=otro", nil))
	if rec.Code != http.StatusBadRequest || cookieSesion(rec) != nil || e.sesiones(t) != 0 {
		t.Fatalf("state distinto: esperaba 400 sin sesión, obtuve %d", rec.Code)
	}
}

func TestCallbackConNonceInvalidoNoCreaSesion(t *testing.T) {
	e := preparar(t)
	q := e.iniciar(t)
	e.idp.autorizar("c1", q.Get("code_challenge"), "nonce-de-otro")
	rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1&state="+url.QueryEscape(q.Get("state")), nil))
	if rec.Code != http.StatusBadRequest || cookieSesion(rec) != nil || e.sesiones(t) != 0 {
		t.Fatalf("nonce inválido: esperaba 400 sin sesión, obtuve %d", rec.Code)
	}
}

func TestCallbackSinVerificadorPKCENoCreaSesion(t *testing.T) {
	e := preparar(t)
	q := e.iniciar(t)
	// El código quedó ligado a otro desafío: el verificador que envía la API no corresponde.
	e.idp.autorizar("c1", "desafio-de-otro-inicio", q.Get("nonce"))
	rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1&state="+url.QueryEscape(q.Get("state")), nil))
	if rec.Code != http.StatusBadRequest || cookieSesion(rec) != nil || e.sesiones(t) != 0 {
		t.Fatalf("sin verificador PKCE válido: esperaba 400 sin sesión, obtuve %d", rec.Code)
	}
}

func TestStateSoloSirveUnaVez(t *testing.T) {
	e := preparar(t)
	q := e.iniciar(t)
	e.idp.autorizar("c1", q.Get("code_challenge"), q.Get("nonce"))
	ruta := "/api/v1/auth/callback?code=c1&state=" + url.QueryEscape(q.Get("state"))
	if rec := e.hacer(httptest.NewRequest(http.MethodGet, ruta, nil)); rec.Code != http.StatusFound {
		t.Fatalf("primer uso: %d", rec.Code)
	}
	if rec := e.hacer(httptest.NewRequest(http.MethodGet, ruta, nil)); rec.Code != http.StatusBadRequest {
		t.Fatalf("un state reutilizado debe rechazarse, obtuve %d", rec.Code)
	}
}

// callback completa el inicio de sesión con el proveedor y devuelve la respuesta.
func (e *entorno) callback(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	q := e.iniciar(t)
	e.idp.autorizar("c1", q.Get("code_challenge"), q.Get("nonce"))
	return e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1&state="+url.QueryEscape(q.Get("state")), nil))
}

// R-02: un id_token inválido, sin usuario o sin un rol del sistema no crea sesión; faltando code o
// state tampoco. El rechazo queda auditado.
func TestCallbackRechazaTokensInutiles(t *testing.T) {
	e := preparar(t)
	if rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1", nil)); rec.Code != http.StatusBadRequest {
		t.Fatalf("sin state: %d", rec.Code)
	}
	casos := map[string]func(){
		"id_token inválido":  func() { e.idp.invalido = true },
		"sin usuario":        func() { e.idp.extra = map[string]any{"preferred_username": nil} },
		"sin rol de sistema": func() { e.idp.extra = map[string]any{"roles": []string{"otro_sistema"}} },
	}
	for nombre, alterar := range casos {
		e.idp.mu.Lock()
		e.idp.invalido, e.idp.extra = false, nil
		alterar()
		e.idp.mu.Unlock()
		if rec := e.callback(t); rec.Code != http.StatusBadRequest || cookieSesion(rec) != nil {
			t.Errorf("%s: %d", nombre, rec.Code)
		}
	}
	if e.sesiones(t) != 0 {
		t.Fatal("ningún rechazo crea sesión")
	}
	var auditados int
	if err := e.base.API.QueryRow(context.Background(), `SELECT count(*) FROM auditoria
		WHERE accion = 'SESION_INICIAR' AND resultado = 'RECHAZADO'`).Scan(&auditados); err != nil || auditados != 4 {
		t.Fatalf("rechazos auditados: %d %v", auditados, err)
	}
}

// El Auditor de una institución ve su institución en /me.
func TestMeConInstitucion(t *testing.T) {
	e := preparar(t)
	e.idp.mu.Lock()
	e.idp.extra = map[string]any{"preferred_username": "auditor1", "roles": []string{"auditor"}, "institucion_id": "INST-1"}
	e.idp.mu.Unlock()
	rec := e.callback(t)
	me := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	me.AddCookie(cookieSesion(rec))
	if r := e.hacer(me); r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"institucion_id":"INST-1"`) {
		t.Fatalf("/me: %d %s", r.Code, r.Body.String())
	}
}

func TestNuevoBFFSinProveedor(t *testing.T) {
	if _, err := web.NuevoBFF(context.Background(), web.ConfigBFF{Emisor: "http://127.0.0.1:1"}, nil); err == nil ||
		!strings.Contains(err.Error(), "OIDC") {
		t.Fatalf("sin proveedor: %v", err)
	}
}

// Si la base falla en cualquier consulta del inicio o del cierre de sesión, no queda una sesión
// a medias: o la respuesta es un error y no hay sesión nueva, o el flujo terminó completo.
func TestSesionConFallasDeLaBase(t *testing.T) {
	base := testutil.Postgres(t)
	pool, f := base.PoolConFallas(t)
	e := prepararCon(t, base, pool)

	f.Armar(1)
	if rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil)); rec.Code != http.StatusInternalServerError {
		t.Fatalf("login sin base: %d", rec.Code)
	}
	f.Armar(0)

	for n := 1; ; n++ {
		q := e.iniciar(t)
		e.idp.autorizar("c1", q.Get("code_challenge"), q.Get("nonce"))
		antes := e.sesiones(t)
		f.Armar(n)
		rec := e.hacer(httptest.NewRequest(http.MethodGet, "/api/v1/auth/callback?code=c1&state="+url.QueryEscape(q.Get("state")), nil))
		ocurrio := f.Ocurrio()
		f.Armar(0)
		if rec.Code != http.StatusFound && e.sesiones(t) != antes {
			t.Fatalf("falla %d: respuesta %d pero la sesión quedó creada", n, rec.Code)
		}
		if !ocurrio {
			break
		}
	}

	for n := 1; ; n++ {
		c := cookieSesion(e.callback(t))
		me := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		me.AddCookie(c)
		csrf := e.hacer(me).Header().Get("X-CSRF-Token")
		salir := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
		salir.AddCookie(c)
		salir.Header.Set("X-CSRF-Token", csrf)
		f.Armar(n)
		rec := e.hacer(salir)
		ocurrio := f.Ocurrio()
		f.Armar(0)
		if !ocurrio {
			if rec.Code != http.StatusNoContent {
				t.Fatalf("logout sin fallas: %d", rec.Code)
			}
			break
		}
		if rec.Code == http.StatusNoContent {
			// Solo la auditoría del cierre puede fallar sin impedirlo; la sesión ya no existe.
			if r := e.hacer(me); r.Code != http.StatusUnauthorized {
				t.Fatalf("falla %d: cierre con 204 pero la sesión sigue viva", n)
			}
		}
	}
}
