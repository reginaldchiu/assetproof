// Package server
package server

import (
	"net/http"
	"time"

	"github.com/reginaldchiu/assetproof/internal/config"
	"github.com/reginaldchiu/assetproof/internal/health"
)

const DefaultServiceName = "assetproof-api"

func New(cfg config.Config) *http.Server {
	mux := http.NewServeMux()

	mux.Handle(
		"GET /health",
		health.NewHandler(cfg.App.Name),
	)

	return NewWithHandler(cfg.HTTP.Addr, mux)
}

func NewWithHandler(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
