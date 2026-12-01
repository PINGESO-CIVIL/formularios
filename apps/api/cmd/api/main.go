// Comando api: arranque del servicio, configuración y manejo de señales.
//
// Uso:
//
//	api                     levanta el servidor HTTP
//	api openapi             imprime el contrato OpenAPI 3.1 (YAML) en la salida estándar
//	api openapi <archivo>   escribe el contrato OpenAPI 3.1 (YAML) en el archivo indicado
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // la imagen distroless no trae la base de zonas horarias

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	httpadapter "github.com/PINGESO-CIVIL/formularios/apps/api/internal/api"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/config"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/memoria"
)

// nombreServicio identifica al servicio en los logs.
const nombreServicio = "formularios"

// tiempoCierre es el plazo del apagado ordenado tras SIGINT o SIGTERM.
const tiempoCierre = 10 * time.Second

// version se reemplaza al compilar con -ldflags "-X main.version=<sha>".
var version = "dev"

func main() {
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	if err := ejecutar(ctx, os.Args[1:], os.Stdout); err != nil {
		slog.Error("la api terminó con error", "servicio", nombreServicio, "error", err)
		os.Exit(1)
	}
}

// ejecutar decide qué hacer según los argumentos. Está separada de main para probarla.
func ejecutar(ctx context.Context, args []string, salida io.Writer) error {
	if len(args) > 0 && args[0] == "openapi" {
		contrato, err := httpadapter.Contrato()
		if err != nil {
			return err
		}
		if len(args) > 1 {
			return os.WriteFile(args[1], contrato, 0o644)
		}
		_, err = salida.Write(contrato)
		return err
	}
	return levantarServidor(ctx)
}

// levantarServidor valida la configuración, prepara el pool de PostgreSQL y atiende
// peticiones hasta que se cancele ctx. La API nunca migra al arrancar: eso lo hace el
// contenedor migrate (DAS §5, MF-03).
func levantarServidor(ctx context.Context) error {
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).
		With("servicio", nombreServicio, "version", version)
	slog.SetDefault(logger)

	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		// El error de pgx puede incluir la cadena de conexión: no se propaga.
		return errors.New("no se pudo preparar la conexión a PostgreSQL: revise DATABASE_URL")
	}
	defer pool.Close()

	registro := prometheus.NewRegistry()
	registro.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	// Formularios y versiones persisten en PostgreSQL (issue #9). Respuestas sigue con
	// datos simulados en memoria hasta el issue #11.
	servicioFormularios := service.NuevoServicioFormularios(store.NuevoRepositorioFormularios(pool))
	servicioRespuestas := service.NuevoServicioRespuestasSimulado(memoria.NuevoRepositorioRespuestas())
	servicioAuditoria := service.NuevoServicioAuditoria(store.NuevoRepositorioAuditoria(pool))

	router := httpadapter.NewRouter(httpadapter.RouterDeps{
		Readiness:    []httpadapter.ReadinessCheck{{Name: "postgres", Check: pool.Ping}},
		Metrics:      registro,
		PublicarDocs: cfg.PublicaDocs(),
		Logger:       logger,
		Autenticador: httpadapter.NuevoAutenticadorJWKS(cfg.AuthJWKSURL),
		Respuestas:   servicioRespuestas,
		Formularios:  servicioFormularios,
		Auditoria:    servicioAuditoria,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Puerto,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errores := make(chan error, 1)
	go func() {
		logger.Info("api escuchando", "puerto", cfg.Puerto, "ambiente", cfg.Ambiente)
		errores <- srv.ListenAndServe()
	}()

	select {
	case err := <-errores:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		logger.Info("señal recibida, apagando la api")
	}

	// ctx ya fue cancelado por la señal: el cierre ordenado necesita su propio plazo.
	ctxCierre, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoCierre)
	defer cancelar()
	return srv.Shutdown(ctxCierre)
}
