package evacuation_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/modules/evacuation"
)

type memEvacRepo struct {
	items []evacuation.SnapshotItem
}

func (m *memEvacRepo) List(_ context.Context, _ int64, _ string) ([]evacuation.SnapshotItem, error) {
	return m.items, nil
}
func (m *memEvacRepo) Create(_ context.Context, in evacuation.SaveSnapshotInput, _ int64) (evacuation.SnapshotItem, error) {
	it := evacuation.SnapshotItem{ID: 1, NamaLokasi: in.NamaLokasi, AhcHazardLevel: in.AhcHazardLevel}
	m.items = append(m.items, it)
	return it, nil
}
func (m *memEvacRepo) Update(_ context.Context, id uint64, in evacuation.SaveSnapshotInput) (evacuation.SnapshotItem, error) {
	return evacuation.SnapshotItem{ID: id, NamaLokasi: in.NamaLokasi, AhcHazardLevel: in.AhcHazardLevel}, nil
}
func (m *memEvacRepo) Delete(_ context.Context, _ uint64) error { return nil }

func TestEvacuationSnapshotCreateAndValidation(t *testing.T) {
	repo := &memEvacRepo{}
	h := evacuation.NewHandler(repo)
	r := chi.NewRouter()
	r.Post("/evacuation-snapshots", h.Create)
	r.Get("/evacuation-snapshots", h.List)

	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, httptest.NewRequest(http.MethodPost, "/evacuation-snapshots", bytes.NewBufferString(`{"nama_lokasi":""}`)))
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on invalid input, got %d", badRec.Code)
	}

	okPayload := `{"nama_lokasi":"Sungai Pauh Dekat Matang Seulimeng","asal_lat":4.4818,"asal_lng":97.9776,"tujuan_lat":4.4616,"tujuan_lng":97.9679,"ahc_hazard_level":"tinggi","kedalaman_cm":75}`
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, httptest.NewRequest(http.MethodPost, "/evacuation-snapshots", bytes.NewBufferString(okPayload)))
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on valid create, got %d (%s)", okRec.Code, okRec.Body.String())
	}
}
