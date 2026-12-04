package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/reginaldchiu/assetproof/internal/config"
	"github.com/reginaldchiu/assetproof/internal/database"
	"github.com/reginaldchiu/assetproof/internal/logger"
	"github.com/reginaldchiu/assetproof/internal/server"
)

const (
	shutdownTimeout        = 10 * time.Second
	databaseConnectTimeout = 5 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "assetproof", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	appLogger, err := logger.New(logger.Config{
		Level:  cfg.Log.Level,
		Format: cfg.Log.Format,
	})
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}

	databaseCtx, databaseCancel := context.WithTimeout(
		context.Background(),
		databaseConnectTimeout,
	)
	defer databaseCancel()

	db, err := database.Open(databaseCtx, cfg.Database)
	if err != nil {
		appLogger.Error("database connection failed", "error", err)
		return fmt.Errorf("connect to database: %w", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			appLogger.Error("database connection close failed", "error", err)
			return
		}

		appLogger.Info("database connection closed")
	}()

	appLogger.Info("database connected")

	srv := server.New(cfg, appLogger)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	errCh := make(chan error, 1)

	go func() {
		appLogger.Info(
			"HTTP server starting",
			"service", cfg.App.Name,
			"environment", cfg.App.Env,
			"address", cfg.HTTP.Addr,
		)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		appLogger.Error("HTTP server failed", "error", err)

		return fmt.Errorf("HTTP server failed: %w", err)

	case <-ctx.Done():
		appLogger.Info("shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			shutdownTimeout,
		)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			appLogger.Error("HTTP server graceful shutdown failed", "error", err)

			if closeErr := srv.Close(); closeErr != nil {
				appLogger.Error("HTTP server forced close failed.", "error", closeErr)
			}

			return fmt.Errorf("HTTP server shutdown failed: %w", err)
		}

		err := <-errCh

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			appLogger.Error("HTTP server stopped unexpectedly", "error", err)

			return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
		}

		appLogger.Info("HTTP server stopped gracefully")

		return nil
	}
}
