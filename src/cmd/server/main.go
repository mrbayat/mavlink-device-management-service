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

	"mavlink-device-management-service/internal/composition"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/infrastructure/logging"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logging.Setup(cfg.Log.Level)
	slog.Info("configuration loaded",
		"env", cfg.Identity.Environment,
		"yaml", cfg.YAMLPath,
		"http_port", cfg.Server.InternalPort,
	)

	root, err := composition.Build(cfg)
	if err != nil {
		return err
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("http listen", "addr", root.Server.Addr)
		errc <- root.Server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errc:
		root.CloseInfra()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return errors.New("http server stopped unexpectedly")
	case sig := <-stop:
		slog.Info("shutdown signal", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout.Duration())
	defer cancel()
	err = root.Server.Shutdown(ctx)
	if err != nil {
		_ = root.Server.Close()
	}
	root.CloseInfra()
	if err != nil {
		return fmt.Errorf("http shutdown: %w", err)
	}
	return nil
}
