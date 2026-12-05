package publicacion

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// R-21: el destino local escribe el sitio y, si la carpeta es un repositorio Git, hace un commit.
func TestDirectorioLocalEscribeYHaceCommit(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	d := DirectorioLocal{Dir: dir}
	archivos := map[string][]byte{"procesos/2026-II.json": []byte("[]"), "clave-publica.pem": []byte("clave")}

	// Sin repositorio: escribe y no hay commit.
	commit, err := d.Publicar(ctx, archivos, "primera")
	if err != nil || commit != "" {
		t.Fatalf("sin git: %q %v", commit, err)
	}
	if b, err := d.Leer(ctx, "procesos/2026-II.json"); err != nil || string(b) != "[]" {
		t.Fatalf("leer: %q %v", b, err)
	}

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	commit, err = d.Publicar(ctx, archivos, "con git")
	if err != nil || len(commit) != 40 {
		t.Fatalf("con git: %q %v", commit, err)
	}
}

// Una ruta fuera de la carpeta del sitio se rechaza al escribir y al leer.
func TestDirectorioLocalRechazaRutasFuera(t *testing.T) {
	ctx := context.Background()
	d := DirectorioLocal{Dir: t.TempDir()}
	for _, r := range []string{"../fuera.json", filepath.Join(os.TempDir(), "absoluta.json")} {
		if _, err := d.Publicar(ctx, map[string][]byte{r: nil}, "x"); err == nil || !strings.Contains(err.Error(), "ruta no permitida") {
			t.Errorf("publicar %q: %v", r, err)
		}
		if _, err := d.Leer(ctx, r); err == nil {
			t.Errorf("leer %q debía fallar", r)
		}
	}
}

func TestDirectorioLocalErroresDeGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	dir := t.TempDir()
	// Un .git que no es un repositorio hace fallar git add.
	if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("no es un repositorio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (DirectorioLocal{Dir: dir}).Publicar(context.Background(), map[string][]byte{"a.json": nil}, "x"); err == nil {
		t.Fatal("se esperaba el error de git")
	}
	// Una carpeta que es un archivo impide escribir.
	archivo := filepath.Join(t.TempDir(), "archivo")
	_ = os.WriteFile(archivo, nil, 0o644)
	if _, err := (DirectorioLocal{Dir: archivo}).Publicar(context.Background(), map[string][]byte{"a/b.json": nil}, "x"); err == nil {
		t.Fatal("se esperaba el error de escritura")
	}
}

// githubFalso imita la API de contenidos de GitHub en memoria.
type githubFalso struct {
	archivos   map[string][]byte
	shas       map[string]string
	fallarPUT  int
	fallarGET  int
	peticiones []*http.Request
}

func (g *githubFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.peticiones = append(g.peticiones, r)
	ruta := strings.TrimPrefix(r.URL.Path, "/repos/serums/sitio/contents/")
	switch r.Method {
	case http.MethodGet:
		if g.fallarGET != 0 {
			w.WriteHeader(g.fallarGET)
			return
		}
		b, ok := g.archivos[ruta]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"sha": g.shas[ruta], "content": base64.StdEncoding.EncodeToString(b)})
	case http.MethodPut:
		if g.fallarPUT != 0 {
			w.WriteHeader(g.fallarPUT)
			return
		}
		var c struct {
			Content string `json:"content"`
			SHA     string `json:"sha"`
		}
		_ = json.NewDecoder(r.Body).Decode(&c)
		if g.shas[ruta] != c.SHA {
			w.WriteHeader(http.StatusConflict)
			return
		}
		g.archivos[ruta], _ = base64.StdEncoding.DecodeString(c.Content)
		g.shas[ruta] = "sha-" + ruta
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]string{"sha": "commit-" + ruta}})
	}
}

// R-21: GitHub publica cada archivo con la API de contenidos, actualizando con el sha vigente, y
// lee lo publicado (lo usa la verificación contra la copia pública).
func TestGitHubPublicaYLee(t *testing.T) {
	ctx := context.Background()
	falso := &githubFalso{archivos: map[string][]byte{}, shas: map[string]string{}}
	srv := httptest.NewServer(falso)
	defer srv.Close()
	g := GitHub{Repo: "serums/sitio", Token: "token-de-prueba", API: srv.URL, Cliente: srv.Client()}

	commit, err := g.Publicar(ctx, map[string][]byte{"procesos/2026-II.json": []byte("[1]"), "indice.json": []byte("{}")}, "fila 1")
	if err != nil || commit != "commit-procesos/2026-II.json" {
		t.Fatalf("publicar: %q %v", commit, err)
	}
	// La segunda vez actualiza con el sha del archivo existente.
	if _, err := g.Publicar(ctx, map[string][]byte{"procesos/2026-II.json": []byte("[1,2]")}, "fila 2"); err != nil {
		t.Fatal(err)
	}
	b, err := g.Leer(ctx, "procesos/2026-II.json")
	if err != nil || string(b) != "[1,2]" {
		t.Fatalf("leer: %q %v", b, err)
	}
	for _, r := range falso.peticiones {
		if r.Header.Get("Authorization") != "Bearer token-de-prueba" || r.URL.Query().Get("ref") != "" && r.URL.Query().Get("ref") != "main" {
			t.Fatalf("cabeceras o rama: %v %v", r.Header, r.URL)
		}
	}
}

func TestGitHubErrores(t *testing.T) {
	ctx := context.Background()
	if _, err := (GitHub{}).Publicar(ctx, nil, "x"); err == nil || !strings.Contains(err.Error(), "GITHUB_REPO") {
		t.Fatalf("sin configuración: %v", err)
	}
	falso := &githubFalso{archivos: map[string][]byte{}, shas: map[string]string{}, fallarPUT: http.StatusForbidden}
	srv := httptest.NewServer(falso)
	defer srv.Close()
	g := GitHub{Repo: "serums/sitio", Token: "t", Rama: "gh-pages", API: srv.URL, Cliente: srv.Client()}
	if _, err := g.Publicar(ctx, map[string][]byte{"a.json": nil}, "x"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("PUT rechazado: %v", err)
	}
	if _, err := g.Leer(ctx, "no-existe.json"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("leer lo que no existe: %v", err)
	}
	falso.fallarGET = http.StatusOK // responde 200 sin cuerpo JSON
	if _, err := g.Leer(ctx, "a.json"); err == nil {
		t.Fatal("cuerpo inválido debía fallar")
	}
	// Sin servidor: error de red al leer y al publicar.
	srv.Close()
	if _, err := g.Leer(ctx, "a.json"); err == nil {
		t.Fatal("sin red debía fallar al leer")
	}
	if _, err := g.Publicar(ctx, map[string][]byte{"a.json": nil}, "x"); err == nil {
		t.Fatal("sin red debía fallar al publicar")
	}
	// Valores por defecto: API pública, rama main y cliente con tiempo límite.
	d := GitHub{Repo: "o/r"}
	if d.url("x") != "https://api.github.com/repos/o/r/contents/x" || d.rama() != "main" || d.cliente().Timeout == 0 {
		t.Fatal("valores por defecto")
	}
}

// La clave privada debe ser Ed25519 en PEM PKCS#8.
func TestFirmanteDePEM(t *testing.T) {
	privada, _, err := firmantePrueba().PEM()
	if err != nil {
		t.Fatal(err)
	}
	if f, err := FirmanteDePEM(privada); err != nil || !f.Publica().Equal(firmantePrueba().Publica()) {
		t.Fatalf("PEM válido: %v", err)
	}
	if _, err := FirmanteDePEM([]byte("no es PEM")); err == nil {
		t.Error("texto sin PEM")
	}
	if _, err := FirmanteDePEM([]byte("-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----\n")); err == nil {
		t.Error("PEM con contenido inválido")
	}
	if _, err := FirmanteDePEM(otraClavePEM(t)); err == nil || !strings.Contains(err.Error(), "Ed25519") {
		t.Errorf("clave que no es Ed25519: %v", err)
	}
}

// otraClavePEM es una clave ECDSA en PEM PKCS#8: válida, pero no Ed25519.
func otraClavePEM(t *testing.T) []byte {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

// R-21: sin espera fija, los reintentos esperan 2^n segundos con un tope de 10 minutos.
func TestEsperaExponencialConTope(t *testing.T) {
	e := &Enviador{}
	if e.espera(1) != 2*time.Second || e.espera(5) != 32*time.Second || e.espera(30) != 10*time.Minute {
		t.Fatalf("esperas: %v %v %v", e.espera(1), e.espera(5), e.espera(30))
	}
}
