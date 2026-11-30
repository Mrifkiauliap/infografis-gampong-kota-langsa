package layers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/modules/layers"
)

type memLayersRepo struct {
	importedCount int
}

func (m *memLayersRepo) GetFeaturesByLayerSlug(_ context.Context, slug string) (layers.LayerFeaturesResponse, error) {
	return layers.LayerFeaturesResponse{
		Layer: layers.LayerInfoSummary{Slug: slug, Nama: "Titik Pantau Kualitas Air"},
		FeatureCollection: layers.FeatureCollection{
			Type:     "FeatureCollection",
			Features: []layers.Feature{},
		},
	}, nil
}
func (m *memLayersRepo) ListAllLayers(_ context.Context) ([]layers.LayerItem, error) {
	return []layers.LayerItem{}, nil
}
func (m *memLayersRepo) ListFeaturesByLayerID(_ context.Context, _ uint64) ([]layers.FeatureRecord, error) {
	return []layers.FeatureRecord{}, nil
}
func (m *memLayersRepo) CreateLayer(_ context.Context, in layers.SaveLayerInput) (layers.LayerItem, error) {
	return layers.LayerItem{ID: 1, Slug: in.Slug, Nama: in.Nama}, nil
}
func (m *memLayersRepo) UpdateLayer(_ context.Context, id uint64, in layers.SaveLayerInput) (layers.LayerItem, error) {
	return layers.LayerItem{ID: id, Slug: in.Slug, Nama: in.Nama}, nil
}
func (m *memLayersRepo) DeleteLayer(_ context.Context, _ uint64) error { return nil }
func (m *memLayersRepo) CreateFeature(_ context.Context, _ layers.SaveFeatureInput, _ int64) (uint64, error) {
	return 10, nil
}
func (m *memLayersRepo) UpdateFeature(_ context.Context, _ uint64, _ layers.SaveFeatureInput) error {
	return nil
}
func (m *memLayersRepo) DeleteFeature(_ context.Context, _ uint64) error { return nil }
func (m *memLayersRepo) ImportGeoJSONFeatures(_ context.Context, _ uint64, _ bool, _ string, features []layers.SaveFeatureInput, _ int64) (int, error) {
	m.importedCount = len(features)
	return len(features), nil
}

func TestGeoJSONImportAndFeatures(t *testing.T) {
	repo := &memLayersRepo{}
	h := layers.NewHandler(repo, 5*1024*1024)
	r := chi.NewRouter()
	r.Post("/layers/{id}/import-geojson", h.ImportGeoJSON)
	r.Get("/layers/{layerSlug}/features", h.GetFeaturesBySlug)

	payload := `{
		"type": "FeatureCollection",
		"features": [
			{
				"type": "Feature",
				"properties": { "nama": "Titik Pantau Muara", "ph": 7.4 },
				"geometry": { "type": "Point", "coordinates": [97.9612, 4.4711] }
			}
		]
	}`

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/layers/6/import-geojson", bytes.NewBufferString(payload)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 importing geojson, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.importedCount != 1 {
		t.Fatalf("expected 1 imported feature, got %d", repo.importedCount)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/layers/titik-pantau-kualitas-air/features", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 getting features, got %d", rec.Code)
	}
	var parsed struct {
		Data layers.LayerFeaturesResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if parsed.Data.FeatureCollection.Type != "FeatureCollection" {
		t.Fatalf("unexpected FeatureCollection type: %s", parsed.Data.FeatureCollection.Type)
	}
}
