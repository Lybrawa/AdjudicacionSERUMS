package web

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	neturl "net/url"
	"serums/backend/internal/acceso"
	"strconv"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/httpapi/problema"
)

// AlmacenSesiones guarda las sesiones, el inicio de sesión en curso y su auditoría; lo implementa
// acceso/postgres.
type AlmacenSesiones interface {
	AlCerrarSesion(f func(ctx context.Context, tokens []byte))
	GuardarInicio(ctx context.Context, state, nonce, verificador string) error
	TomarInicio(ctx context.Context, state string) (nonce, verificador string, ok bool, err error)
	Crear(ctx context.Context, s acceso.Sesion, tokens []byte, duracion time.Duration) (string, *acceso.Sesion, error)
	Borrar(ctx context.Context, id string) error
	Auditar(ctx context.Context, e auditoria.Entrada) error
}

// NombreCookie es el nombre de la cookie de sesión del contrato.
const NombreCookie = "sesion"

// ConfigBFF configura el intermediario de sesión con el proveedor OIDC (Keycloak).
type ConfigBFF struct {
	Emisor              string
	PuertoKeycloakLocal string // Opcional, para el túnel SSH a Keycloak.
	ClienteID           string
	Secreto             string
	URLRetorno          string
	URLWeb              string
	DuracionSesion      time.Duration
}

// BFF hace el flujo de código con PKCE contra el proveedor y deja al navegador solo una cookie
// HttpOnly; los tokens quedan cifrados en PostgreSQL (R-02).
type BFF struct {
	cfg     ConfigBFF
	oauth   oauth2.Config
	verif   *oidc.IDTokenVerifier
	almacen AlmacenSesiones
}

// NuevoBFF descubre la configuración del proveedor.
func NuevoBFF(ctx context.Context, cfg ConfigBFF, almacen AlmacenSesiones) (*BFF, error) {
	var prov *oidc.Provider
	if cfg.DuracionSesion == 0 {
		cfg.DuracionSesion = 8 * time.Hour
	}
	var meta struct {
		FinSesion string `json:"end_session_endpoint"`
	}
	if cfg.PuertoKeycloakLocal == "" {
		var err error
		prov, err = oidc.NewProvider(ctx, cfg.Emisor)
		if err != nil {
			return nil, fmt.Errorf("proveedor OIDC no disponible: %w", err)
		}
		_ = prov.Claims(&meta)
	} else {
		// Solo el intercambio entre servidores viaja por el túnel. El emisor sigue siendo público.
		port, err := strconv.ParseUint(cfg.PuertoKeycloakLocal, 10, 16)
		u, parseErr := neturl.Parse(cfg.Emisor)
		if err != nil || port == 0 || parseErr != nil || u.Scheme != "https" || u.Host == "" {
			return nil, fmt.Errorf("el túnel OIDC requiere un puerto válido y un emisor HTTPS")
		}
		const protocolo = "/protocol/openid-connect"
		local := fmt.Sprintf("http://127.0.0.1:%d%s%s", port, u.EscapedPath(), protocolo)
		prov = (&oidc.ProviderConfig{
			IssuerURL: cfg.Emisor, AuthURL: cfg.Emisor + protocolo + "/auth",
			TokenURL: local + "/token", JWKSURL: local + "/certs",
		}).NewProvider(ctx)
		meta.FinSesion = local + "/logout"
	}
	if meta.FinSesion != "" && almacen != nil {
		almacen.AlCerrarSesion(func(ctx context.Context, tokens []byte) {
			cerrarEnProveedor(ctx, meta.FinSesion, cfg, tokens)
		})
	}
	return &BFF{
		cfg: cfg,
		oauth: oauth2.Config{
			ClientID: cfg.ClienteID, ClientSecret: cfg.Secreto, RedirectURL: cfg.URLRetorno,
			Endpoint: prov.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "profile"},
		},
		verif:   prov.Verifier(&oidc.Config{ClientID: cfg.ClienteID}),
		almacen: almacen,
	}, nil
}

// cerrarEnProveedor cierra la sesión del usuario en el proveedor (Keycloak) desde el servidor, con
// el refresh_token y las credenciales del cliente. Sin esto, el proveedor recuerda al usuario y el
// siguiente inicio de sesión entra sin pedir la contraseña. Si falla, solo queda en el registro: la
// sesión de la API ya está cerrada.
func cerrarEnProveedor(ctx context.Context, url string, cfg ConfigBFF, tokens []byte) {
	var t struct {
		Refresco string `json:"refresh_token"`
	}
	if json.Unmarshal(tokens, &t) != nil || t.Refresco == "" {
		return
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelar()
	form := neturl.Values{"client_id": {cfg.ClienteID}, "client_secret": {cfg.Secreto}, "refresh_token": {t.Refresco}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(form.Encode()))
	if err != nil {
		slog.Warn("no se pudo cerrar la sesión en el proveedor", "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Warn("no se pudo cerrar la sesión en el proveedor", "error", err)
		return
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		slog.Warn("el proveedor rechazó el cierre de sesión", "estado", resp.StatusCode)
	}
}

// RutasBFF son las rutas del inicio de sesión con el proveedor OIDC (solo con BFF).
var RutasBFF = []string{"GET /auth/login", "GET /auth/callback"}

// RutasSesion son las rutas de la sesión ya iniciada.
var RutasSesion = []string{"GET /me", "POST /auth/logout"}

// conPrefijo convierte "MÉTODO /ruta" en "MÉTODO <prefijo>/ruta".
func conPrefijo(ruta, prefijo string) string {
	metodo, camino, _ := strings.Cut(ruta, " ")
	return metodo + " " + prefijo + camino
}

// Registrar añade /auth/login, /auth/callback, /auth/logout y /me al enrutador.
func (b *BFF) Registrar(mux *http.ServeMux, g *Guardia, prefijo string) {
	mux.HandleFunc(conPrefijo(RutasBFF[0], prefijo), b.login)
	mux.HandleFunc(conPrefijo(RutasBFF[1], prefijo), b.callback)
	RegistrarSesion(mux, g, b.almacen, prefijo)
}

func (b *BFF) login(w http.ResponseWriter, r *http.Request) {
	state, nonce, verificador := acceso.Aleatorio(32), acceso.Aleatorio(32), oauth2.GenerateVerifier()
	if err := b.almacen.GuardarInicio(r.Context(), state, nonce, verificador); err != nil {
		slog.Error("no se pudo iniciar la sesión", "error", err)
		problema.Simple(w, http.StatusInternalServerError, "ERROR_INTERNO", "No se pudo iniciar la sesión")
		return
	}
	http.Redirect(w, r, b.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verificador)), http.StatusFound)
}

type claimsToken struct {
	Usuario       string   `json:"preferred_username"`
	Roles         []string `json:"roles"`
	InstitucionID string   `json:"institucion_id"`
}

func (b *BFF) callback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	fallar := func(motivo string, err error) {
		slog.Warn("inicio de sesión rechazado", "motivo", motivo, "error", err)
		_ = b.almacen.Auditar(ctx, auditoria.Entrada{
			Usuario: "anonimo", Rol: "-", IP: IP(r), Accion: "SESION_INICIAR", Resultado: auditoria.Rechazado,
			ElementoTipo: "sesion", Detalle: map[string]any{"motivo": motivo},
		})
		problema.Simple(w, http.StatusBadRequest, "INICIO_SESION_INVALIDO", "No se pudo completar el inicio de sesión; inténtelo de nuevo")
	}
	state, code := r.URL.Query().Get("state"), r.URL.Query().Get("code")
	if state == "" || code == "" {
		fallar("faltan code o state", nil)
		return
	}
	// El state solo sirve una vez y vence a los 10 minutos.
	nonce, verificador, ok, err := b.almacen.TomarInicio(ctx, state)
	if err != nil {
		fallar("error al leer el state", err)
		return
	} else if !ok {
		fallar("state desconocido o vencido", nil)
		return
	}
	tok, err := b.oauth.Exchange(ctx, code, oauth2.VerifierOption(verificador))
	if err != nil {
		fallar("intercambio de código rechazado", err)
		return
	}
	crudo, _ := tok.Extra("id_token").(string)
	idt, err := b.verif.Verify(ctx, crudo)
	if err != nil {
		fallar("id_token inválido", err)
		return
	}
	if idt.Nonce == "" || idt.Nonce != nonce {
		fallar("nonce no coincide", nil)
		return
	}
	var c claimsToken
	if err := idt.Claims(&c); err != nil || c.Usuario == "" {
		fallar("id_token sin usuario", err)
		return
	}
	var roles []string
	for _, rol := range c.Roles {
		if acceso.TieneRol(acceso.RolesConocidos, rol) {
			roles = append(roles, rol)
		}
	}
	if len(roles) == 0 {
		fallar("usuario sin rol del sistema", nil)
		return
	}
	tokens, _ := json.Marshal(map[string]any{
		"access_token": tok.AccessToken, "refresh_token": tok.RefreshToken,
		"id_token": crudo, "expiry": tok.Expiry,
	})
	id, s, err := b.almacen.Crear(ctx, acceso.Sesion{Usuario: c.Usuario, Roles: roles, InstitucionID: c.InstitucionID}, tokens, b.cfg.DuracionSesion)
	if err != nil {
		fallar("no se pudo guardar la sesión", err)
		return
	}
	_ = registrarPermitido(ctx, b.almacen, s, IP(r), "SESION_INICIAR")
	http.SetCookie(w, &http.Cookie{
		Name: NombreCookie, Value: id, Path: "/", HttpOnly: true, Secure: true,
		SameSite: http.SameSiteStrictMode, Expires: s.ExpiraEn,
	})
	http.Redirect(w, r, b.cfg.URLWeb, http.StatusFound)
}

func registrarPermitido(ctx context.Context, almacen AlmacenSesiones, s *acceso.Sesion, ip, accion string) error {
	return almacen.Auditar(ctx, auditoria.Entrada{
		Usuario: s.Usuario, Rol: s.RolesTexto(), IP: ip, Accion: accion, ElementoTipo: "sesion",
	})
}

// UsuarioActual es la respuesta de GET /me.
type UsuarioActual struct {
	Usuario       string   `json:"usuario"`
	Roles         []string `json:"roles"`
	InstitucionID *string  `json:"institucion_id"`
}

// RegistrarSesion añade /me y /auth/logout, que no necesitan al proveedor.
func RegistrarSesion(mux *http.ServeMux, g *Guardia, almacen AlmacenSesiones, prefijo string) {
	mux.Handle(conPrefijo(RutasSesion[0], prefijo), g.Proteger(acceso.AccionSesion, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := acceso.SesionDe(r.Context())
		u := UsuarioActual{Usuario: s.Usuario, Roles: s.Roles}
		if s.InstitucionID != "" {
			u.InstitucionID = &s.InstitucionID
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-CSRF-Token", s.CSRF)
		_ = json.NewEncoder(w).Encode(u)
	})))
	mux.Handle(conPrefijo(RutasSesion[1], prefijo), g.Proteger(acceso.AccionSesion, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(NombreCookie); err == nil {
			if err := almacen.Borrar(r.Context(), c.Value); err != nil {
				problema.Simple(w, http.StatusInternalServerError, "ERROR_INTERNO", "No se pudo cerrar la sesión")
				return
			}
		}
		_ = registrarPermitido(r.Context(), almacen, acceso.SesionDe(r.Context()), IP(r), "SESION_CERRAR")
		http.SetCookie(w, &http.Cookie{
			Name: NombreCookie, Value: "", Path: "/", HttpOnly: true, Secure: true,
			SameSite: http.SameSiteStrictMode, MaxAge: -1,
		})
		w.WriteHeader(http.StatusNoContent)
	})))
}
