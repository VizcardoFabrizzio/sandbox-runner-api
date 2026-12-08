package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppEnv   string
	HTTPPort int
	LogLevel string
	DB       DB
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

	return Config{
		AppEnv:   stringEnv("APP_ENV", "development"),
		HTTPPort: port,
		LogLevel: stringEnv("LOG_LEVEL", "info"),
		DB: DB{
			Host:     stringEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     stringEnv("DB_USER", "sandbox"),
			Password: stringEnv("DB_PASSWORD", "sandbox"),
			Name:     stringEnv("DB_NAME", "sandbox_runner"),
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
