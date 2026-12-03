// Package config provides application configuration loading and validation.
package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	defaultAppName  = "assetproof-api"
	defaultAppEnv   = "development"
	defaultHTTPAddr = ":8080"
	defaultLogLevel = "info"
)

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Addr string
}

type LogConfig struct {
	Level  string
	Format string
}

type Config struct {
	App  AppConfig
	HTTP HTTPConfig
	Log  LogConfig
}

func Load() (Config, error) {
	appEnv := getEnv("APP_ENV", defaultAppEnv)

	cfg := Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", defaultAppName),
			Env:  appEnv,
		},
		HTTP: HTTPConfig{
			Addr: getEnv("HTTP_ADDR", defaultHTTPAddr),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", defaultLogLevel),
			Format: getEnv("LOG_FORMAT", defaultLogFormat(appEnv)),
		},
	}

	if strings.TrimSpace(cfg.Log.Level) == "" {
		cfg.Log.Level = defaultLogLevel
	}

	if strings.TrimSpace(cfg.Log.Format) == "" {
		cfg.Log.Format = defaultLogFormat(appEnv)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid application configuration: %w", err)
	}

	return cfg, nil
}

func (c Config) Validate() error {
	var errs []string

	if strings.TrimSpace(c.App.Name) == "" {
		errs = append(errs, "APP_NAME must not be empty")
	}

	if strings.TrimSpace(c.App.Env) == "" {
		errs = append(errs, "APP_ENV must not be empty")
	}

	if strings.TrimSpace(c.HTTP.Addr) == "" {
		errs = append(errs, "HTTP_ADDR must not be empty")
	}

	switch strings.ToLower(strings.TrimSpace(c.Log.Level)) {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, "LOG_LEVEL must be one of: debug, info, warn, error")
	}

	switch strings.ToLower(strings.TrimSpace(c.Log.Format)) {
	case "text", "json":
	default:
		errs = append(errs, "LOG_FORMAT must be one of: text, json")
	}

	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}

	return nil
}

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	return value
}

func defaultLogFormat(appEnv string) string {
	if strings.EqualFold(strings.TrimSpace(appEnv), "development") {
		return "text"
	}

	return "json"
}
