// Package config reads the server settings from the environment.
package config

import (
	"fmt"
	"log/slog"
	"strings"
)

// Config is the process configuration.
type Config struct {
	Addr        string
	DatabaseURL string
	TokenSecret string
	// CORSOrigins are the web origins allowed to call the API.
	CORSOrigins []string
	// TrustProxy takes client addresses from X-Forwarded-For.
	TrustProxy bool
	LogLevel   slog.Level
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
	for _, origin := range strings.Split(getenv("APP_CORS_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, origin)
		}
	}
	cfg.TrustProxy = getenv("APP_TRUST_PROXY") == "true"
	return cfg, nil
}
