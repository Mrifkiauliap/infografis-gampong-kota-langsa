package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application runtime settings loaded from environment variables.
type Config struct {
	AppEnv               string // local, test, production
	AppDebug             bool
	LogLevel             string // debug, info, warn, error
	LogFormat            string // text, json
	AppPort              string
	DBDSN                string
	JWTSecret            string
	JWTRefreshSecret     string
	JWTAccessTTL         time.Duration
	JWTRefreshTTL        time.Duration
	UploadDir            string
	MaxImageUploadBytes  int64
	MaxImportUploadBytes int64
	CORSAllowedOrigins   []string
	BootstrapAdminName   string
	BootstrapAdminEmail  string
	BootstrapAdminPass   string
	BootstrapStaffPass   string
	SeedRoleAccounts     bool
	AutoMigrate          bool
}

// Load reads .env if present and constructs a validated Config.
func Load() (Config, error) {
	_ = godotenv.Load()

	appEnv := normalizeEnv(getEnv("APP_ENV", "local"))
	defaultDebug := appEnv != "production"
	appDebug := getEnvBool("APP_DEBUG", defaultDebug)

	defaultLogLevel := "info"
	if appDebug {
		defaultLogLevel = "debug"
	}
	defaultLogFormat := "text"
	if appEnv == "production" {
		defaultLogFormat = "json"
	}

	accessMinutes := getEnvInt("JWT_ACCESS_TTL_MINUTES", 15)
	refreshHours := getEnvInt("JWT_REFRESH_TTL_HOURS", 168)
	maxImgMB := getEnvInt("MAX_IMAGE_UPLOAD_MB", 5)
	maxImportMB := getEnvInt("MAX_IMPORT_UPLOAD_MB", 10)

	jwtSecret := os.Getenv("JWT_SECRET")
	refreshSecret := getEnv("JWT_REFRESH_SECRET", jwtSecret)

	bootstrapAdminPass := os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	cfg := Config{
		AppEnv:               appEnv,
		AppDebug:             appDebug,
		LogLevel:             strings.ToLower(getEnv("LOG_LEVEL", defaultLogLevel)),
		LogFormat:            strings.ToLower(getEnv("LOG_FORMAT", defaultLogFormat)),
		AppPort:              getEnv("APP_PORT", "8080"),
		DBDSN:                os.Getenv("DB_DSN"),
		JWTSecret:            jwtSecret,
		JWTRefreshSecret:     refreshSecret,
		JWTAccessTTL:         time.Duration(accessMinutes) * time.Minute,
		JWTRefreshTTL:        time.Duration(refreshHours) * time.Hour,
		UploadDir:            getEnv("UPLOAD_DIR", "./storage/uploads"),
		MaxImageUploadBytes:  int64(maxImgMB) * 1024 * 1024,
		MaxImportUploadBytes: int64(maxImportMB) * 1024 * 1024,
		CORSAllowedOrigins:   splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		BootstrapAdminName:   os.Getenv("BOOTSTRAP_ADMIN_NAME"),
		BootstrapAdminEmail:  os.Getenv("BOOTSTRAP_ADMIN_EMAIL"),
		BootstrapAdminPass:   bootstrapAdminPass,
		BootstrapStaffPass:   getEnv("BOOTSTRAP_STAFF_PASSWORD", bootstrapAdminPass),
		SeedRoleAccounts:     getEnvBool("SEED_ROLE_ACCOUNTS", appEnv != "production"),
		AutoMigrate:          getEnvBool("AUTO_MIGRATE", true),
	}

	if cfg.DBDSN == "" {
		return Config{}, fmt.Errorf("DB_DSN is required")
	}
	if len(cfg.JWTSecret) < 16 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}
	if len(cfg.JWTRefreshSecret) < 16 {
		return Config{}, fmt.Errorf("JWT_REFRESH_SECRET must be at least 16 characters")
	}

	return cfg, nil
}

func normalizeEnv(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "production", "prod":
		return "production"
	case "test", "testing", "staging":
		return "test"
	case "local", "dev", "development", "":
		return "local"
	default:
		return "local"
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
