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

	CatalogTable          string
	SyncTable             string
	OrdersTable           string
	MainStoreBaseURL      string
	MainStoreTokenParam   string
	MainStoreBrandIDParam string
	MainStoreToken        string
	MainStoreBrandID      string
	AWSRegion             string
}

// Load reads configuration from environment variables with safe defaults.
func Load() Config {
	return Config{
		Env:                   getenv("APP_ENV", "dev"),
		Port:                  getenv("PORT", "8080"),
		LogLevel:              parseLevel(getenv("LOG_LEVEL", "info")),
		CatalogTable:          getenv("CATALOG_TABLE", "afrodita-dev-catalog"),
		SyncTable:             getenv("SYNC_TABLE", "afrodita-dev-sync"),
		OrdersTable:           getenv("ORDERS_TABLE", "afrodita-dev-orders"),
		MainStoreBaseURL:      getenv("MAINSTORE_BASE_URL", "https://ec-shop.store"),
		MainStoreTokenParam:   getenv("MAINSTORE_TOKEN_PARAM", "/afrodita/dev/mainstore/token"),
		MainStoreBrandIDParam: getenv("MAINSTORE_BRAND_ID_PARAM", "/afrodita/dev/mainstore/brand-id"),
		MainStoreToken:        getenv("MAINSTORE_TOKEN", ""),
		MainStoreBrandID:      getenv("MAINSTORE_BRAND_ID", ""),
		AWSRegion:             getenv("AWS_REGION", "us-east-1"),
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
