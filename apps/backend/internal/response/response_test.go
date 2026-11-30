package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/langsa-gampong/infografis-backend/internal/response"
)

func TestValidationErrorEnvelope(t *testing.T) {
	rec := httptest.NewRecorder()
	response.ValidationError(rec, "Validasi gagal", map[string][]string{
		"email": {"Email wajib diisi"},
	})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", rec.Code)
	}

	var got response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got.Success {
		t.Fatalf("expected success=false")
	}
	if len(got.Errors["email"]) != 1 || got.Errors["email"][0] != "Email wajib diisi" {
		t.Fatalf("unexpected field errors: %+v", got.Errors)
	}
}
