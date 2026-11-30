package config_test

import (
	"testing"

	"github.com/langsa-gampong/infografis-backend/internal/config"
)

func TestAppEnvAndDebugDefaults(t *testing.T) {
	t.Setenv("DB_DSN", "user:pass@tcp(127.0.0.1:3306)/db?parseTime=True")
	t.Setenv("JWT_SECRET", "super-secret-jwt-key-1234")
	t.Setenv("APP_DEBUG", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

	t.Setenv("APP_ENV", "local")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load local config: %v", err)
	}
	if cfg.AppEnv != "local" || !cfg.AppDebug || cfg.LogLevel != "debug" || cfg.LogFormat != "text" {
		t.Fatalf("unexpected local defaults: %+v", cfg)
	}

	t.Setenv("APP_ENV", "test")
	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("load test config: %v", err)
	}
	if cfg.AppEnv != "test" || !cfg.AppDebug || cfg.LogLevel != "debug" || cfg.LogFormat != "text" {
		t.Fatalf("unexpected test defaults: %+v", cfg)
	}

	t.Setenv("APP_ENV", "production")
	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("load production config: %v", err)
	}
	if cfg.AppEnv != "production" || cfg.AppDebug || cfg.LogLevel != "info" || cfg.LogFormat != "json" {
		t.Fatalf("unexpected production defaults: %+v", cfg)
	}
}
