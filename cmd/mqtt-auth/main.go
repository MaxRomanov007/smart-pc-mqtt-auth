package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"smart-pc-mqtt-auth/internal/config"
	"smart-pc-mqtt-auth/internal/lib/logger"
	"smart-pc-mqtt-auth/internal/lib/logger/sl"
	"syscall"

	httpServer "smart-pc-mqtt-auth/internal/http-server"
)

func main() {
	ctx := context.Background()
	cfg := config.MustLoad()
	log := logger.MustSetupLogger(cfg.Env)

	log.Debug("debug messages enabled")

	server := httpServer.New(log, cfg)

	log.Info("starting server...", slog.String("address", server.HTTPServer.Addr))
	go func() {
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("error starting server", sl.Err(err))
			os.Exit(1)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("shutting down server...")
	if err := server.Stop(ctx); err != nil {
		log.Error("error stopping server", sl.Err(err))
		os.Exit(1)
	}

	log.Info("server stopped")
}
