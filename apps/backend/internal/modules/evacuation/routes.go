package evacuation

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterRoutes mounts evacuation location snapshot endpoints under /api/v1.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/evacuation-snapshots", func(r chi.Router) {
		r.With(middleware.RequirePermission("map:read")).Get("/", h.List)
		r.With(middleware.RequirePermission("evacuation:write")).Post("/", h.Create)
		r.With(middleware.RequirePermission("evacuation:write")).Put("/{id}", h.Update)
		r.With(middleware.RequirePermission("evacuation:write")).Delete("/{id}", h.Delete)
	})
}
