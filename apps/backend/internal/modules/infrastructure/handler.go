package infrastructure

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// Handler serves future infrastructure planning endpoints.
type Handler struct {
	repo Repository
}

// NewHandler creates an infrastructure Handler.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type savePlanRequest struct {
	GampongID     uint64   `json:"gampong_id"`
	NamaRencana   string   `json:"nama_rencana"`
	Kategori      string   `json:"kategori"`
	StatusRencana string   `json:"status_rencana"`
	TahunTarget   *uint16  `json:"tahun_target"`
	BulanTarget   *uint8   `json:"bulan_target"`
	EstimasiBiaya *float64 `json:"estimasi_biaya"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Deskripsi     string   `json:"deskripsi"`
}

var allowedPlanStatuses = map[string]bool{
	"diusulkan":   true,
	"perencanaan": true,
	"prioritas":   true,
	"berjalan":    true,
	"selesai":     true,
}

// List returns saved infrastructure plans.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var gampongID int64
	if raw := strings.TrimSpace(q.Get("gampong_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(w, http.StatusBadRequest, "Parameter gampong_id tidak valid")
			return
		}
		gampongID = parsed
	}
	status := strings.TrimSpace(strings.ToLower(q.Get("status_rencana")))
	if status != "" && !allowedPlanStatuses[status] {
		response.Error(w, http.StatusBadRequest, "Parameter status_rencana tidak valid")
		return
	}

	items, err := h.repo.List(r.Context(), gampongID, status)
	if err != nil {
		response.InternalError(w, r, "Gagal memuat rencana infrastruktur", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", items)
}

// Create stores a new future infrastructure plan.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	in, fieldErrors, ok := parseSaveRequest(r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	var userID int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		userID = user.ID
	}
	created, err := h.repo.Create(r.Context(), in, userID)
	if err != nil {
		if errors.Is(err, ErrGampongNotFound) {
			response.ValidationError(w, "Validasi gagal", map[string][]string{"gampong_id": {"Gampong tidak ditemukan"}})
			return
		}
		response.InternalError(w, r, "Gagal menyimpan rencana infrastruktur", err)
		return
	}
	response.JSON(w, http.StatusCreated, "Rencana infrastruktur berhasil ditambahkan", created)
}

// Update modifies an existing infrastructure plan.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID rencana infrastruktur tidak valid")
		return
	}
	in, fieldErrors, validJSON := parseSaveRequest(r)
	if !validJSON {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	updated, err := h.repo.Update(r.Context(), id, in)
	if err != nil {
		switch {
		case errors.Is(err, ErrPlanNotFound):
			response.Error(w, http.StatusNotFound, "Rencana infrastruktur tidak ditemukan")
		case errors.Is(err, ErrGampongNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"gampong_id": {"Gampong tidak ditemukan"}})
		default:
			response.InternalError(w, r, "Gagal memperbarui rencana infrastruktur", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Rencana infrastruktur berhasil diperbarui", updated)
}

// Delete removes an infrastructure plan.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID rencana infrastruktur tidak valid")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrPlanNotFound) {
			response.Error(w, http.StatusNotFound, "Rencana infrastruktur tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus rencana infrastruktur", err)
		return
	}
	response.JSON(w, http.StatusOK, "Rencana infrastruktur berhasil dihapus", nil)
}

func parseSaveRequest(r *http.Request) (SavePlanInput, map[string][]string, bool) {
	var req savePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SavePlanInput{}, nil, false
	}

	req.NamaRencana = strings.TrimSpace(req.NamaRencana)
	req.Kategori = strings.TrimSpace(req.Kategori)
	if req.Kategori == "" {
		req.Kategori = "Tata Ruang & Permukiman"
	}
	req.StatusRencana = strings.TrimSpace(strings.ToLower(req.StatusRencana))
	if req.StatusRencana == "" {
		req.StatusRencana = "diusulkan"
	}

	fieldErrors := map[string][]string{}
	if req.GampongID == 0 {
		fieldErrors["gampong_id"] = []string{"Gampong sasaran wajib dipilih"}
	}
	if req.NamaRencana == "" {
		fieldErrors["nama_rencana"] = []string{"Nama rencana infrastruktur wajib diisi"}
	}
	if !allowedPlanStatuses[req.StatusRencana] {
		fieldErrors["status_rencana"] = []string{"Status rencana hanya boleh diusulkan, perencanaan, prioritas, berjalan, atau selesai"}
	}
	if req.BulanTarget != nil && *req.BulanTarget > 12 {
		fieldErrors["bulan_target"] = []string{"Bulan target harus antara 1 sampai 12"}
	}

	return SavePlanInput{
		GampongID:     req.GampongID,
		NamaRencana:   req.NamaRencana,
		Kategori:      req.Kategori,
		StatusRencana: req.StatusRencana,
		TahunTarget:   req.TahunTarget,
		BulanTarget:   req.BulanTarget,
		EstimasiBiaya: req.EstimasiBiaya,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Deskripsi:     strings.TrimSpace(req.Deskripsi),
	}, fieldErrors, true
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}
