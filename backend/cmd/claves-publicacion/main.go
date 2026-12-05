// Comando claves-publicacion genera el par Ed25519 que firma las filas de la página pública
// (R-21): clave-privada.pem (PKCS#8) y clave-publica.pem (SPKI) en la carpeta de -salida. La
// clave privada nunca debe quedar dentro del repositorio versionado.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"serums/backend/internal/publicacion"
)

func main() {
	salida := flag.String("salida", "../deploy/publicacion-dev", "carpeta donde escribir las claves (fuera de lo versionado)")
	flag.Parse()
	if err := generar(*salida); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// versionado indica si ruta está en un repositorio Git y no la ignora .gitignore.
func versionado(ruta string) bool {
	if err := exec.Command("git", "-C", filepath.Dir(ruta), "rev-parse", "--is-inside-work-tree").Run(); err != nil { // #nosec G204 -- ejecutable fijo (git); la ruta la elige el operador que ejecuta el comando
		return false
	}
	return exec.Command("git", "-C", filepath.Dir(ruta), "check-ignore", "-q", ruta).Run() != nil // #nosec G204 -- ejecutable fijo (git); la ruta la elige el operador que ejecuta el comando
}

func generar(salida string) error {
	if err := os.MkdirAll(salida, 0o700); err != nil {
		return err
	}
	privada := filepath.Join(salida, "clave-privada.pem")
	if _, err := os.Stat(privada); err == nil {
		return fmt.Errorf("%s ya existe; no se sobrescribe una clave de publicación", privada)
	}
	if versionado(privada) {
		return errors.New("la carpeta de salida está dentro del repositorio y no la ignora .gitignore; elija otra")
	}
	_, k, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	pem, pub, err := publicacion.NuevoFirmante(k).PEM()
	if err != nil {
		return err
	}
	if err := os.WriteFile(privada, pem, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(salida, "clave-publica.pem"), pub, 0o600); err != nil {
		return err
	}
	fmt.Println("Claves generadas en", salida)
	fmt.Println("Configure PUBLICACION_CLAVE_PRIVADA=" + strings.ReplaceAll(privada, `\`, "/"))
	return nil
}
