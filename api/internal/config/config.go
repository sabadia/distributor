// Package config reads the server settings from the environment.
package config

import (
	"fmt"
	"log/slog"
)

// Config is the process configuration.
type Config struct {
	Addr        string
	DatabaseURL string
	TokenSecret string
	LogLevel    slog.Level
}

// Load builds a Config from getenv, applying defaults for unset values.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{Addr: ":8080", LogLevel: slog.LevelInfo}
	if v := getenv("APP_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := getenv("APP_LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			return Config{}, fmt.Errorf("APP_LOG_LEVEL: %w", err)
		}
	}
	cfg.DatabaseURL = getenv("APP_DATABASE_URL")
	cfg.TokenSecret = getenv("APP_TOKEN_SECRET")
	return cfg, nil
}
