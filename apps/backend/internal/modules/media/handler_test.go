package media_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/modules/media"
)

type memMediaRepo struct {
	saved []media.MediaRecord
}

func (m *memMediaRepo) GampongExists(_ context.Context, gampongID uint64) (bool, error) {
	return gampongID == 1, nil
}

func (m *memMediaRepo) CreateMedia(_ context.Context, gampongID uint64, _ int64, title, caption, filePath, mimeType string, isCover bool, sortOrder int32) (media.MediaRecord, error) {
	rec := media.MediaRecord{
		ID:           uint64(len(m.saved) + 1),
		GampongID:    gampongID,
		Title:        title,
		Caption:      caption,
		FilePath:     filePath,
		FileEndpoint: "/api/v1/media/1/file",
		MimeType:     mimeType,
		IsCover:      isCover,
		SortOrder:    sortOrder,
	}
	m.saved = append(m.saved, rec)
	return rec, nil
}

func (m *memMediaRepo) GetMedia(_ context.Context, mediaID uint64) (media.MediaRecord, error) {
	for _, s := range m.saved {
		if s.ID == mediaID {
			return s, nil
		}
	}
	return media.MediaRecord{}, media.ErrMediaNotFound
}

func (m *memMediaRepo) DeleteMedia(_ context.Context, mediaID uint64) (string, error) {
	for _, s := range m.saved {
		if s.ID == mediaID {
			return s.FilePath, nil
		}
	}
	return "", media.ErrMediaNotFound
}

func TestMediaUploadValidationAndServe(t *testing.T) {
	tmpDir := t.TempDir()
	repo := &memMediaRepo{}
	h := media.NewHandler(repo, tmpDir, 1024*1024)

	r := chi.NewRouter()
	r.Post("/gampong/{id}/media", h.Upload)
	r.Get("/media/{mediaId}/file", h.ServeFile)

	// Reject plain text masquerading as .jpg -> 422
	var badBuf bytes.Buffer
	mw := multipart.NewWriter(&badBuf)
	fw, _ := mw.CreateFormFile("file", "fake.jpg")
	_, _ = fw.Write([]byte("not an image at all"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/gampong/1/media", &badBuf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for non-image upload, got %d: %s", rec.Code, rec.Body.String())
	}

	// Valid minimal PNG header -> 201 and servable
	var goodBuf bytes.Buffer
	mw2 := multipart.NewWriter(&goodBuf)
	fw2, _ := mw2.CreateFormFile("file", "photo.png")
	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52}
	_, _ = fw2.Write(pngBytes)
	_ = mw2.Close()

	req = httptest.NewRequest(http.MethodPost, "/gampong/1/media", &goodBuf)
	req.Header.Set("Content-Type", mw2.FormDataContentType())
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid PNG, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/media/1/file", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 serving uploaded file, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("expected image/png content-type, got %q", rec.Header().Get("Content-Type"))
	}
}
