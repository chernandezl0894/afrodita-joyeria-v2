package config

import (
	"log/slog"
	"os"
	"strings"
)

// Config holds runtime configuration shared by the API binary.
type Config struct {
	Env      string
	Port     string
	LogLevel slog.Level
}

// Load reads configuration from environment variables with safe defaults.
func Load() Config {
	return Config{
		Env:      getenv("APP_ENV", "dev"),
		Port:     getenv("PORT", "8080"),
		LogLevel: parseLevel(getenv("LOG_LEVEL", "info")),
	}
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func parseLevel(raw string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(raw)); err != nil {
		return slog.LevelInfo
	}
	return level
}
