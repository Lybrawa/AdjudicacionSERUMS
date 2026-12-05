// Comando api levanta el servidor HTTP (API + intermediario de sesión BFF).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"serums/backend/internal/acceso"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/carga"
	"serums/backend/internal/correccion"
	"serums/backend/internal/httpapi"
	"serums/backend/internal/integridad"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/publicacion"
)

func main() {
	slog.SetDefault(plataforma.NuevoRegistro(os.Stdout))
	if err := ejecutar(); err != nil {
		slog.Error("la API se detuvo", "error", err)
		os.Exit(1)
	}
}

func ejecutar() error {
	cfg, err := plataforma.LeerConfig()
	if err != nil {
		return err
	}
	// La API no arranca sin una clave de cifrado válida (R-24).
	cif, err := plataforma.NuevoCifrador(cfg.CifradoClaveDatos, cfg.CifradoClaveID)
	if err != nil {
		return err
	}
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	pool, err := plataforma.NuevoPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	almacen := acceso.NuevoAlmacen(pool, cif)
	bff, err := acceso.NuevoBFF(ctx, acceso.ConfigBFF{
		Emisor: cfg.OIDCEmisor, ClienteID: cfg.OIDCClienteID, Secreto: cfg.OIDCSecreto,
		URLRetorno: cfg.OIDCRetorno, URLWeb: cfg.WebURL, DuracionSesion: 8 * time.Hour,
	}, almacen, pool)
	if err != nil {
		return err
	}

	segundoPlano, err := httpapi.ProcesosEnSegundoPlano(cfg, pool, cif)
	if err != nil {
		return err
	}
	// Antivirus de los archivos subidos (RNF-10, R-07); si clamd no responde, quedan pendientes.
	escaner := antivirus.ClamAV{Direccion: cfg.ClamAVDireccion}
	firmante, destino, err := publicacionDesde(cfg)
	if err != nil {
		return err
	}
	h, err := httpapi.NuevoServidor(httpapi.Dependencias{
		Pool: pool, Cifrador: cif, BFF: bff, Firmante: firmante, Publico: destino,
		Antivirus: escaner,
		Config: httpapi.ConfigServidor{Limites: httpapi.ConfigLimite{
			UsuarioRPS: cfg.LimiteUsuarioRPS, CargasPorMinuto: cfg.LimiteCargasPorMinuto, IPRPS: cfg.LimiteIPRPS,
		}},
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr: ":" + cfg.Puerto, Handler: h,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 2 * time.Minute,
		WriteTimeout: 3 * time.Minute, IdleTimeout: time.Minute,
	}
	// Tareas periódicas: limpieza de sesiones e idempotencia, verificación de huellas (R-22) y envío
	// de las filas públicas (R-21).
	verificador := &integridad.Servicio{Pool: pool, Cifrador: cif, Firmante: firmante, Publico: destino}
	segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "verificar-huellas",
		Cada: cfg.VerificacionIntervalo, Ejecutar: verificador.TareaPeriodica})
	if firmante != nil {
		_, publica, err := firmante.PEM()
		if err != nil {
			return err
		}
		enviador := &publicacion.Enviador{Pool: pool, Destino: destino, ClavePublica: publica, Plantilla: cfg.PublicacionPlantilla}
		segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "enviar-publicaciones",
			Cada: 30 * time.Second, Ejecutar: enviador.EnviarPendientes})
	}
	segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "reanalizar-archivos", Cada: 5 * time.Minute,
		Ejecutar: func(ctx context.Context) error {
			if _, err := carga.Reanalizar(ctx, pool, cif, escaner, 50); err != nil {
				return err
			}
			// FR-083, T183: también los documentos de las resoluciones.
			_, err := correccion.ReanalizarDocumentos(ctx, pool, cif, escaner, 50)
			return err
		}})
	go segundoPlano.Ejecutar(ctx, almacen)

	errSrv := make(chan error, 1)
	go func() {
		slog.Info("API escuchando", "puerto", cfg.Puerto)
		errSrv <- srv.ListenAndServe()
	}()
	select {
	case err := <-errSrv:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("servidor: %w", err)
		}
	case <-ctx.Done():
		slog.Info("apagando la API")
		apagar, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancelar()
		return srv.Shutdown(apagar)
	}
	return nil
}

// publicacionDesde lee la clave de firma y el destino de la página pública. Sin clave configurada
// la API arranca sin publicar (entorno de desarrollo) y lo advierte.
func publicacionDesde(cfg plataforma.Config) (*publicacion.Firmante, publicacion.Destino, error) {
	var destino publicacion.Destino
	switch cfg.PublicacionDestino {
	case "github":
		destino = publicacion.GitHub{Repo: cfg.GitHubRepo, Token: cfg.GitHubToken}
	case "local", "":
		destino = publicacion.DirectorioLocal{Dir: cfg.PublicacionDirLocal}
	default:
		return nil, nil, fmt.Errorf("PUBLICACION_DESTINO desconocido: %s", cfg.PublicacionDestino)
	}
	if cfg.PublicacionClavePrivada == "" {
		slog.Warn("sin PUBLICACION_CLAVE_PRIVADA: los cierres no se publicarán (genere la clave con cmd/claves-publicacion)")
		return nil, destino, nil
	}
	pem, err := os.ReadFile(cfg.PublicacionClavePrivada)
	if err != nil {
		return nil, nil, fmt.Errorf("PUBLICACION_CLAVE_PRIVADA: %w", err)
	}
	firmante, err := publicacion.FirmanteDePEM(pem)
	return firmante, destino, err
}
