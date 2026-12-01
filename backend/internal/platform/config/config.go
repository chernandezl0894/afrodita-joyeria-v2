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

	CulqiBaseURL        string
	CulqiSecretKeyParam string
	CulqiSecretKey      string
	CulqiFake           bool
	CheckoutDryRun      bool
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
		CulqiBaseURL:          getenv("CULQI_BASE_URL", "https://api.culqi.com"),
		CulqiSecretKeyParam:   getenv("CULQI_SECRET_KEY_PARAM", "/afrodita/dev/culqi/secret-key"),
		CulqiSecretKey:        getenv("CULQI_SECRET_KEY", ""),
		CulqiFake:             parseBool(getenv("CULQI_FAKE", "true")),
		CheckoutDryRun:        parseBool(getenv("CHECKOUT_DRY_RUN", getenv("CULQI_FAKE", "true"))),
	}
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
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
