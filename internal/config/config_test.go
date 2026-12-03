package config

import (
	"os"
	"testing"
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
			},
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
