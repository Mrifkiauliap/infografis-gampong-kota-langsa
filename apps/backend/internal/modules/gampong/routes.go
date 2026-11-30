package gampong

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only bootstrap and active gampong endpoints for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/bootstrap", h.Bootstrap)
	r.Get("/gampong", h.List)
	r.Get("/gampong/boundaries", h.Boundaries)
	r.Get("/gampong/{slug}", h.Detail)
}

// RegisterProtectedRoutes mounts write/delete gampong endpoints protected by RBAC permissions.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("gampong:write")).Post("/gampong", h.Create)
	r.With(middleware.RequirePermission("gampong:write")).Put("/gampong/{id}", h.Update)
	r.With(middleware.RequirePermission("gampong:delete")).Delete("/gampong/{id}", h.Delete)

	r.With(middleware.RequirePermission("gampong:write")).Put("/gampong/{id}/statistics", h.UpsertStatistics)
	r.With(middleware.RequirePermission("gampong:write")).Put("/gampong/{id}/sdgs", h.UpsertSDGs)
	r.With(middleware.RequirePermission("gampong:write")).Put("/gampong/{id}/indicators", h.ReplaceIndicators)
}
