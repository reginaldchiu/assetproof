// Package server provides the HTTP server configuration.
package server

import (
	"log"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/reginaldchiu/assetproof/internal/config"
	"github.com/reginaldchiu/assetproof/internal/health"
)

func New(cfg config.Config, logger *slog.Logger) *http.Server {
	mux := http.NewServeMux()

	mux.Handle(
		"GET /health",
		health.NewHandler(cfg.App.Name),
	)

	return NewWithHandler(cfg.HTTP.Addr, mux, logger)
}

func NewWithHandler(addr string, handler http.Handler, logger *slog.Logger) *http.Server {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if logger != nil {
		srv.ErrorLog = log.New(
			slogWriter{logger: logger},
			"",
			0,
		)
	}

	return srv
}

type slogWriter struct {
	logger *slog.Logger
}

func (w slogWriter) Write(p []byte) (int, error) {
	message := strings.TrimSpace(string(p))

	if message != "" {
		w.logger.Error(message)
	}

	return len(p), nil
}
