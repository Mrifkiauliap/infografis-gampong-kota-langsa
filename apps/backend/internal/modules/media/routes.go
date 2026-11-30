package media

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only media file serving for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/media/{mediaId}/file", h.ServeFile)
}

// RegisterProtectedRoutes mounts authenticated media upload and deletion endpoints.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("gampong:write")).Post("/gampong/{id}/media", h.Upload)
	r.With(middleware.RequirePermission("gampong:write")).Delete("/media/{mediaId}", h.Delete)
}
