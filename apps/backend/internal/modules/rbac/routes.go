package rbac

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterRoutes mounts dynamic RBAC endpoints protected by permission middleware.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("roles:manage")).Get("/permissions", h.ListPermissions)
	r.With(middleware.RequireAnyPermission("roles:manage", "users:manage")).Get("/roles", h.ListRoles)

	r.Group(func(r chi.Router) {
		r.Use(middleware.RequirePermission("roles:manage"))
		r.Get("/roles/{id}", h.GetRole)
		r.Post("/roles", h.CreateRole)
		r.Put("/roles/{id}", h.UpdateRole)
		r.Delete("/roles/{id}", h.DeleteRole)
	})
}
