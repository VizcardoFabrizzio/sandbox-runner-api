package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type Config struct {
	AppEnv       string
	HTTPPort     int
	LogLevel     string
	Runner       string
	DB           DB
	MaxBodyBytes int64
	Limits       entity.Limits
}

type DB struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

func Load() (Config, error) {
	port, err := intEnv("HTTP_PORT", 8080)
	if err != nil {
		return Config{}, err
	}

	dbPort, err := intEnv("DB_PORT", 3306)
	if err != nil {
		return Config{}, err
	}

	maxCodeBytes, err := intEnv("MAX_CODE_BYTES", 65536)
	if err != nil {
		return Config{}, err
	}

	minTimeoutMS, err := intEnv("MIN_TIMEOUT_MS", 100)
	if err != nil {
		return Config{}, err
	}

	defaultTimeoutMS, err := intEnv("DEFAULT_TIMEOUT_MS", 3000)
	if err != nil {
		return Config{}, err
	}

	maxTimeoutMS, err := intEnv("MAX_TIMEOUT_MS", 5000)
	if err != nil {
		return Config{}, err
	}

	minMemoryMB, err := intEnv("MIN_MEMORY_MB", 16)
	if err != nil {
		return Config{}, err
	}

	defaultMemoryMB, err := intEnv("DEFAULT_MEMORY_MB", 128)
	if err != nil {
		return Config{}, err
	}

	maxMemoryMB, err := intEnv("MAX_MEMORY_MB", 256)
	if err != nil {
		return Config{}, err
	}

	maxOutputBytes, err := intEnv("MAX_OUTPUT_BYTES", 65536)
	if err != nil {
		return Config{}, err
	}

	maxBodyBytes, err := int64Env("MAX_BODY_BYTES", 131072)
	if err != nil {
		return Config{}, err
	}

	runner := stringEnv("RUNNER", "local")
	if runner != "local" && runner != "docker" {
		return Config{}, fmt.Errorf("RUNNER must be local or docker")
	}

	return Config{
		AppEnv:       stringEnv("APP_ENV", "development"),
		HTTPPort:     port,
		LogLevel:     stringEnv("LOG_LEVEL", "info"),
		Runner:       runner,
		MaxBodyBytes: maxBodyBytes,
		DB: DB{
			Host:     stringEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     stringEnv("DB_USER", "sandbox"),
			Password: stringEnv("DB_PASSWORD", "sandbox"),
			Name:     stringEnv("DB_NAME", "sandbox_runner"),
		},
		Limits: entity.Limits{
			MaxCodeBytes:     maxCodeBytes,
			MinTimeoutMS:     minTimeoutMS,
			DefaultTimeoutMS: defaultTimeoutMS,
			MaxTimeoutMS:     maxTimeoutMS,
			MinMemoryMB:      minMemoryMB,
			DefaultMemoryMB:  defaultMemoryMB,
			MaxMemoryMB:      maxMemoryMB,
			MaxOutputBytes:   maxOutputBytes,
		},
	}, nil
}

func stringEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func intEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}
	return n, nil
}

func int64Env(key string, fallback int64) (int64, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}
	return n, nil
}
