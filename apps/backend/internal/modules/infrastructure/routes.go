package infrastructure

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterRoutes mounts future infrastructure planning endpoints under /api/v1.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/infrastructure-plans", func(r chi.Router) {
		r.With(middleware.RequirePermission("map:read")).Get("/", h.List)
		r.With(middleware.RequirePermission("infrastructure:write")).Post("/", h.Create)
		r.With(middleware.RequirePermission("infrastructure:write")).Put("/{id}", h.Update)
		r.With(middleware.RequirePermission("infrastructure:write")).Delete("/{id}", h.Delete)
	})
}
