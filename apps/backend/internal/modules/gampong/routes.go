package gampong

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only bootstrap and active gampong endpoints for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/bootstrap", h.Bootstrap)
	r.Route("/gampong", func(r chi.Router) {
		r.Get("/", h.List)
		r.Get("/boundaries", h.Boundaries)
		r.Get("/{slug}", h.Detail)
	})
}

// RegisterProtectedRoutes mounts write/delete gampong endpoints protected by RBAC permissions.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.Route("/gampong", func(r chi.Router) {
		r.With(middleware.RequirePermission("gampong:write")).Post("/", h.Create)
		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}", h.Update)
		r.With(middleware.RequirePermission("gampong:delete")).Delete("/{id}", h.Delete)

		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}/statistics", h.UpsertStatistics)
		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}/sdgs", h.UpsertSDGs)
		r.With(middleware.RequirePermission("gampong:write")).Put("/{id}/indicators", h.ReplaceIndicators)
	})
}
