package users

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterRoutes mounts user management endpoints protected by users:manage.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Use(middleware.RequirePermission("users:manage"))
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Put("/{id}", h.Update)
		r.Put("/{id}/reset-password", h.ResetPassword)
		r.Delete("/{id}", h.Delete)
	})
}
