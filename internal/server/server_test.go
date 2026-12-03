package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/reginaldchiu/assetproof/internal/config"
)

func newTestLogger(output *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(output, nil))
}

func TestNew_ServerConfiguration(t *testing.T) {
	logger := newTestLogger(&bytes.Buffer{})
	cfg := config.Config{
		App: config.AppConfig{
			Name: "assetproof-api",
			Env:  "test",
		},
		HTTP: config.HTTPConfig{
			Addr: ":8080",
		},
	}

	srv := New(cfg, logger)

	if srv.Addr != ":8080" {
		t.Errorf("expected address :8080, got %s", srv.Addr)
	}

	if srv.Handler == nil {
		t.Fatal("expected server handler, got nil")
	}

	if srv.ReadHeaderTimeout <= 0 {
		t.Error("expected positive ReadHeaderTimeout")
	}
}

func TestNew_HealthEndpoint(t *testing.T) {
	logger := newTestLogger(&bytes.Buffer{})
	cfg := config.Config{
		App: config.AppConfig{
			Name: "assetproof-api",
			Env:  "test",
		},
		HTTP: config.HTTPConfig{
			Addr: ":8080",
		},
	}

	srv := New(cfg, logger)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	expcted := `{"status":"ok","service":"assetproof-api"}` + "\n"

	if rec.Body.String() != expcted {
		t.Errorf("unexpected response body:\nexpected: %s\ngot: %s", expcted, rec.Body.String())
	}
}

func TestNew_NotFound(t *testing.T) {
	logger := newTestLogger(&bytes.Buffer{})
	cfg := config.Config{
		App: config.AppConfig{
			Name: "assetproof-api",
			Env:  "test",
		},
		HTTP: config.HTTPConfig{
			Addr: ":8080",
		},
	}

	srv := New(cfg, logger)

	req := httptest.NewRequest(http.MethodGet, "/not-found", nil)
	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestNewWithHandler(t *testing.T) {
	customHandler := http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.WriteHeader(http.StatusNoContent)
	})

	logger := newTestLogger(&bytes.Buffer{})

	srv := NewWithHandler(":9090", customHandler, logger)

	if srv.Addr != ":9090" {
		t.Errorf("expected address :9090, got %s", srv.Addr)
	}

	if srv.Handler == nil {
		t.Fatal("expected custom handler, got nil")
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func TestSlogWriter_Write(t *testing.T) {
	var output bytes.Buffer
	logger := newTestLogger(&output)

	writer := slogWriter{logger}

	message := "http server error\n"
	n, err := writer.Write([]byte(message))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n != len(message) {
		t.Fatalf("expected %d bytes written, got %d", len(message), n)
	}

	if !strings.Contains(output.String(), "http server error") {
		t.Fatalf("expected log message in output, got %q", output.String())
	}
}
