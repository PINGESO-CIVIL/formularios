// Comando worker: procesos en segundo plano (outbox relay; luego recurrencias).
// En fase 0 solo arranca y espera la señal de término.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/PINGESO-CIVIL/ms-formularios-pingeso/apps/api/internal/config"
)

func main() {
	cfg, err := config.Cargar()
	if err != nil {
		slog.Error("configuración inválida", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("servicio", "formularios-worker")
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("worker iniciado", "ambiente", cfg.Ambiente)
	<-ctx.Done()
	logger.Info("worker detenido")
}
