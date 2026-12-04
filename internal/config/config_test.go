package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "uses development defaults",
			want: Config{
				App: AppConfig{
					Name: defaultAppName,
					Env:  defaultAppEnv,
				},
				HTTP: HTTPConfig{
					Addr: defaultHTTPAddr,
				},
				Log: LogConfig{
					Level:  "info",
					Format: "text",
				},
				Database: defaultDatabaseConfig(),
			},
		},
		{
			name: "uses production JSON format by default",
			env: map[string]string{
				"APP_ENV": "production",
			},
			want: Config{
				App: AppConfig{
					Name: defaultAppName,
					Env:  "production",
				},
				HTTP: HTTPConfig{
					Addr: defaultHTTPAddr,
				},
				Log: LogConfig{
					Level:  "info",
					Format: "json",
				},
				Database: defaultDatabaseConfig(),
			},
		},
		{
			name: "loads custom values",
			env: map[string]string{
				"APP_NAME":   "assetproof-test",
				"APP_ENV":    "test",
				"HTTP_ADDR":  ":9090",
				"LOG_LEVEL":  "debug",
				"LOG_FORMAT": "text",

				"POSTGRES_HOST":               "db.example.com",
				"POSTGRES_PORT":               "5433",
				"POSTGRES_USER":               "custom_user",
				"POSTGRES_PASSWORD":           "secret",
				"POSTGRES_DB":                 "assetproof_staging",
				"POSTGRES_SSLMODE":            "require",
				"POSTGRES_MAX_OPEN_CONNS":     "50",
				"POSTGRES_MAX_IDLE_CONNS":     "10",
				"POSTGRES_CONN_MAX_LIFETIME":  "10m",
				"POSTGRES_CONN_MAX_IDLE_TIME": "3m",
			},
			want: Config{
				App: AppConfig{
					Name: "assetproof-test",
					Env:  "test",
				},
				HTTP: HTTPConfig{
					Addr: ":9090",
				},
				Log: LogConfig{
					Level:  "debug",
					Format: "text",
				},
				Database: DatabaseConfig{
					Host:            "db.example.com",
					Port:            5433,
					User:            "custom_user",
					Password:        "secret",
					Name:            "assetproof_staging",
					SSLMode:         "require",
					MaxOpenConns:    50,
					MaxIdleConns:    10,
					ConnMaxLifetime: 10 * time.Minute,
					ConnMaxIdleTime: 3 * time.Minute,
				},
			},
		},
		{
			name: "explicit log format override environment default",
			env: map[string]string{
				"APP_ENV":    "production",
				"LOG_FORMAT": "text",
			},
			want: Config{
				App: AppConfig{
					Name: defaultAppName,
					Env:  "production",
				},
				HTTP: HTTPConfig{
					Addr: defaultHTTPAddr,
				},
				Log: LogConfig{
					Level:  "info",
					Format: "text",
				},
				Database: defaultDatabaseConfig(),
			},
		},
		{
			name: "empty log values use defaults",
			env: map[string]string{
				"APP_ENV":    "development",
				"LOG_LEVEL":  "",
				"LOG_FORMAT": "",
			},
			want: Config{
				App: AppConfig{
					Name: "assetproof-api",
					Env:  "development",
				},
				HTTP: HTTPConfig{
					Addr: ":8080",
				},
				Log: LogConfig{
					Level:  "info",
					Format: "text",
				},
				Database: defaultDatabaseConfig(),
			},
		},
		{
			name: "rejects invalid postgres port",
			env: map[string]string{
				"POSTGRES_PORT": "invalid",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid max open connections",
			env: map[string]string{
				"POSTGRES_MAX_OPEN_CONNS": "invalid",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid max idle connections",
			env: map[string]string{
				"POSTGRES_MAX_IDLE_CONNS": "invalid",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid connection max lifetime",
			env: map[string]string{
				"POSTGRES_CONN_MAX_LIFETIME": "invalid",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid connection max idle time",
			env: map[string]string{
				"POSTGRES_CONN_MAX_IDLE_TIME": "invalid",
			},
			wantErr: true,
		},
		{
			name: "rejects empty app name",
			env: map[string]string{
				"APP_NAME": "",
			},
			wantErr: true,
		},
		{
			name: "rejects empty app environment",
			env: map[string]string{
				"APP_ENV": "",
			},
			wantErr: true,
		},
		{
			name: "rejects empty HTTP address",
			env: map[string]string{
				"HTTP_ADDR": "",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid log level",
			env: map[string]string{
				"LOG_LEVEL": "trace",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid log format",
			env: map[string]string{
				"LOG_FORMAT": "xml",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{
				"APP_NAME",
				"APP_ENV",
				"HTTP_ADDR",
				"LOG_LEVEL",
				"LOG_FORMAT",
			} {
				unsetEnv(t, key)
			}

			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			got, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Fatal("Load() expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid configuration",
			config: Config{
				App: AppConfig{
					Name: "assetproof-test",
					Env:  "development",
				},
				HTTP: HTTPConfig{
					Addr: ":8080",
				},
				Log: LogConfig{
					Level:  "info",
					Format: "text",
				},
			},
		},
		{
			name: "invalid log level",
			config: Config{
				App:  AppConfig{Name: "test", Env: "development"},
				HTTP: HTTPConfig{Addr: ":8080"},
				Log: LogConfig{
					Level:  "trace",
					Format: "text",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid log format",
			config: Config{
				App:  AppConfig{Name: "test", Env: "development"},
				HTTP: HTTPConfig{Addr: ":8080"},
				Log: LogConfig{
					Level:  "info",
					Format: "xml",
				},
			},
			wantErr: true,
		},
		{
			name: "empty app name",
			config: Config{
				App: AppConfig{
					Name: "",
					Env:  "development",
				},
				HTTP: HTTPConfig{
					Addr: ":8080",
				},
			},
			wantErr: true,
		},
		{
			name: "whitespace app name",
			config: Config{
				App: AppConfig{
					Name: "     ",
					Env:  "development",
				},
				HTTP: HTTPConfig{
					Addr: ":8080",
				},
			},
			wantErr: true,
		},
		{
			name: "empty app environment",
			config: Config{
				App: AppConfig{
					Name: "assetproof-test",
					Env:  "",
				},
				HTTP: HTTPConfig{
					Addr: ":8080",
				},
			},
			wantErr: true,
		},
		{
			name: "empty HTTP address",
			config: Config{
				App: AppConfig{
					Name: "assetproof-test",
					Env:  "development",
				},
				HTTP: HTTPConfig{
					Addr: "",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr && err == nil {
				t.Fatal("Validate() expected an error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() unexpected error: %v", err)
			}
		})
	}
}

func defaultDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "assetproof",
		Password:        "",
		Name:            "assetproof",
		SSLMode:         "disable",
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()

	value, exists := os.LookupEnv(key)

	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("Unsetenv(%q): %v", key, err)
	}

	t.Cleanup(func() {
		var err error

		if exists {
			err = os.Setenv(key, value)
		} else {
			err = os.Unsetenv(key)
		}

		if err != nil {
			t.Errorf("restore environment variable %q: %v", key, err)
		}
	})
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		"APP_NAME",
		"APP_ENV",
		"HTTP_ADDR",
		"LOG_LEVEL",
		"LOG_FORMAT",
		"POSTGRES_HOST",
		"POSTGRES_PORT",
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_DB",
		"POSTGRES_SSLMODE",
		"POSTGRES_MAX_OPEN_CONNS",
		"POSTGRES_MAX_IDLE_CONNS",
		"POSTGRES_CONN_MAX_LIFETIME",
		"POSTGRES_CONN_MAX_IDLE_TIME",
	}

	for _, key := range keys {
		unsetEnv(t, key)
	}
}
