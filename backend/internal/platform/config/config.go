package config

import (
	"log/slog"
	"os"
	"strconv"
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

	PaymentQueueURL    string
	PaymentMaxAttempts int

	EcshopWebhookSecretParam string
	EcshopWebhookSecret      string

	EcshopComplaintsURL        string
	EcshopComplaintsTokenParam string
	EcshopComplaintsToken      string

	CleanupPendingAfterHours  int
	CleanupReservedAfterHours int

	AllowedOrigins []string
}

// Load reads configuration from environment variables with safe defaults.
func Load() Config {
	env := getenv("APP_ENV", "dev")

	return Config{
		Env:                        env,
		Port:                       getenv("PORT", "8080"),
		LogLevel:                   parseLevel(getenv("LOG_LEVEL", "info")),
		CatalogTable:               getenv("CATALOG_TABLE", "afrodita-dev-catalog"),
		SyncTable:                  getenv("SYNC_TABLE", "afrodita-dev-sync"),
		OrdersTable:                getenv("ORDERS_TABLE", "afrodita-dev-orders"),
		MainStoreBaseURL:           getenv("MAINSTORE_BASE_URL", "https://ec-shop.store"),
		MainStoreTokenParam:        getenv("MAINSTORE_TOKEN_PARAM", "/afrodita/dev/mainstore/token"),
		MainStoreBrandIDParam:      getenv("MAINSTORE_BRAND_ID_PARAM", "/afrodita/dev/mainstore/brand-id"),
		MainStoreToken:             getenv("MAINSTORE_TOKEN", ""),
		MainStoreBrandID:           getenv("MAINSTORE_BRAND_ID", ""),
		AWSRegion:                  getenv("AWS_REGION", "us-east-1"),
		CulqiBaseURL:               getenv("CULQI_BASE_URL", "https://api.culqi.com"),
		CulqiSecretKeyParam:        getenv("CULQI_SECRET_KEY_PARAM", "/afrodita/dev/culqi/secret-key"),
		CulqiSecretKey:             getenv("CULQI_SECRET_KEY", ""),
		CulqiFake:                  parseBool(getenv("CULQI_FAKE", "true")),
		CheckoutDryRun:             parseBool(getenv("CHECKOUT_DRY_RUN", getenv("CULQI_FAKE", "true"))),
		PaymentQueueURL:            getenv("PAYMENT_QUEUE_URL", ""),
		PaymentMaxAttempts:         parseInt(getenv("PAYMENT_MAX_ATTEMPTS", "5"), 5),
		EcshopWebhookSecretParam:   getenv("ECSHOP_WEBHOOK_SECRET_PARAM", "/afrodita/"+env+"/ecshop/webhook-secret"),
		EcshopWebhookSecret:        getenv("ECSHOP_WEBHOOK_SECRET", ""),
		EcshopComplaintsURL:        getenv("ECSHOP_COMPLAINTS_URL", "https://ec-shop.store/api/v1/complaints"),
		EcshopComplaintsTokenParam: getenv("ECSHOP_COMPLAINTS_TOKEN_PARAM", "/afrodita/"+env+"/ecshop/complaints-token"),
		EcshopComplaintsToken:      getenv("ECSHOP_COMPLAINTS_TOKEN", ""),
		CleanupPendingAfterHours:   parseInt(getenv("CLEANUP_PENDING_AFTER_HOURS", "24"), 24),
		CleanupReservedAfterHours:  parseInt(getenv("CLEANUP_RESERVED_AFTER_HOURS", "2"), 2),
		AllowedOrigins:             parseCSV(getenv("ALLOWED_ORIGINS", "http://localhost:5173")),
	}
}

func parseCSV(raw string) []string {
	values := make([]string, 0)
	for _, value := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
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

func parseInt(raw string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < 1 {
		return fallback
	}
	return value
}
