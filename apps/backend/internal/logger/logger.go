package logger

import (
	"log/slog"
	"os"
	"strings"

	"github.com/langsa-gampong/infografis-backend/internal/config"
)

// Init configures the global slog logger according to APP_ENV, APP_DEBUG, LOG_LEVEL, and LOG_FORMAT.
func Init(cfg config.Config) *slog.Logger {
	level := parseLevel(cfg.LogLevel, cfg.AppDebug)
	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: cfg.AppDebug,
	}

	var handler slog.Handler
	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	log := slog.New(handler).With(
		slog.String("env", cfg.AppEnv),
	)
	slog.SetDefault(log)
	return log
}

func parseLevel(raw string, debug bool) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		if debug {
			return slog.LevelDebug
		}
		return slog.LevelInfo
	}
}
