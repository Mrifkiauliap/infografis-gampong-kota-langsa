package media

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

var allowedImageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Handler handles private gallery upload, retrieval, and deletion.
type Handler struct {
	repo          Repository
	uploadDir     string
	maxImageBytes int64
}

// NewHandler constructs a media Handler storing files inside uploadDir.
func NewHandler(repo Repository, uploadDir string, maxImageBytes int64) *Handler {
	if maxImageBytes <= 0 {
		maxImageBytes = 5 * 1024 * 1024
	}
	return &Handler{
		repo:          repo,
		uploadDir:     filepath.Clean(uploadDir),
		maxImageBytes: maxImageBytes,
	}
}

// ServeFile streams a private gallery image after JWT + map:read authorization.
func (h *Handler) ServeFile(w http.ResponseWriter, r *http.Request) {
	mediaID, ok := parseID(chi.URLParam(r, "mediaId"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID media tidak valid")
		return
	}

	rec, err := h.repo.GetMedia(r.Context(), mediaID)
	if err != nil {
		if errors.Is(err, ErrMediaNotFound) {
			response.Error(w, http.StatusNotFound, "Media tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat media", err)
		return
	}

	fullPath, err := h.resolveSafePath(rec.FilePath)
	if err != nil {
		response.Error(w, http.StatusNotFound, "File media tidak ditemukan")
		return
	}

	w.Header().Set("Content-Type", rec.MimeType)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, fullPath)
}

// Upload saves an image file to private storage and records metadata in MySQL.
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	gampongID, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID gampong tidak valid")
		return
	}

	exists, err := h.repo.GampongExists(r.Context(), gampongID)
	if err != nil {
		response.InternalError(w, r, "Gagal memverifikasi gampong", err)
		return
	}
	if !exists {
		response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxImageBytes+1024*64)
	if err := r.ParseMultipartForm(h.maxImageBytes); err != nil {
		response.Error(w, http.StatusBadRequest, "Ukuran file melebihi batas atau form multipart tidak valid")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.ValidationError(w, "Validasi gagal", map[string][]string{"file": {"File gambar wajib diunggah"}})
		return
	}
	defer file.Close()

	if header.Size > h.maxImageBytes {
		response.ValidationError(w, "Validasi gagal", map[string][]string{"file": {"Ukuran gambar melebihi batas maksimum"}})
		return
	}

	sniff := make([]byte, 512)
	n, err := file.Read(sniff)
	if err != nil && !errors.Is(err, io.EOF) {
		response.Error(w, http.StatusBadRequest, "Gagal membaca file gambar")
		return
	}
	mimeType := http.DetectContentType(sniff[:n])
	ext, allowed := allowedImageExt[mimeType]
	if !allowed {
		response.ValidationError(w, "Validasi gagal", map[string][]string{
			"file": {"Format gambar harus JPG, PNG, atau WebP"},
		})
		return
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		response.InternalError(w, r, "Gagal memproses stream file", err)
		return
	}

	randName, err := randomHex(16)
	if err != nil {
		response.InternalError(w, r, "Gagal membuat nama file", err)
		return
	}
	relPath := filepath.ToSlash(filepath.Join("gampong", strconv.FormatUint(gampongID, 10), randName+ext))
	fullPath, err := h.resolveSafePath(relPath)
	if err != nil {
		response.InternalError(w, r, "Path penyimpanan tidak valid", err)
		return
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		response.InternalError(w, r, "Gagal menyiapkan direktori penyimpanan", err)
		return
	}

	dst, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		response.InternalError(w, r, "Gagal menyimpan file gambar", err)
		return
	}
	written, copyErr := io.Copy(dst, io.LimitReader(file, h.maxImageBytes+1))
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil || written > h.maxImageBytes {
		_ = os.Remove(fullPath)
		if written > h.maxImageBytes {
			response.ValidationError(w, "Validasi gagal", map[string][]string{"file": {"Ukuran gambar melebihi batas maksimum"}})
			return
		}
		response.InternalError(w, r, "Gagal menulis file gambar", errors.Join(copyErr, closeErr))
		return
	}

	isCover := strings.EqualFold(r.FormValue("is_cover"), "true") || r.FormValue("is_cover") == "1"
	sortOrder, _ := strconv.Atoi(r.FormValue("sort_order"))
	var uploadedBy int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		uploadedBy = user.ID
	}

	rec, err := h.repo.CreateMedia(
		r.Context(),
		gampongID,
		uploadedBy,
		strings.TrimSpace(r.FormValue("title")),
		strings.TrimSpace(r.FormValue("caption")),
		relPath,
		mimeType,
		isCover,
		int32(sortOrder),
	)
	if err != nil {
		_ = os.Remove(fullPath)
		response.InternalError(w, r, "Gagal menyimpan metadata gambar", err)
		return
	}

	response.JSON(w, http.StatusCreated, "Gambar berhasil diunggah", rec)
}

// Delete removes media metadata from DB and deletes the stored file if present.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	mediaID, ok := parseID(chi.URLParam(r, "mediaId"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID media tidak valid")
		return
	}

	relPath, err := h.repo.DeleteMedia(r.Context(), mediaID)
	if err != nil {
		if errors.Is(err, ErrMediaNotFound) {
			response.Error(w, http.StatusNotFound, "Media tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus media", err)
		return
	}

	if fullPath, err := h.resolveSafePath(relPath); err == nil {
		_ = os.Remove(fullPath)
	}
	response.JSON(w, http.StatusOK, "Media berhasil dihapus", nil)
}

func (h *Handler) resolveSafePath(rel string) (string, error) {
	baseAbs, err := filepath.Abs(h.uploadDir)
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(filepath.Join(baseAbs, filepath.FromSlash(rel)))
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(targetAbs, baseAbs+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes upload directory")
	}
	return targetAbs, nil
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
