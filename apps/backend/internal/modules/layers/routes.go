package layers

import (
	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

// RegisterPublicRoutes mounts read-only layer categories and GeoJSON endpoints for public viewer access.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/layer-categories", h.ListCategories)
	r.Get("/layers/{layerSlug}/features", h.GetFeaturesBySlug)
}

// RegisterProtectedRoutes mounts category, layer, and spatial feature mutation endpoints with permission checks.
func RegisterProtectedRoutes(r chi.Router, h *Handler) {
	r.With(middleware.RequirePermission("layers:manage")).Post("/layer-categories", h.CreateCategory)
	r.With(middleware.RequirePermission("layers:manage")).Put("/layer-categories/{id}", h.UpdateCategory)
	r.With(middleware.RequirePermission("layers:manage")).Delete("/layer-categories/{id}", h.DeleteCategory)

	r.With(middleware.RequireAnyPermission("layers:manage", "features:write")).Get("/layers", h.ListLayers)
	r.With(middleware.RequireAnyPermission("layers:manage", "features:write")).Get("/layers/{id:[0-9]+}/features", h.ListLayerFeatures)
	r.With(middleware.RequirePermission("layers:manage")).Post("/layers", h.CreateLayer)
	r.With(middleware.RequirePermission("layers:manage")).Put("/layers/{id}", h.UpdateLayer)
	r.With(middleware.RequirePermission("layers:manage")).Delete("/layers/{id}", h.DeleteLayer)
	r.With(middleware.RequirePermission("imports:run")).Post("/layers/{id}/import-geojson", h.ImportGeoJSON)

	r.With(middleware.RequirePermission("features:write")).Post("/features", h.CreateFeature)
	r.With(middleware.RequirePermission("features:write")).Put("/features/{id}", h.UpdateFeature)
	r.With(middleware.RequirePermission("features:write")).Delete("/features/{id}", h.DeleteFeature)
}
