// Package database provides database connection management.
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/reginaldchiu/assetproof/internal/config"
)

const driverName = "pgx"

func Open(ctx context.Context, cfg config.DatabaseConfig) (*sql.DB, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, fmt.Errorf("invalid database configuration: %w", err)
	}

	db, err := sql.Open(driverName, buildDSN(cfg))
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	if err := db.PingContext(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, errors.Join(
				fmt.Errorf("ping PostgreSQL: %w", err),
				fmt.Errorf("close database connection: %w", closeErr),
			)
		}

		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return db, nil
}

func validateConfig(cfg config.DatabaseConfig) error {
	var errs []string

	if strings.TrimSpace(cfg.Host) == "" {
		errs = append(errs, "POSTGRES_HOST must not by empty")
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		errs = append(errs, "POSTGRES_PORT must be between 1 and 65535")
	}

	if strings.TrimSpace(cfg.User) == "" {
		errs = append(errs, "POSTGRES_USER must not be empty")
	}

	if cfg.Password == "" {
		errs = append(errs, "POSTGRES_PASSWORD must not be empty")
	}

	if strings.TrimSpace(cfg.Name) == "" {
		errs = append(errs, "POSTGRES_DB must not be empty")
	}

	switch cfg.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		errs = append(errs, "POSTGRES_SSLMODE is invalid")
	}

	if cfg.MaxOpenConns <= 0 {
		errs = append(errs, "POSTGRES_MAX_OPEN_CONNS must be greater than zero")
	}

	if cfg.MaxIdleConns < 0 {
		errs = append(errs, "POSTGRES_MAX_IDLE_CONNS must not be negative")
	}

	if cfg.MaxIdleConns > cfg.MaxOpenConns {
		errs = append(errs, "POSTGRES_MAX_IDLE_CONNS must not exceed POSTGRES_MAX_OPEN_CONNS")
	}

	if cfg.ConnMaxLifetime <= 0 {
		errs = append(errs, "POSTGRES_CONN_MAX_LIFETIME must be greater than zero")
	}

	if cfg.ConnMaxIdleTime <= 0 {
		errs = append(errs, "POSTGRES_CONN_MAX_IDLE_TIME must be greater than zero")
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}

	return nil
}

func buildDSN(cfg config.DatabaseConfig) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:   cfg.Name,
	}

	query := url.Values{}
	query.Set("sslmode", cfg.SSLMode)
	u.RawQuery = query.Encode()

	return u.String()
}
