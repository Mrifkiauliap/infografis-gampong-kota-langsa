package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/langsa-gampong/infografis-backend/internal/config"
	"github.com/langsa-gampong/infografis-backend/internal/database"
	"github.com/langsa-gampong/infografis-backend/internal/logger"
	"github.com/langsa-gampong/infografis-backend/internal/modules/auth"
	"github.com/langsa-gampong/infografis-backend/internal/server"
	"github.com/langsa-gampong/infografis-backend/migrations"
)

func main() {
	resetDB := flag.Bool("reset-db", false, "jalankan down migrations lalu migrate ulang (khusus non-production)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("gagal memuat konfigurasi", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Init(cfg)
	slog.Info("konfigurasi aplikasi dimuat",
		slog.Bool("debug", cfg.AppDebug),
		slog.String("log_level", cfg.LogLevel),
		slog.String("log_format", cfg.LogFormat),
		slog.String("port", cfg.AppPort),
	)

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		slog.Error("gagal membuat direktori upload", slog.String("upload_dir", cfg.UploadDir), slog.Any("error", err))
		os.Exit(1)
	}

	ctx := context.Background()
	db, err := database.OpenMySQL(ctx, cfg.DBDSN)
	if err != nil {
		slog.Error("gagal terhubung ke MySQL/MariaDB", slog.Any("error", err))
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("koneksi MySQL/MariaDB berhasil")

	if *resetDB {
		if cfg.AppEnv == "production" {
			slog.Error("-reset-db ditolak pada APP_ENV=production")
			os.Exit(1)
		}
		reverted, err := database.ResetMigrations(ctx, cfg.DBDSN, migrations.FS)
		if err != nil {
			slog.Error("gagal reset migrasi database", slog.Any("error", err))
			os.Exit(1)
		}
		slog.Warn("migrasi database di-reset", slog.Any("reverted", reverted))

		applied, err := database.RunMigrations(ctx, cfg.DBDSN, migrations.FS)
		if err != nil {
			slog.Error("gagal menjalankan ulang migrasi database", slog.Any("error", err))
			os.Exit(1)
		}
		slog.Info("migrasi ulang diterapkan", slog.Any("applied", applied))

		if err := auth.EnsureBootstrapAdmin(ctx, db, cfg.BootstrapAdminName, cfg.BootstrapAdminEmail, cfg.BootstrapAdminPass); err != nil {
			slog.Warn("bootstrap admin gagal", slog.Any("error", err))
		}
		if err := auth.EnsureBootstrapRoleAccounts(ctx, db, cfg.SeedRoleAccounts, cfg.BootstrapStaffPass); err != nil {
			slog.Warn("bootstrap akun peran gagal", slog.Any("error", err))
		}
		return
	}

	if cfg.AutoMigrate {
		applied, err := database.RunMigrations(ctx, cfg.DBDSN, migrations.FS)
		if err != nil {
			slog.Error("gagal menjalankan migrasi database", slog.Any("error", err))
			os.Exit(1)
		}
		if len(applied) > 0 {
			slog.Info("migrasi database diterapkan", slog.Any("applied", applied))
		}
	}

	if err := auth.EnsureBootstrapAdmin(ctx, db, cfg.BootstrapAdminName, cfg.BootstrapAdminEmail, cfg.BootstrapAdminPass); err != nil {
		slog.Warn("bootstrap admin gagal", slog.Any("error", err))
	}
	if err := auth.EnsureBootstrapRoleAccounts(ctx, db, cfg.SeedRoleAccounts, cfg.BootstrapStaffPass); err != nil {
		slog.Warn("bootstrap akun peran gagal", slog.Any("error", err))
	}

	authStore := auth.NewMySQLStore(db)
	router := server.NewRouter(cfg, db, authStore)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("server API siap menerima request", slog.String("addr", "http://localhost:"+cfg.AppPort))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server HTTP berhenti karena error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	slog.Info("mematikan server dengan aman...")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("error saat shutdown server", slog.Any("error", err))
	}
}
