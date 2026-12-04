package database

import (
	"testing"
	"time"

	"github.com/reginaldchiu/assetproof/internal/config"
)

func validConfig() config.DatabaseConfig {
	return config.DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "assetproof",
		Password:        "test-password",
		Name:            "assetproof",
		SSLMode:         "disable",
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*config.DatabaseConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},
		{
			name: "empty host",
			modify: func(c *config.DatabaseConfig) {
				c.Host = ""
			},
			wantErr: true,
		},
		{
			name: "invalid port",
			modify: func(c *config.DatabaseConfig) {
				c.Port = 70000
			},
			wantErr: true,
		},
		{
			name: "empty username",
			modify: func(c *config.DatabaseConfig) {
				c.User = ""
			},
			wantErr: true,
		},
		{
			name: "empty password",
			modify: func(c *config.DatabaseConfig) {
				c.Password = ""
			},
			wantErr: true,
		},
		{
			name: "empty database name",
			modify: func(c *config.DatabaseConfig) {
				c.Name = ""
			},
			wantErr: true,
		},
		{
			name: "invalid SSL mode",
			modify: func(c *config.DatabaseConfig) {
				c.SSLMode = "invalid"
			},
			wantErr: true,
		},
		{
			name: "zero maximum open connections",
			modify: func(c *config.DatabaseConfig) {
				c.MaxOpenConns = 0
			},
			wantErr: true,
		},
		{
			name: "negative maximum idle connections",
			modify: func(c *config.DatabaseConfig) {
				c.MaxIdleConns = -1
			},
			wantErr: true,
		},
		{
			name: "idle connections exceed open connections",
			modify: func(c *config.DatabaseConfig) {
				c.MaxIdleConns = 30
			},
			wantErr: true,
		},
		{
			name: "invalid connection lifetime",
			modify: func(c *config.DatabaseConfig) {
				c.ConnMaxLifetime = 0
			},
			wantErr: true,
		},
		{
			name: "invalid connection idle time",
			modify: func(c *config.DatabaseConfig) {
				c.ConnMaxIdleTime = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()

			if tt.modify != nil {
				tt.modify(&cfg)
			}

			err := validateConfig(cfg)

			if tt.wantErr && err == nil {
				t.Fatal("validateConfig() expected an error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("validateConfig() unexpected error: %v", err)
			}
		})
	}
}
