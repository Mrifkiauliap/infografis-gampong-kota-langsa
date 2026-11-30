package gampong_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/modules/gampong"
)

type memGampongRepo struct {
	lastListFilter gampong.ListFilter
	lastSDGBulan   uint8
	lastSDGScores  []gampong.SDGScoreInput
}

func (m *memGampongRepo) GetBootstrap(_ context.Context) (gampong.BootstrapData, error) {
	return gampong.BootstrapData{DefaultYear: 2026}, nil
}

func (m *memGampongRepo) ListGampong(_ context.Context, f gampong.ListFilter) ([]gampong.GampongSummary, int, error) {
	m.lastListFilter = f
	return []gampong.GampongSummary{}, 0, nil
}

func (m *memGampongRepo) ListBoundaries(_ context.Context, _ int64, _ string) (gampong.GeoJSONFeatureCollection, error) {
	return gampong.GeoJSONFeatureCollection{Type: "FeatureCollection", Features: []gampong.GeoJSONFeature{}}, nil
}

func (m *memGampongRepo) GetProfileBySlug(_ context.Context, slug, _ string, _ *uint16, bulan *uint8) (gampong.GampongProfile, error) {
	b := uint8(0)
	if bulan != nil {
		b = *bulan
	}
	return gampong.GampongProfile{Slug: slug, Nama: "Gampong Sidodadi", Tahun: 2026, Bulan: b, IsEvacuationHub: true}, nil
}

func (m *memGampongRepo) CreateGampong(_ context.Context, in gampong.SaveGampongInput) (gampong.GampongProfile, error) {
	return gampong.GampongProfile{Slug: in.Slug, Nama: in.Nama, IsEvacuationHub: in.IsEvacuationHub}, nil
}

func (m *memGampongRepo) UpdateGampong(_ context.Context, _ uint64, in gampong.SaveGampongInput) (gampong.GampongProfile, error) {
	return gampong.GampongProfile{Slug: in.Slug, Nama: in.Nama, IsEvacuationHub: in.IsEvacuationHub}, nil
}

func (m *memGampongRepo) DeleteGampong(_ context.Context, _ uint64) error { return nil }
func (m *memGampongRepo) UpsertStatistics(_ context.Context, _ uint64, _ uint16, _ uint8, _ gampong.StatisticsItem, _ int64) error {
	return nil
}
func (m *memGampongRepo) UpsertSDGScores(_ context.Context, _ uint64, _ uint16, bulan uint8, scores []gampong.SDGScoreInput, _ int64) error {
	m.lastSDGBulan = bulan
	m.lastSDGScores = scores
	return nil
}
func (m *memGampongRepo) ReplaceIndicators(_ context.Context, _ uint64, _ uint16, _ uint8, _ []gampong.IndicatorInput, _ int64) error {
	return nil
}

func TestViewerDraftVisibilityAndDetail(t *testing.T) {
	repo := &memGampongRepo{}
	h := gampong.NewHandler(repo)
	r := chi.NewRouter()
	r.Get("/gampong", h.List)
	r.Get("/gampong/{slug}", h.Detail)
	r.Put("/gampong/{id}/sdgs", h.UpsertSDGs)

	// Viewer cannot query draft gampongs; status filter forced to active
	req := httptest.NewRequest(http.MethodGet, "/gampong?status=draft", nil)
	req = req.WithContext(middleware.WithAuthUser(req.Context(), middleware.AuthUser{
		ID:          3,
		Permissions: []string{"map:read"},
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if repo.lastListFilter.Status != "active" {
		t.Fatalf("expected status filter forced to active for viewer, got %q", repo.lastListFilter.Status)
	}

	// Detail response returns expected monthly period and evacuation hub flag
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/gampong/gampong-sidodadi?tahun=2026&bulan=5", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on detail, got %d", rec.Code)
	}
	var parsed struct {
		Data gampong.GampongProfile `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if parsed.Data.Nama != "Gampong Sidodadi" || parsed.Data.Bulan != 5 || !parsed.Data.IsEvacuationHub {
		t.Fatalf("unexpected detail payload: %+v", parsed.Data)
	}

	// Upsert monthly SDGs with manual parameter rows
	body := `{"tahun":2026,"bulan":5,"scores":[{"code":"SDG-01","score":0,"score_source":"calculated","notes":"Mei 2026","parameters":[{"param_name":"KK terbantu","param_value":150,"target_value":200,"unit":"KK"}]}]}`
	putReq := httptest.NewRequest(http.MethodPut, "/gampong/1/sdgs", bytes.NewBufferString(body))
	putRec := httptest.NewRecorder()
	r.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on put sdgs, got %d (%s)", putRec.Code, putRec.Body.String())
	}
	if repo.lastSDGBulan != 5 || len(repo.lastSDGScores) != 1 || len(repo.lastSDGScores[0].Parameters) != 1 {
		t.Fatalf("expected monthly SDG parameter stored, got bulan=%d scores=%+v", repo.lastSDGBulan, repo.lastSDGScores)
	}
}

func TestComputeSDGScoreFromParameters(t *testing.T) {
	t1, t2 := 200.0, 100.0
	score, ok := gampong.ComputeSDGScoreFromParameters([]gampong.SDGParameterInput{
		{ParamName: "A", ParamValue: 150, TargetValue: &t1},
		{ParamName: "B", ParamValue: 120, TargetValue: &t2}, // capped at 100
	})
	if !ok {
		t.Fatalf("expected ok=true")
	}
	if score != 87.5 {
		t.Fatalf("expected 87.5, got %v", score)
	}
}
