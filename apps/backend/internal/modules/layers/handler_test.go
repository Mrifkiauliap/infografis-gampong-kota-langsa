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
	deleteCatErr  error
}

func (m *memLayersRepo) ListCategories(_ context.Context) ([]layers.CategoryItem, error) {
	return []layers.CategoryItem{{ID: 1, Slug: "ancaman-bencana", Nama: "Ancaman Bencana"}}, nil
}
func (m *memLayersRepo) CreateCategory(_ context.Context, in layers.SaveCategoryInput) (layers.CategoryItem, error) {
	return layers.CategoryItem{
		ID:          2,
		ParentID:    in.ParentID,
		Slug:        in.Slug,
		Nama:        in.Nama,
		IconKey:     in.IconKey,
		Description: in.Description,
		SortOrder:   in.SortOrder,
	}, nil
}
func (m *memLayersRepo) UpdateCategory(_ context.Context, id uint64, in layers.SaveCategoryInput) (layers.CategoryItem, error) {
	return layers.CategoryItem{
		ID:          id,
		ParentID:    in.ParentID,
		Slug:        in.Slug,
		Nama:        in.Nama,
		IconKey:     in.IconKey,
		Description: in.Description,
		SortOrder:   in.SortOrder,
	}, nil
}
func (m *memLayersRepo) DeleteCategory(_ context.Context, _ uint64) error {
	return m.deleteCatErr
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
	return layers.LayerItem{
		ID:                1,
		CategoryID:        in.CategoryID,
		Slug:              in.Slug,
		Nama:              in.Nama,
		GeometryType:      in.GeometryType,
		ColorHex:          in.ColorHex,
		Description:       in.Description,
		DefaultAttributes: json.RawMessage(in.DefaultAttributesJSON),
	}, nil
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

func TestCategoryCRUDAndCustomIndicatorAttributes(t *testing.T) {
	repo := &memLayersRepo{deleteCatErr: layers.ErrCategoryInUse}
	h := layers.NewHandler(repo, 5*1024*1024)
	r := chi.NewRouter()
	r.Get("/layer-categories", h.ListCategories)
	r.Post("/layer-categories", h.CreateCategory)
	r.Put("/layer-categories/{id}", h.UpdateCategory)
	r.Delete("/layer-categories/{id}", h.DeleteCategory)
	r.Post("/layers", h.CreateLayer)

	// Empty category name -> 422
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/layer-categories", bytes.NewBufferString(`{"nama":""}`)))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on invalid category, got %d: %s", rec.Code, rec.Body.String())
	}

	// Valid sub-category create -> 201
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/layer-categories", bytes.NewBufferString(`{"parent_id":1,"nama":"Sub Mangrove","icon_key":"trees","sort_order":1}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on valid category, got %d: %s", rec.Code, rec.Body.String())
	}

	// Delete category still in use -> 409
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/layer-categories/1", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when deleting category in use, got %d", rec.Code)
	}

	// Create custom layer with default_attributes -> 201
	layerPayload := `{"category_id":1,"nama":"Jalur Evakuasi","geometry_type":"line","color_hex":"#0D9488","default_attributes":[{"key":"lebar_m","label":"Lebar","unit":"m"}]}`
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/layers", bytes.NewBufferString(layerPayload)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on custom layer create, got %d: %s", rec.Code, rec.Body.String())
	}
}
