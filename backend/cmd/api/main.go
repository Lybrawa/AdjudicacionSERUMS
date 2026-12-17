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
	"serums/backend/internal/composicion"
	integridadpg "serums/backend/internal/integridad/postgres"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
	publicacionpg "serums/backend/internal/publicacion/postgres"
	"serums/backend/internal/publicacion/sitio"
	"syscall"
	"time"

	accesopg "serums/backend/internal/acceso/postgres"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/adjudicacion"
	adjpg "serums/backend/internal/adjudicacion/postgres"
	"serums/backend/internal/antivirus"
	correccionpg "serums/backend/internal/correccion/postgres"
	"serums/backend/internal/httpapi"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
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

	almacen := accesopg.NuevoAlmacen(pool, cif)
	bff, err := accesoweb.NuevoBFF(ctx, accesoweb.ConfigBFF{
		PuertoKeycloakLocal: os.Getenv("OIDC_LOCAL_PORT"),
		Emisor:              cfg.OIDCEmisor, ClienteID: cfg.OIDCClienteID, Secreto: cfg.OIDCSecreto,
		URLRetorno: cfg.OIDCRetorno, URLWeb: cfg.WebURL, DuracionSesion: 8 * time.Hour,
	}, almacen)
	if err != nil {
		return err
	}

	segundoPlano := composicion.SegundoPlano(pool, almacen)
	segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "avisos-simulados-inscripcion", Cada: 15 * time.Second, Ejecutar: inscripcionpg.Postulantes{Pool: pool, Cifrador: cif}.SimularAvisos})
	if os.Getenv("INSCRIPCION_VERIFICACIONES_SIMULADAS") == "true" {
		segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "verificaciones-simuladas-inscripcion",
			Cada: 15 * time.Second, Ejecutar: inscripcionpg.VerificacionesSimuladas{Pool: pool}.Atender})
	}
	// Antivirus de los archivos subidos (RNF-10, R-07); si clamd no responde, quedan pendientes.
	escaner := antivirus.ClamAV{Direccion: cfg.ClamAVDireccion}
	firmante, destino, err := publicacionDesde(cfg)
	if err != nil {
		return err
	}
	// Raíz de composición (ADR 0001): los casos de uso se unen aquí con sus adaptadores.
	cargas := composicion.NuevoServicioCargas(pool, cif, escaner)
	documentos, err := documentosLocales(pool, cif, escaner)
	if err != nil {
		return fmt.Errorf("configurar carga de inscripción: %w", err)
	}
	hubSSE := adjudicacion.NuevoHubSSE()
	go func() {
		if err := adjpg.EscucharEventos(ctx, pool, hubSSE); err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("escucha LISTEN/NOTIFY sala_eventos detenida", "error", err)
		}
	}()
	h, err := composicion.NuevoServidor(composicion.Dependencias{
		DocumentosInscripcion: documentos,
		Pool:                  pool, Cifrador: cif, BFF: bff, Firmante: firmante, Publico: destino,
		Antivirus: escaner, Cargas: cargas, Sesiones: almacen, HubSSE: hubSSE,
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
	verificador := integridadpg.NuevoServicio(pool, cif, firmante, destino, nil)
	segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "verificar-huellas",
		Cada: cfg.VerificacionIntervalo, Ejecutar: verificador.TareaPeriodica})
	if firmante != nil {
		_, publica, err := firmante.PEM()
		if err != nil {
			return err
		}
		enviador := publicacionpg.NuevoEnviador(pool, destino, publica, cfg.PublicacionPlantilla)
		segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "enviar-publicaciones",
			Cada: 30 * time.Second, Ejecutar: enviador.EnviarPendientes})
	}
	segundoPlano.Tareas = append(segundoPlano.Tareas, httpapi.Tarea{Nombre: "reanalizar-archivos", Cada: 5 * time.Minute,
		Ejecutar: func(ctx context.Context) error {
			if _, err := cargas.Reanalizar(ctx, 50); err != nil {
				return err
			}
			// FR-083, T183: también los documentos de las resoluciones.
			_, err := correccionpg.ReanalizarDocumentos(ctx, pool, cif, escaner, 50)
			return err
		}})
	go segundoPlano.Ejecutar(ctx)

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
func publicacionDesde(cfg plataforma.Config) (*publicacion.Firmante, publicacioncu.Destino, error) {
	var destino publicacioncu.Destino
	switch cfg.PublicacionDestino {
	case "github":
		destino = sitio.GitHub{Repo: cfg.GitHubRepo, Token: cfg.GitHubToken}
	case "local", "":
		destino = sitio.DirectorioLocal{Dir: cfg.PublicacionDirLocal}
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
