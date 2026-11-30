package gampong

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterRoutes mounts bootstrap and gampong read/write endpoints with permission checks.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("map:read")).Get("/bootstrap", h.Bootstrap)

	r.Route("/gampong", func(r chi.Router) {
		r.With(middleware.RequirePermission("map:read")).Get("/", h.List)
		r.With(middleware.RequirePermission("map:read")).Get("/boundaries", h.Boundaries)
		r.With(middleware.RequirePermission("map:read")).Get("/{slug}", h.Detail)

		r.With(middleware.RequirePermission("gampong:write")).Post("/", h.Create)
		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}", h.Update)
		r.With(middleware.RequirePermission("gampong:delete")).Delete("/{id}", h.Delete)

		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}/statistics", h.UpsertStatistics)
		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}/sdgs", h.UpsertSDGs)
		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}/indicators", h.ReplaceIndicators)
	})
}
