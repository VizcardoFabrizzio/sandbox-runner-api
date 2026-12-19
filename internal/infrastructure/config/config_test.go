package config

import (
	"os"
	"strings"
	"testing"
)

var configEnvKeys = []string{
	"APP_ENV",
	"HTTP_PORT",
	"LOG_LEVEL",
	"RUNNER",
	"API_KEY",
	"RATE_LIMIT_PER_MINUTE",
	"MAX_CONCURRENCY",
	"DB_HOST",
	"DB_PORT",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"MAX_BODY_BYTES",
	"MAX_CODE_BYTES",
	"MIN_TIMEOUT_MS",
	"DEFAULT_TIMEOUT_MS",
	"MAX_TIMEOUT_MS",
	"MIN_MEMORY_MB",
	"DEFAULT_MEMORY_MB",
	"MAX_MEMORY_MB",
	"MAX_OUTPUT_BYTES",
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range configEnvKeys {
		value, ok := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		t.Cleanup(func() {
			if ok {
				_ = os.Setenv(key, value)
				return
			}
			_ = os.Unsetenv(key)
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("API_KEY", "test-key")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.AppEnv != "development" || cfg.HTTPPort != 8080 || cfg.LogLevel != "info" {
		t.Fatalf("unexpected server config: %+v", cfg)
	}
	if cfg.Runner != "local" || cfg.APIKey != "test-key" {
		t.Fatalf("unexpected auth/runner config: %+v", cfg)
	}
	if cfg.RateLimitPerMinute != 10 || cfg.MaxConcurrency != 4 || cfg.MaxBodyBytes != 131072 {
		t.Fatalf("unexpected request limits: %+v", cfg)
	}
	if cfg.DB.Host != "localhost" || cfg.DB.Port != 3306 || cfg.DB.User != "sandbox" || cfg.DB.Password != "sandbox" || cfg.DB.Name != "sandbox_runner" {
		t.Fatalf("unexpected DB config: %+v", cfg.DB)
	}

	if cfg.Limits.MaxCodeBytes != 65536 ||
		cfg.Limits.MinTimeoutMS != 100 ||
		cfg.Limits.DefaultTimeoutMS != 5000 ||
		cfg.Limits.MaxTimeoutMS != 5000 ||
		cfg.Limits.MinMemoryMB != 16 ||
		cfg.Limits.DefaultMemoryMB != 128 ||
		cfg.Limits.MaxMemoryMB != 256 ||
		cfg.Limits.MaxOutputBytes != 65536 {
		t.Fatalf("unexpected limits: %+v", cfg.Limits)
	}
}

func TestLoadOverrides(t *testing.T) {
	clearConfigEnv(t)

	overrides := map[string]string{
		"APP_ENV":               "test",
		"HTTP_PORT":             "9090",
		"LOG_LEVEL":             "debug",
		"RUNNER":                "docker",
		"API_KEY":               "secret-key",
		"RATE_LIMIT_PER_MINUTE": "7",
		"MAX_CONCURRENCY":       "2",
		"DB_HOST":               "db",
		"DB_PORT":               "3307",
		"DB_USER":               "user",
		"DB_PASSWORD":           "pass",
		"DB_NAME":               "name",
		"MAX_BODY_BYTES":        "1000",
		"MAX_CODE_BYTES":        "2000",
		"MIN_TIMEOUT_MS":        "50",
		"DEFAULT_TIMEOUT_MS":    "1500",
		"MAX_TIMEOUT_MS":        "3000",
		"MIN_MEMORY_MB":         "32",
		"DEFAULT_MEMORY_MB":     "64",
		"MAX_MEMORY_MB":         "128",
		"MAX_OUTPUT_BYTES":      "4096",
	}
	for key, value := range overrides {
		t.Setenv(key, value)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.AppEnv != "test" || cfg.HTTPPort != 9090 || cfg.LogLevel != "debug" {
		t.Fatalf("unexpected server config: %+v", cfg)
	}
	if cfg.Runner != "docker" || cfg.APIKey != "secret-key" {
		t.Fatalf("unexpected auth/runner config: %+v", cfg)
	}
	if cfg.RateLimitPerMinute != 7 || cfg.MaxConcurrency != 2 || cfg.MaxBodyBytes != 1000 {
		t.Fatalf("unexpected request limits: %+v", cfg)
	}
	if cfg.DB.Host != "db" || cfg.DB.Port != 3307 || cfg.DB.User != "user" || cfg.DB.Password != "pass" || cfg.DB.Name != "name" {
		t.Fatalf("unexpected DB config: %+v", cfg.DB)
	}
	if cfg.Limits.MaxCodeBytes != 2000 ||
		cfg.Limits.MinTimeoutMS != 50 ||
		cfg.Limits.DefaultTimeoutMS != 1500 ||
		cfg.Limits.MaxTimeoutMS != 3000 ||
		cfg.Limits.MinMemoryMB != 32 ||
		cfg.Limits.DefaultMemoryMB != 64 ||
		cfg.Limits.MaxMemoryMB != 128 ||
		cfg.Limits.MaxOutputBytes != 4096 {
		t.Fatalf("unexpected limits: %+v", cfg.Limits)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr string
	}{
		{name: "runner", key: "RUNNER", value: "vm", wantErr: "RUNNER must be local or docker"},
		{name: "missing api key", key: "API_KEY", value: "", wantErr: "API_KEY is required"},
		{name: "rate limit", key: "RATE_LIMIT_PER_MINUTE", value: "0", wantErr: "RATE_LIMIT_PER_MINUTE must be greater than 0"},
		{name: "max concurrency", key: "MAX_CONCURRENCY", value: "0", wantErr: "MAX_CONCURRENCY must be greater than 0"},
		{name: "http port", key: "HTTP_PORT", value: "abc", wantErr: "HTTP_PORT must be a number"},
		{name: "db port", key: "DB_PORT", value: "abc", wantErr: "DB_PORT must be a number"},
		{name: "max body", key: "MAX_BODY_BYTES", value: "abc", wantErr: "MAX_BODY_BYTES must be a number"},
		{name: "max output", key: "MAX_OUTPUT_BYTES", value: "abc", wantErr: "MAX_OUTPUT_BYTES must be a number"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("API_KEY", "test-key")
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}
