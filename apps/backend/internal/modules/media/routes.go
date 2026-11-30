package media

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterRoutes mounts authenticated media gallery endpoints.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("map:read")).Get("/media/{mediaId}/file", h.ServeFile)
	r.With(middleware.RequirePermission("gampong:write")).Post("/gampong/{id}/media", h.Upload)
	r.With(middleware.RequirePermission("gampong:write")).Delete("/media/{mediaId}", h.Delete)
}
