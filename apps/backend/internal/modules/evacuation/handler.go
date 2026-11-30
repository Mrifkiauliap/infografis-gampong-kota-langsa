package evacuation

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

// Handler serves evacuation location snapshot endpoints.
type Handler struct {
	repo Repository
}

// NewHandler builds an evacuation Handler.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type saveSnapshotRequest struct {
	GampongID      *uint64         `json:"gampong_id"`
	NamaLokasi     string          `json:"nama_lokasi"`
	AsalLat        *float64        `json:"asal_lat"`
	AsalLng        *float64        `json:"asal_lng"`
	TujuanNama     string          `json:"tujuan_nama"`
	TujuanLat      *float64        `json:"tujuan_lat"`
	TujuanLng      *float64        `json:"tujuan_lng"`
	AhcHazardLevel string          `json:"ahc_hazard_level"`
	AhcParameters  json.RawMessage `json:"ahc_parameters"`
	RouteGeoJSON   json.RawMessage `json:"route_geojson"`
	KedalamanCm    *float64        `json:"kedalaman_cm"`
	PeriodeBulan   string          `json:"periode_bulan"`
	Catatan        string          `json:"catatan"`
}

var allowedAHCLevels = map[string]bool{
	"belum_diklasifikasi": true,
	"rendah":              true,
	"sedang":              true,
	"tinggi":              true,
	"sangat_tinggi":       true,
}

// List returns saved evacuation location snapshots.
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
	ahcLevel := strings.TrimSpace(strings.ToLower(q.Get("ahc_hazard_level")))
	if ahcLevel != "" && !allowedAHCLevels[ahcLevel] {
		response.Error(w, http.StatusBadRequest, "Parameter ahc_hazard_level tidak valid")
		return
	}

	items, err := h.repo.List(r.Context(), gampongID, ahcLevel)
	if err != nil {
		response.InternalError(w, r, "Gagal memuat snapshot evakuasi", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", items)
}

// Create stores a new evacuation location snapshot.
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
		response.InternalError(w, r, "Gagal menyimpan snapshot evakuasi", err)
		return
	}
	response.JSON(w, http.StatusCreated, "Snapshot lokasi evakuasi berhasil disimpan", created)
}

// Update updates an existing evacuation location snapshot.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID snapshot tidak valid")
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
		case errors.Is(err, ErrSnapshotNotFound):
			response.Error(w, http.StatusNotFound, "Snapshot evakuasi tidak ditemukan")
		case errors.Is(err, ErrGampongNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"gampong_id": {"Gampong tidak ditemukan"}})
		default:
			response.InternalError(w, r, "Gagal memperbarui snapshot evakuasi", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Snapshot lokasi evakuasi berhasil diperbarui", updated)
}

// Delete deletes an evacuation snapshot.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID snapshot tidak valid")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrSnapshotNotFound) {
			response.Error(w, http.StatusNotFound, "Snapshot evakuasi tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus snapshot evakuasi", err)
		return
	}
	response.JSON(w, http.StatusOK, "Snapshot evakuasi berhasil dihapus", nil)
}

func parseSaveRequest(r *http.Request) (SaveSnapshotInput, map[string][]string, bool) {
	var req saveSnapshotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SaveSnapshotInput{}, nil, false
	}

	req.NamaLokasi = strings.TrimSpace(req.NamaLokasi)
	req.TujuanNama = strings.TrimSpace(req.TujuanNama)
	if req.TujuanNama == "" {
		req.TujuanNama = "Titik Kumpul Utama Gampong Sidodadi"
	}
	req.AhcHazardLevel = strings.TrimSpace(strings.ToLower(req.AhcHazardLevel))
	if req.AhcHazardLevel == "" {
		req.AhcHazardLevel = "belum_diklasifikasi"
	}

	fieldErrors := map[string][]string{}
	if req.NamaLokasi == "" {
		fieldErrors["nama_lokasi"] = []string{"Nama lokasi snapshot wajib diisi"}
	}
	if req.AsalLat == nil || req.AsalLng == nil {
		fieldErrors["asal"] = []string{"Koordinat asal (asal_lat dan asal_lng) wajib diisi"}
	}
	if req.TujuanLat == nil || req.TujuanLng == nil {
		fieldErrors["tujuan"] = []string{"Koordinat tujuan (tujuan_lat dan tujuan_lng) wajib diisi"}
	}
	if !allowedAHCLevels[req.AhcHazardLevel] {
		fieldErrors["ahc_hazard_level"] = []string{"Level bahaya AHC tidak dikenali"}
	}

	ahcJSON := ""
	if len(req.AhcParameters) > 0 && string(req.AhcParameters) != "null" {
		if !json.Valid(req.AhcParameters) {
			fieldErrors["ahc_parameters"] = []string{"ahc_parameters harus berupa JSON valid"}
		} else {
			ahcJSON = string(req.AhcParameters)
		}
	}
	routeJSON := ""
	if len(req.RouteGeoJSON) > 0 && string(req.RouteGeoJSON) != "null" {
		if !json.Valid(req.RouteGeoJSON) {
			fieldErrors["route_geojson"] = []string{"route_geojson harus berupa GeoJSON valid"}
		} else {
			routeJSON = string(req.RouteGeoJSON)
		}
	}

	var aLat, aLng, tLat, tLng float64
	if req.AsalLat != nil {
		aLat = *req.AsalLat
	}
	if req.AsalLng != nil {
		aLng = *req.AsalLng
	}
	if req.TujuanLat != nil {
		tLat = *req.TujuanLat
	}
	if req.TujuanLng != nil {
		tLng = *req.TujuanLng
	}

	return SaveSnapshotInput{
		GampongID:      req.GampongID,
		NamaLokasi:     req.NamaLokasi,
		AsalLat:        aLat,
		AsalLng:        aLng,
		TujuanNama:     req.TujuanNama,
		TujuanLat:      tLat,
		TujuanLng:      tLng,
		AhcHazardLevel: req.AhcHazardLevel,
		AhcParameters:  ahcJSON,
		RouteGeoJSON:   routeJSON,
		KedalamanCm:    req.KedalamanCm,
		PeriodeBulan:   strings.TrimSpace(req.PeriodeBulan),
		Catatan:        strings.TrimSpace(req.Catatan),
	}, fieldErrors, true
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}
