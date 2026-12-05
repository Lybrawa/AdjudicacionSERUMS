package plataforma

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config reúne las variables de entorno de backend/.env.example.
type Config struct {
	DatabaseURL string
	Puerto      string

	OIDCEmisor    string
	OIDCClienteID string
	OIDCSecreto   string
	OIDCRetorno   string
	WebURL        string

	SesionClaveCifrado string

	PublicacionDestino      string
	PublicacionDirLocal     string
	PublicacionClavePrivada string
	PublicacionPlantilla    string
	// ClamAVDireccion es host:puerto de clamd (R-07); vacío: los archivos quedan pendientes de análisis.
	ClamAVDireccion string
	GitHubToken     string
	GitHubRepo      string

	VerificacionIntervalo time.Duration

	CifradoClaveDatos string
	CifradoClaveID    byte

	LimiteUsuarioRPS      float64
	LimiteCargasPorMinuto int
	LimiteIPRPS           float64
}

func valor(nombre, defecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return defecto
}

// LeerConfig lee y valida la configuración. Falla si falta algún secreto obligatorio.
func LeerConfig() (Config, error) {
	c := Config{
		DatabaseURL:             os.Getenv("DATABASE_URL"),
		Puerto:                  valor("PUERTO", "8080"),
		OIDCEmisor:              os.Getenv("OIDC_ISSUER"),
		OIDCClienteID:           valor("OIDC_CLIENT_ID", "serums-bff"),
		OIDCSecreto:             os.Getenv("OIDC_CLIENT_SECRET"),
		OIDCRetorno:             os.Getenv("OIDC_REDIRECT_URL"),
		WebURL:                  valor("WEB_URL", "http://localhost:5173"),
		SesionClaveCifrado:      os.Getenv("SESION_CLAVE_CIFRADO"),
		PublicacionDestino:      valor("PUBLICACION_DESTINO", "local"),
		PublicacionDirLocal:     valor("PUBLICACION_DIR_LOCAL", "../deploy/publicacion-dev/sitio"),
		PublicacionClavePrivada: os.Getenv("PUBLICACION_CLAVE_PRIVADA"),
		PublicacionPlantilla:    valor("PUBLICACION_PLANTILLA", "../pagina-publica"),
		ClamAVDireccion:         valor("CLAMAV_DIRECCION", "localhost:3310"),
		GitHubToken:             os.Getenv("GITHUB_TOKEN"),
		GitHubRepo:              os.Getenv("GITHUB_REPO"),
		CifradoClaveDatos:       os.Getenv("CIFRADO_CLAVE_DATOS"),
	}
	var err error
	if c.VerificacionIntervalo, err = time.ParseDuration(valor("VERIFICACION_INTERVALO", "15m")); err != nil {
		return c, fmt.Errorf("VERIFICACION_INTERVALO: %w", err)
	}
	id, err := strconv.Atoi(valor("CIFRADO_CLAVE_ID", "1"))
	if err != nil || id < 0 || id > 255 {
		return c, fmt.Errorf("CIFRADO_CLAVE_ID debe ser un entero entre 0 y 255")
	}
	c.CifradoClaveID = byte(id)
	if c.LimiteUsuarioRPS, err = strconv.ParseFloat(valor("LIMITE_USUARIO_RPS", "20"), 64); err != nil {
		return c, fmt.Errorf("LIMITE_USUARIO_RPS: %w", err)
	}
	if c.LimiteCargasPorMinuto, err = strconv.Atoi(valor("LIMITE_CARGAS_POR_MINUTO", "5")); err != nil {
		return c, fmt.Errorf("LIMITE_CARGAS_POR_MINUTO: %w", err)
	}
	if c.LimiteIPRPS, err = strconv.ParseFloat(valor("LIMITE_IP_RPS", "30"), 64); err != nil {
		return c, fmt.Errorf("LIMITE_IP_RPS: %w", err)
	}
	for nombre, v := range map[string]string{
		"DATABASE_URL": c.DatabaseURL, "CIFRADO_CLAVE_DATOS": c.CifradoClaveDatos,
		"OIDC_ISSUER": c.OIDCEmisor, "OIDC_CLIENT_SECRET": c.OIDCSecreto, "OIDC_REDIRECT_URL": c.OIDCRetorno,
	} {
		if v == "" {
			return c, fmt.Errorf("falta la variable de entorno %s", nombre)
		}
	}
	return c, nil
}
