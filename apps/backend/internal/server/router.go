package server

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/langsa-gampong/infografis-backend/internal/config"
	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/modules/auth"
	"github.com/langsa-gampong/infografis-backend/internal/modules/evacuation"
	"github.com/langsa-gampong/infografis-backend/internal/modules/gampong"
	"github.com/langsa-gampong/infografis-backend/internal/modules/health"
	"github.com/langsa-gampong/infografis-backend/internal/modules/importer"
	"github.com/langsa-gampong/infografis-backend/internal/modules/infrastructure"
	"github.com/langsa-gampong/infografis-backend/internal/modules/layers"
	"github.com/langsa-gampong/infografis-backend/internal/modules/media"
	"github.com/langsa-gampong/infografis-backend/internal/modules/rbac"
	"github.com/langsa-gampong/infografis-backend/internal/modules/users"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// NewRouter builds the HTTP router with structured slog logging, panic recovery, auth, and RBAC routes.
func NewRouter(cfg config.Config, db *sql.DB, authRepo auth.Repository) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestLogger())
	r.Use(middleware.Recoverer(cfg.AppDebug))
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.ErrorWithAudit(w, r, http.StatusNotFound, "Endpoint tidak ditemukan")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.ErrorWithAudit(w, r, http.StatusMethodNotAllowed, "Method HTTP tidak diizinkan")
	})

	healthHandler := health.NewHandler(db)
	authHandler := auth.NewHandler(authRepo, cfg.JWTSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	rbacHandler := rbac.NewHandler(rbac.NewMySQLStore(db))
	usersHandler := users.NewHandler(users.NewMySQLStore(db))
	gampongHandler := gampong.NewHandler(gampong.NewMySQLStore(db))
	layersHandler := layers.NewHandler(layers.NewMySQLStore(db), cfg.MaxImportUploadBytes)
	mediaHandler := media.NewHandler(media.NewMySQLStore(db), cfg.UploadDir, cfg.MaxImageUploadBytes)
	evacuationHandler := evacuation.NewHandler(evacuation.NewMySQLStore(db))
	infrastructureHandler := infrastructure.NewHandler(infrastructure.NewMySQLStore(db))

	r.Route("/api/v1", func(r chi.Router) {
		// Open endpoints (health check, login, & refresh token rotation)
		r.Get("/health", healthHandler.Check)
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/refresh", authHandler.Refresh)

		// Public read-only viewer endpoints (optional Bearer token for draft visibility)
		r.Group(func(r chi.Router) {
			r.Use(middleware.OptionalAuthJWT(cfg.JWTSecret, authRepo))

			gampong.RegisterPublicRoutes(r, gampongHandler)
			layers.RegisterPublicRoutes(r, layersHandler)
			media.RegisterPublicRoutes(r, mediaHandler)
			evacuation.RegisterPublicRoutes(r, evacuationHandler)
			infrastructure.RegisterPublicRoutes(r, infrastructureHandler)
		})

		// Protected mutation & admin endpoints (auth-only + dynamic RBAC)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthJWT(cfg.JWTSecret, authRepo))

			r.Get("/auth/me", authHandler.Me)
			r.Put("/auth/me", authHandler.UpdateProfile)
			r.Put("/auth/password", authHandler.ChangePassword)
			r.Post("/auth/logout", authHandler.Logout)

			rbac.RegisterRoutes(r, rbacHandler)
			users.RegisterRoutes(r, usersHandler)
			gampong.RegisterProtectedRoutes(r, gampongHandler)
			layers.RegisterProtectedRoutes(r, layersHandler)
			media.RegisterProtectedRoutes(r, mediaHandler)
			evacuation.RegisterProtectedRoutes(r, evacuationHandler)
			infrastructure.RegisterProtectedRoutes(r, infrastructureHandler)
			importer.RegisterRoutes(r)
		})
	})

	return r
}
