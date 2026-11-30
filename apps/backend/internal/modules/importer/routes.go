package importer

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// RegisterRoutes mounts CSV/XLSX bulk import endpoints protected by imports:run.
func RegisterRoutes(r chi.Router) {
	r.Route("/imports", func(r chi.Router) {
		r.Use(middleware.RequirePermission("imports:run"))
		r.Get("/template/{type}", notImplemented)
		r.Post("/{type}", notImplemented)
		r.Get("/logs", notImplemented)
	})
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	response.Error(w, http.StatusNotImplemented, "Endpoint import data belum diimplementasikan")
}
