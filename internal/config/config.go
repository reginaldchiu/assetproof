// Package config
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
)

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Addr string
}

type Config struct {
	App  AppConfig
	HTTP HTTPConfig
}

func Load() (Config, error) {
	cfg := Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", defaultAppName),
			Env:  getEnv("APP_ENV", defaultAppEnv),
		},
		HTTP: HTTPConfig{
			Addr: getEnv("HTTP_ADDR", defaultHTTPAddr),
		},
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
