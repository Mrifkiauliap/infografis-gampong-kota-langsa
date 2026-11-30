package layers

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only layer GeoJSON endpoints for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/layers/{layerSlug}/features", h.GetFeaturesBySlug)
}

// RegisterProtectedRoutes mounts map layer and spatial feature mutation endpoints with permission checks.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.Route("/layers", func(r chi.Router) {
		r.With(middleware.RequireAnyPermission("layers:manage", "features:write")).Get("/", h.ListLayers)
		r.With(middleware.RequireAnyPermission("layers:manage", "features:write")).Get("/{id}/features", h.ListLayerFeatures)
		r.With(middleware.RequirePermission("layers:manage")).Post("/", h.CreateLayer)
		r.With(middleware.RequirePermission("layers:manage")).Put("/{id}", h.UpdateLayer)
		r.With(middleware.RequirePermission("layers:manage")).Delete("/{id}", h.DeleteLayer)
		r.With(middleware.RequirePermission("imports:run")).Post("/{id}/import-geojson", h.ImportGeoJSON)
	})

	r.Route("/features", func(r chi.Router) {
		r.Use(middleware.RequirePermission("features:write"))
		r.Post("/", h.CreateFeature)
		r.Put("/{id}", h.UpdateFeature)
		r.Delete("/{id}", h.DeleteFeature)
	})
}
