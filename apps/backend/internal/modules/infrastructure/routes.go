package infrastructure

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only infrastructure plan listing for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/infrastructure-plans", h.List)
}

// RegisterProtectedRoutes mounts write/delete future infrastructure planning endpoints under /api/v1.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("infrastructure:write")).Post("/infrastructure-plans", h.Create)
	r.With(middleware.RequirePermission("infrastructure:write")).Put("/infrastructure-plans/{id}", h.Update)
	r.With(middleware.RequirePermission("infrastructure:write")).Delete("/infrastructure-plans/{id}", h.Delete)
}
