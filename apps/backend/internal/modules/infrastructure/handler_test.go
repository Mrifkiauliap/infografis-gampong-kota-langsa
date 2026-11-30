package infrastructure_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/modules/infrastructure"
)

type memInfraRepo struct {
	items []infrastructure.PlanItem
}

func (m *memInfraRepo) List(_ context.Context, _ int64, _ string) ([]infrastructure.PlanItem, error) {
	return m.items, nil
}
func (m *memInfraRepo) Create(_ context.Context, in infrastructure.SavePlanInput, _ int64) (infrastructure.PlanItem, error) {
	it := infrastructure.PlanItem{ID: 1, GampongID: in.GampongID, NamaRencana: in.NamaRencana, StatusRencana: in.StatusRencana}
	m.items = append(m.items, it)
	return it, nil
}
func (m *memInfraRepo) Update(_ context.Context, id uint64, in infrastructure.SavePlanInput) (infrastructure.PlanItem, error) {
	return infrastructure.PlanItem{ID: id, GampongID: in.GampongID, NamaRencana: in.NamaRencana, StatusRencana: in.StatusRencana}, nil
}
func (m *memInfraRepo) Delete(_ context.Context, _ uint64) error { return nil }

func TestInfrastructurePlanCreateAndValidation(t *testing.T) {
	repo := &memInfraRepo{}
	h := infrastructure.NewHandler(repo)
	r := chi.NewRouter()
	r.Post("/infrastructure-plans", h.Create)
	r.Get("/infrastructure-plans", h.List)

	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, httptest.NewRequest(http.MethodPost, "/infrastructure-plans", bytes.NewBufferString(`{"nama_rencana":""}`)))
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on invalid input, got %d", badRec.Code)
	}

	okPayload := `{"gampong_id":5,"nama_rencana":"Tanggul Penahan Abrasi Sungai Pauh","kategori":"Penahan Abrasi","status_rencana":"prioritas","tahun_target":2027}`
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, httptest.NewRequest(http.MethodPost, "/infrastructure-plans", bytes.NewBufferString(okPayload)))
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on valid create, got %d (%s)", okRec.Code, okRec.Body.String())
	}
}
