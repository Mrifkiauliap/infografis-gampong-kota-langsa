package evacuation

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only evacuation snapshot listing for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/evacuation-snapshots", h.List)
}

// RegisterProtectedRoutes mounts write/delete evacuation location snapshot endpoints under /api/v1.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.Route("/evacuation-snapshots", func(r chi.Router) {
		r.Use(middleware.RequirePermission("evacuation:write"))
		r.Post("/", h.Create)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}
