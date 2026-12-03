package config

import (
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
			name: "uses default values",
			want: Config{
				App: AppConfig{
					Name: defaultAppName,
					Env:  defaultAppEnv,
				},
				HTTP: HTTPConfig{
					Addr: defaultHTTPAddr,
				},
			},
		},
		{
			name: "loads custom values",
			env: map[string]string{
				"APP_NAME":  "assetproof-test",
				"APP_ENV":   "test",
				"HTTP_ADDR": ":9090",
			},
			want: Config{
				App: AppConfig{
					Name: "assetproof-test",
					Env:  "test",
				},
				HTTP: HTTPConfig{
					Addr: ":9090",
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_NAME", defaultAppName)
			t.Setenv("APP_ENV", defaultAppEnv)
			t.Setenv("HTTP_ADDR", defaultHTTPAddr)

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
			},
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
