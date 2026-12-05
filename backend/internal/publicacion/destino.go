package publicacion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Destino publica archivos del sitio público y devuelve el commit que los registra (si lo hay).
// Las rutas son relativas a la raíz del sitio (p. ej. procesos/2026-II.json).
type Destino interface {
	Publicar(ctx context.Context, archivos map[string][]byte, mensaje string) (commit string, err error)
	// Leer devuelve un archivo publicado (lo usa la verificación contra la copia pública).
	Leer(ctx context.Context, ruta string) ([]byte, error)
}

// DirectorioLocal escribe el sitio en una carpeta; si la carpeta es un repositorio Git, registra
// cada publicación con un commit (entorno local, PUBLICACION_DESTINO=local).
type DirectorioLocal struct {
	Dir string
}

func rutaSegura(dir, ruta string) (string, error) {
	limpia := filepath.Clean(filepath.FromSlash(ruta))
	if filepath.IsAbs(limpia) || strings.HasPrefix(limpia, "..") {
		return "", fmt.Errorf("ruta no permitida: %s", ruta)
	}
	return filepath.Join(dir, limpia), nil
}

// Publicar escribe los archivos y, si hay repositorio Git, hace un commit.
func (d DirectorioLocal) Publicar(ctx context.Context, archivos map[string][]byte, mensaje string) (string, error) {
	rutas := make([]string, 0, len(archivos))
	for r := range archivos {
		rutas = append(rutas, r)
	}
	sort.Strings(rutas)
	for _, r := range rutas {
		destino, err := rutaSegura(d.Dir, r)
		if err != nil {
			return "", err
		}
		if err := os.MkdirAll(filepath.Dir(destino), 0o750); err != nil {
			return "", err
		}
		if err := os.WriteFile(destino, archivos[r], 0o600); err != nil {
			return "", err
		}
	}
	if _, err := os.Stat(filepath.Join(d.Dir, ".git")); err != nil {
		return "", nil
	}
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", d.Dir}, args...)...) // #nosec G204 -- ejecutable fijo (git) con argumentos de la configuración y rutas validadas por rutaSegura
		return cmd.CombinedOutput()
	}
	if out, err := git(append([]string{"add", "--"}, rutas...)...); err != nil {
		return "", fmt.Errorf("git add: %v: %s", err, out)
	}
	if out, err := git("-c", "user.name=SERUMS", "-c", "user.email=publicacion@serums.local", "commit", "--allow-empty", "-m", mensaje); err != nil {
		return "", fmt.Errorf("git commit: %v: %s", err, out)
	}
	out, err := git("rev-parse", "HEAD")
	return strings.TrimSpace(string(out)), err
}

// Leer lee un archivo publicado.
func (d DirectorioLocal) Leer(_ context.Context, ruta string) ([]byte, error) {
	origen, err := rutaSegura(d.Dir, ruta)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(origen) // #nosec G304 -- ruta validada por rutaSegura dentro de d.Dir
}

// GitHub publica con la API de contenidos en un repositorio público, con un token limitado a ese
// repositorio (PUBLICACION_DESTINO=github). Cada archivo es un commit; devuelve el último.
type GitHub struct {
	Repo    string // propietario/repositorio
	Token   string
	Rama    string // por defecto main
	Cliente *http.Client
	API     string // por defecto https://api.github.com
}

func (g GitHub) cliente() *http.Client {
	if g.Cliente != nil {
		return g.Cliente
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func (g GitHub) url(ruta string) string {
	api := g.API
	if api == "" {
		api = "https://api.github.com"
	}
	return fmt.Sprintf("%s/repos/%s/contents/%s", api, g.Repo, ruta)
}

func (g GitHub) rama() string {
	if g.Rama == "" {
		return "main"
	}
	return g.Rama
}

func (g GitHub) pedir(ctx context.Context, metodo, url string, cuerpo any) (*http.Response, error) {
	var r io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, url, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	return g.cliente().Do(req)
}

// Publicar sube cada archivo con PUT /repos/{repo}/contents/{ruta}.
func (g GitHub) Publicar(ctx context.Context, archivos map[string][]byte, mensaje string) (string, error) {
	if g.Repo == "" || g.Token == "" {
		return "", errors.New("faltan GITHUB_REPO o GITHUB_TOKEN")
	}
	rutas := make([]string, 0, len(archivos))
	for r := range archivos {
		rutas = append(rutas, r)
	}
	sort.Strings(rutas)
	var commit string
	for _, ruta := range rutas {
		// El SHA del archivo actual es obligatorio para reemplazarlo.
		var actual struct {
			SHA string `json:"sha"`
		}
		resp, err := g.pedir(ctx, http.MethodGet, g.url(ruta)+"?ref="+g.rama(), nil)
		if err != nil {
			return "", err
		}
		if resp.StatusCode == http.StatusOK {
			_ = json.NewDecoder(resp.Body).Decode(&actual)
		}
		_ = resp.Body.Close()
		cuerpo := map[string]any{"message": mensaje, "content": base64.StdEncoding.EncodeToString(archivos[ruta]), "branch": g.rama()}
		if actual.SHA != "" {
			cuerpo["sha"] = actual.SHA
		}
		resp, err = g.pedir(ctx, http.MethodPut, g.url(ruta), cuerpo)
		if err != nil {
			return "", err
		}
		var res struct {
			Commit struct {
				SHA string `json:"sha"`
			} `json:"commit"`
		}
		err = json.NewDecoder(resp.Body).Decode(&res)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
			return "", fmt.Errorf("GitHub respondió %d al publicar %s", resp.StatusCode, ruta)
		}
		if err != nil {
			return "", err
		}
		commit = res.Commit.SHA
	}
	return commit, nil
}

// Leer obtiene un archivo publicado del repositorio.
func (g GitHub) Leer(ctx context.Context, ruta string) ([]byte, error) {
	resp, err := g.pedir(ctx, http.MethodGet, g.url(ruta)+"?ref="+g.rama(), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub respondió %d al leer %s", resp.StatusCode, ruta)
	}
	var res struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(strings.ReplaceAll(res.Content, "\n", ""))
}
