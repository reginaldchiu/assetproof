// Package config provides application configuration loading and validation.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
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

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Log      LogConfig
	Database DatabaseConfig
}

func Load() (Config, error) {
	appEnv := getEnv("APP_ENV", defaultAppEnv)

	dbPort, err := getEnvInt("POSTGRES_PORT", 5432)
	if err != nil {
		return Config{}, fmt.Errorf("parse POSTGRES_PORT: %w", err)
	}

	dbMaxOpenConns, err := getEnvInt("POSTGRES_MAX_OPEN_CONNS", 25)
	if err != nil {
		return Config{}, fmt.Errorf("parse POSTGRES_MAX_OPEN_CONNS: %w", err)
	}

	dbMaxIdleConns, err := getEnvInt("POSTGRES_MAX_IDLE_CONNS", 5)
	if err != nil {
		return Config{}, fmt.Errorf("parse POSTGRES_MAX_IDLE_CONNS: %w", err)
	}

	dbConnMaxLifetime, err := getEnvDuration("POSTGRES_CONN_MAX_LIFETIME", 5*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("parse POSTGRES_CONN_MAX_LIFETIME: %w", err)
	}

	dbConnMaxIdleTime, err := getEnvDuration("POSTGRES_CONN_MAX_IDLE_TIME", 5*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("parse POSTGRES_CONN_MAX_IDLE_TIME: %w", err)
	}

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
		Database: DatabaseConfig{
			Host:            getEnv("POSTGRES_HOST", "localhost"),
			Port:            dbPort,
			User:            getEnv("POSTGRES_USER", "assetproof"),
			Password:        getEnv("POSTGRES_PASSWORD", ""),
			Name:            getEnv("POSTGRES_DB", "assetproof"),
			SSLMode:         getEnv("POSTGRES_SSLMODE", "disable"),
			MaxOpenConns:    dbMaxOpenConns,
			MaxIdleConns:    dbMaxIdleConns,
			ConnMaxLifetime: dbConnMaxLifetime,
			ConnMaxIdleTime: dbConnMaxIdleTime,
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

func getEnvInt(key string, fallback int) (int, error) {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return parsed, nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}

	return parsed, nil
}

func defaultLogFormat(appEnv string) string {
	if strings.EqualFold(strings.TrimSpace(appEnv), "development") {
		return "text"
	}

	return "json"
}
