package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNew_DefaultConfig(t *testing.T) {
	var output bytes.Buffer

	logger, err := New(Config{
		Output: &output,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Info("application started")

	got := output.String()

	if !strings.Contains(got, "level=INFO") {
		t.Errorf("output = %q, want INFO level", got)
	}

	if !strings.Contains(got, "msg=\"application started\"") {
		t.Errorf("output = %q, want application started message", got)
	}
}

func TestNew_TextFormat(t *testing.T) {
	var output bytes.Buffer

	logger, err := New(Config{
		Level:  "info",
		Format: "text",
		Output: &output,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Info("server started", slog.String("addr", ":8080"))

	got := output.String()

	for _, want := range []string{
		"level=INFO",
		"msg=\"server started\"",
		"addr=:8080",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output = %q, want it to contain %q", got, want)
		}
	}
}

func TestNew_JSONFormat(t *testing.T) {
	var output bytes.Buffer

	logger, err := New(Config{
		Level:  "info",
		Format: "json",
		Output: &output,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Info("server started", slog.String("addr", ":8080"))

	var got map[string]any

	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	tests := map[string]any{
		"level": "INFO",
		"msg":   "server started",
		"addr":  ":8080",
	}

	for key, want := range tests {
		if got[key] != want {
			t.Errorf("field %q = %v, want %v", key, got[key], want)
		}
	}
}

func TestNew_LogLevelFiltering(t *testing.T) {
	tests := []struct {
		name       string
		level      string
		log        func(*slog.Logger)
		wantOutput bool
	}{
		{
			name:  "debug level includes debug",
			level: "debug",
			log: func(logger *slog.Logger) {
				logger.Debug("test message")
			},
			wantOutput: true,
		},
		{
			name:  "info level filters debug",
			level: "info",
			log: func(logger *slog.Logger) {
				logger.Debug("test message")
			},
			wantOutput: false,
		},
		{
			name:  "warn level filters info",
			level: "warn",
			log: func(logger *slog.Logger) {
				logger.Info("test message")
			},
			wantOutput: false,
		},
		{
			name:  "error level filters warn",
			level: "error",
			log: func(logger *slog.Logger) {
				logger.Warn("test message")
			},
			wantOutput: false,
		},
		{
			name:  "error level includes error",
			level: "error",
			log: func(logger *slog.Logger) {
				logger.Error("test message")
			},
			wantOutput: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer

			logger, err := New(Config{
				Level:  tt.level,
				Output: &output,
			})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			tt.log(logger)

			gotOutput := output.Len() > 0

			if gotOutput != tt.wantOutput {
				t.Errorf("output exists = %v, want %v", gotOutput, tt.wantOutput)
			}
		})
	}
}

func TestNew_InvalidLevel(t *testing.T) {
	_, err := New(Config{
		Level: "invalid",
	})
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestNew_InvalidFormat(t *testing.T) {
	_, err := New(Config{
		Format: "invalid",
	})
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestNew_NilOutput(t *testing.T) {
	logger, err := New(Config{
		Level:  "info",
		Format: "text",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if logger == nil {
		t.Fatal("New() returned nil logger")
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    slog.Level
		wantErr bool
	}{
		{name: "empty defaults to info", input: "", want: slog.LevelInfo},
		{name: "info", input: "info", want: slog.LevelInfo},
		{name: "debug", input: "debug", want: slog.LevelDebug},
		{name: "warn", input: "warn", want: slog.LevelWarn},
		{name: "error", input: "error", want: slog.LevelError},
		{name: "uppercase", input: "DEBUG", want: slog.LevelDebug},
		{name: "with whitespace", input: " warn ", want: slog.LevelWarn},
		{name: "invalid", input: "trace", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLevel(tt.input)

			if (err != nil) != tt.wantErr {
				t.Fatalf("parseLevel() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if got != tt.want {
				t.Errorf("parseLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}
