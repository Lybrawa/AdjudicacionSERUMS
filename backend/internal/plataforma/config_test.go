package plataforma

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// configMinima define los secretos obligatorios; las demás variables quedan con su valor por defecto.
func configMinima(t *testing.T) {
	t.Helper()
	for _, n := range []string{"PUERTO", "VERIFICACION_INTERVALO", "CIFRADO_CLAVE_ID", "LIMITE_USUARIO_RPS",
		"LIMITE_CARGAS_POR_MINUTO", "LIMITE_IP_RPS", "OIDC_CLIENT_ID"} {
		t.Setenv(n, "")
	}
	t.Setenv("DATABASE_URL", "postgres://u@localhost/db")
	t.Setenv("CIFRADO_CLAVE_DATOS", "clave")
	t.Setenv("OIDC_ISSUER", "http://emisor")
	t.Setenv("OIDC_CLIENT_SECRET", "secreto")
	t.Setenv("OIDC_REDIRECT_URL", "http://retorno")
}

func TestLeerConfigConValoresPorDefecto(t *testing.T) {
	configMinima(t)
	c, err := LeerConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.Puerto != "8080" || c.OIDCClienteID != "serums-bff" || c.VerificacionIntervalo != 15*time.Minute ||
		c.CifradoClaveID != 1 || c.LimiteUsuarioRPS != 20 || c.LimiteCargasPorMinuto != 5 || c.LimiteIPRPS != 30 {
		t.Fatalf("valores por defecto: %+v", c)
	}
	t.Setenv("PUERTO", "9090")
	t.Setenv("CIFRADO_CLAVE_ID", "7")
	if c, err = LeerConfig(); err != nil || c.Puerto != "9090" || c.CifradoClaveID != 7 {
		t.Fatalf("valores definidos: %+v %v", c, err)
	}
}

func TestLeerConfigRechazaValoresInvalidos(t *testing.T) {
	casos := []struct{ variable, valor, mensaje string }{
		{"VERIFICACION_INTERVALO", "quince", "VERIFICACION_INTERVALO"},
		{"CIFRADO_CLAVE_ID", "x", "CIFRADO_CLAVE_ID"},
		{"CIFRADO_CLAVE_ID", "256", "CIFRADO_CLAVE_ID"},
		{"CIFRADO_CLAVE_ID", "-1", "CIFRADO_CLAVE_ID"},
		{"LIMITE_USUARIO_RPS", "x", "LIMITE_USUARIO_RPS"},
		{"LIMITE_CARGAS_POR_MINUTO", "1.5", "LIMITE_CARGAS_POR_MINUTO"},
		{"LIMITE_IP_RPS", "x", "LIMITE_IP_RPS"},
	}
	for _, c := range casos {
		t.Run(c.variable+"="+c.valor, func(t *testing.T) {
			configMinima(t)
			t.Setenv(c.variable, c.valor)
			if _, err := LeerConfig(); err == nil || !strings.Contains(err.Error(), c.mensaje) {
				t.Fatalf("se esperaba error de %s: %v", c.mensaje, err)
			}
		})
	}
}

func TestLeerConfigExigeLosSecretos(t *testing.T) {
	for _, n := range []string{"DATABASE_URL", "CIFRADO_CLAVE_DATOS", "OIDC_ISSUER", "OIDC_CLIENT_SECRET", "OIDC_REDIRECT_URL"} {
		t.Run(n, func(t *testing.T) {
			configMinima(t)
			t.Setenv(n, "")
			if _, err := LeerConfig(); err == nil || !strings.Contains(err.Error(), n) {
				t.Fatalf("falta %s: %v", n, err)
			}
		})
	}
}

func TestNuevoRegistroEscribeJSON(t *testing.T) {
	var b bytes.Buffer
	NuevoRegistro(&b).Info("arranque", "procesos", 3)
	if !strings.Contains(b.String(), `"msg":"arranque"`) || !strings.Contains(b.String(), `"procesos":3`) {
		t.Fatalf("registro: %s", b.String())
	}
	if NuevoRegistro(nil) == nil {
		t.Fatal("sin destino debe usar la salida estándar")
	}
}

func TestNuevoPoolRechazaURLInvalida(t *testing.T) {
	if _, err := NuevoPool(context.Background(), "esto no es una url://"); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("URL inválida: %v", err)
	}
	// Un servidor que no responde: el ping falla y el pool se cierra.
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	if _, err := NuevoPool(ctx, "postgres://u:p@127.0.0.1:1/db?connect_timeout=1"); err == nil || !strings.Contains(err.Error(), "PostgreSQL") {
		t.Fatalf("sin servidor: %v", err)
	}
}

func TestAgregarClaveAnteriorRechazaClaveInvalida(t *testing.T) {
	c, err := NuevoCifrador(base64.StdEncoding.EncodeToString(make([]byte, 32)), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AgregarClaveAnterior("corta", 0); err == nil {
		t.Fatal("clave inválida debía fallar")
	}
}
