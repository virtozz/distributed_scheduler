package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/virtozz/distributed-scheduler/internal/config"
	"github.com/virtozz/distributed-scheduler/internal/repository/postgres"
)

func main() {
	cfgPath := flag.String("config", "./internal/config/config.yaml", "path to config path")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "произошла ошибка во время запуска приложения: %v\n", err)
		os.Exit(1)
	}

	logger := initLogger(cfg.App.Env)
	slog.SetDefault(logger)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.Database)
	if err != nil {
		slog.Error("database start error", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("connected to postgres")

	srv := createServer(cfg.Server)
	if err := runServer(srv); err != nil {
		slog.Error("server start error", "error", err)
		pool.Close()
		os.Exit(1)
	}
}

func initLogger(appEnv string) *slog.Logger {
	var handler slog.Handler

	switch appEnv {
	case "prod":
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	default:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slog.LevelDebug,
			AddSource: true,
		})
	}

	return slog.New(handler)
}

func createServer(c config.ServerConfig) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", c.Port),
		ReadTimeout:       time.Duration(c.ReadTimeoutSec) * time.Second,
		ReadHeaderTimeout: time.Duration(c.ReadHeaderTimeoutSec) * time.Second,
		WriteTimeout:      time.Duration(c.WriteTimeoutSec) * time.Second,
		IdleTimeout:       time.Duration(c.IdleTimeoutSec) * time.Second,
	}
}

func runServer(srv *http.Server) error {
	errCh := make(chan error, 1)

	go func() {
		slog.Info(fmt.Sprintf("starting server on %s", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		} else {
			errCh <- nil
		}
	}()

	ctx, close := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer close()

	select {
	case serverErr := <-errCh:
		return serverErr
	case <-ctx.Done():
		slog.Info("stopping server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	shutdownErr := srv.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = srv.Close()
	}

	err := <-errCh
	if err != nil {
		return err
	}
	if shutdownErr != nil {
		return shutdownErr
	}

	slog.Info("server stopped")

	return nil
}
