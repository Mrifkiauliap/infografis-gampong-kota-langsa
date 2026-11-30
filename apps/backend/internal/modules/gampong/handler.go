package gampong

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// Handler exposes bootstrap, gampong read/write, and monthly/yearly period data endpoints.
type Handler struct {
	repo Repository
}

// NewHandler constructs a gampong Handler.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type saveGampongRequest struct {
	KecamatanID     uint64          `json:"kecamatan_id"`
	KodeGampong     string          `json:"kode_gampong"`
	Slug            string          `json:"slug"`
	Nama            string          `json:"nama"`
	Kategori        string          `json:"kategori"`
	Deskripsi       string          `json:"deskripsi"`
	CenterLat       *float64        `json:"center_lat"`
	CenterLng       *float64        `json:"center_lng"`
	BoundaryGeoJSON json.RawMessage `json:"boundary_geojson"`
	IsEvacuationHub bool            `json:"is_evacuation_hub"`
	Status          string          `json:"status"`
}

type upsertStatisticsRequest struct {
	Tahun               uint16   `json:"tahun"`
	Bulan               uint8    `json:"bulan"`
	LuasWilayahKm2      *float64 `json:"luas_wilayah_km2"`
	JumlahPenduduk      *int32   `json:"jumlah_penduduk"`
	KepalaKeluarga      *int32   `json:"kepala_keluarga"`
	GarisPantaiKm       *float64 `json:"garis_pantai_km"`
	EkosistemMangroveHa *float64 `json:"ekosistem_mangrove_ha"`
	SumberData          string   `json:"sumber_data"`
}

type upsertSDGsRequest struct {
	Tahun  uint16 `json:"tahun"`
	Bulan  uint8  `json:"bulan"`
	Scores []struct {
		Code        string              `json:"code"`
		Score       float64             `json:"score"`
		ScoreSource string              `json:"score_source"`
		Notes       string              `json:"notes"`
		Parameters  []SDGParameterInput `json:"parameters"`
	} `json:"scores"`
}

type replaceIndicatorsRequest struct {
	Tahun      uint16 `json:"tahun"`
	Bulan      uint8  `json:"bulan"`
	Indicators []struct {
		Code     string  `json:"code"`
		Label    string  `json:"label"`
		Value    float64 `json:"value"`
		Unit     string  `json:"unit"`
		ColorKey string  `json:"color_key"`
	} `json:"indicators"`
}

// Bootstrap returns initial dropdowns, available periods, and layer categories.
func (h *Handler) Bootstrap(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetBootstrap(r.Context())
	if err != nil {
		response.InternalError(w, r, "Gagal memuat data bootstrap", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", data)
}

// List returns filtered, paginated gampong summaries.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := parsePositiveInt(q.Get("page"), 1)
	perPage := min(parsePositiveInt(q.Get("per_page"), 100), 200)

	var kecID int64
	if raw := strings.TrimSpace(q.Get("kecamatan_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(w, http.StatusBadRequest, "Parameter kecamatan_id tidak valid")
			return
		}
		kecID = parsed
	}

	statusFilter := "active"
	if user, ok := middleware.UserFromContext(r.Context()); ok && user.HasPermission("gampong:read_draft") {
		statusFilter = strings.TrimSpace(q.Get("status"))
		if statusFilter != "" && statusFilter != "active" && statusFilter != "draft" {
			response.Error(w, http.StatusBadRequest, "Parameter status hanya boleh active atau draft")
			return
		}
	}

	items, total, err := h.repo.ListGampong(r.Context(), ListFilter{
		KecamatanID: kecID,
		Kategori:    strings.TrimSpace(q.Get("kategori")),
		Status:      statusFilter,
		Search:      strings.TrimSpace(q.Get("q")),
		Page:        page,
		PerPage:     perPage,
	})
	if err != nil {
		response.InternalError(w, r, "Gagal memuat daftar gampong", err)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	response.Paginated(w, http.StatusOK, "OK", items, response.PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		TotalItems: total,
		TotalPages: totalPages,
	})
}

// Boundaries returns an RFC 7946 FeatureCollection of gampong boundaries.
func (h *Handler) Boundaries(w http.ResponseWriter, r *http.Request) {
	var kecID int64
	if raw := strings.TrimSpace(r.URL.Query().Get("kecamatan_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(w, http.StatusBadRequest, "Parameter kecamatan_id tidak valid")
			return
		}
		kecID = parsed
	}

	statusFilter := "active"
	if user, ok := middleware.UserFromContext(r.Context()); ok && user.HasPermission("gampong:read_draft") {
		statusFilter = ""
	}

	fc, err := h.repo.ListBoundaries(r.Context(), kecID, statusFilter)
	if err != nil {
		response.InternalError(w, r, "Gagal memuat batas wilayah gampong", err)
		return
	}

	w.Header().Set("Cache-Control", "private, max-age=300")
	response.JSON(w, http.StatusOK, "OK", fc)
}

// Detail returns the full profile, gallery, SDGs (with manual parameters), statistics, and indicators of a gampong.
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Slug gampong wajib diisi")
		return
	}

	var tahunPtr *uint16
	if rawYear := strings.TrimSpace(r.URL.Query().Get("tahun")); rawYear != "" {
		y, err := strconv.ParseUint(rawYear, 10, 16)
		if err != nil || y < 2000 || y > 2100 {
			response.Error(w, http.StatusBadRequest, "Parameter tahun tidak valid")
			return
		}
		yv := uint16(y)
		tahunPtr = &yv
	}

	var bulanPtr *uint8
	if rawMonth := strings.TrimSpace(r.URL.Query().Get("bulan")); rawMonth != "" {
		m, err := strconv.ParseUint(rawMonth, 10, 8)
		if err != nil || m > 12 {
			response.Error(w, http.StatusBadRequest, "Parameter bulan harus bernilai 0 sampai 12")
			return
		}
		mv := uint8(m)
		bulanPtr = &mv
	}

	statusFilter := "active"
	if user, ok := middleware.UserFromContext(r.Context()); ok && user.HasPermission("gampong:read_draft") {
		statusFilter = ""
	}

	profile, err := h.repo.GetProfileBySlug(r.Context(), slug, statusFilter, tahunPtr, bulanPtr)
	if err != nil {
		if errors.Is(err, ErrGampongNotFound) {
			response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat profil gampong", err)
		return
	}

	response.JSON(w, http.StatusOK, "OK", profile)
}

// Create creates a new gampong.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	in, fieldErrs, ok := parseSaveGampongRequest(r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	created, err := h.repo.CreateGampong(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, ErrKecamatanNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"kecamatan_id": {"Kecamatan tidak ditemukan"}})
		case errors.Is(err, ErrDuplicateGampong):
			response.Error(w, http.StatusConflict, "Kode gampong atau slug sudah digunakan")
		default:
			response.InternalError(w, r, "Gagal membuat data gampong", err)
		}
		return
	}
	response.JSON(w, http.StatusCreated, "Gampong berhasil dibuat", created)
}

// Update modifies an existing gampong.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID gampong tidak valid")
		return
	}

	in, fieldErrs, validJSON := parseSaveGampongRequest(r)
	if !validJSON {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	updated, err := h.repo.UpdateGampong(r.Context(), id, in)
	if err != nil {
		switch {
		case errors.Is(err, ErrGampongNotFound):
			response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
		case errors.Is(err, ErrKecamatanNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"kecamatan_id": {"Kecamatan tidak ditemukan"}})
		case errors.Is(err, ErrDuplicateGampong):
			response.Error(w, http.StatusConflict, "Kode gampong atau slug sudah digunakan")
		default:
			response.InternalError(w, r, "Gagal memperbarui gampong", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Gampong berhasil diperbarui", updated)
}

// Delete removes a gampong by ID.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID gampong tidak valid")
		return
	}
	if err := h.repo.DeleteGampong(r.Context(), id); err != nil {
		if errors.Is(err, ErrGampongNotFound) {
			response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus gampong", err)
		return
	}
	response.JSON(w, http.StatusOK, "Gampong berhasil dihapus", nil)
}

// UpsertStatistics inserts or updates monthly/yearly statistics for a gampong.
func (h *Handler) UpsertStatistics(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID gampong tidak valid")
		return
	}

	var req upsertStatisticsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	fieldErrors := map[string][]string{}
	if req.Tahun < 2000 || req.Tahun > 2100 {
		fieldErrors["tahun"] = []string{"Tahun harus antara 2000 dan 2100"}
	}
	if req.Bulan > 12 {
		fieldErrors["bulan"] = []string{"Bulan harus antara 0 (tahunan) sampai 12"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	var userID int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		userID = user.ID
	}

	err := h.repo.UpsertStatistics(r.Context(), id, req.Tahun, req.Bulan, StatisticsItem{
		LuasWilayahKm2:      req.LuasWilayahKm2,
		JumlahPenduduk:      req.JumlahPenduduk,
		KepalaKeluarga:      req.KepalaKeluarga,
		GarisPantaiKm:       req.GarisPantaiKm,
		EkosistemMangroveHa: req.EkosistemMangroveHa,
		SumberData:          strings.TrimSpace(req.SumberData),
	}, userID)
	if err != nil {
		if errors.Is(err, ErrGampongNotFound) {
			response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menyimpan statistik gampong", err)
		return
	}
	response.JSON(w, http.StatusOK, "Statistik gampong berhasil disimpan", nil)
}

// UpsertSDGs upserts batch SDG goal scores and manual parameters for a period.
func (h *Handler) UpsertSDGs(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID gampong tidak valid")
		return
	}

	var req upsertSDGsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	fieldErrors := map[string][]string{}
	if req.Tahun < 2000 || req.Tahun > 2100 {
		fieldErrors["tahun"] = []string{"Tahun harus antara 2000 dan 2100"}
	}
	if req.Bulan > 12 {
		fieldErrors["bulan"] = []string{"Bulan harus antara 0 (tahunan) sampai 12"}
	}
	if len(req.Scores) == 0 {
		fieldErrors["scores"] = []string{"Daftar skor SDGs tidak boleh kosong"}
	}

	inputs := make([]SDGScoreInput, 0, len(req.Scores))
	for _, sc := range req.Scores {
		code := strings.TrimSpace(strings.ToUpper(sc.Code))
		src := strings.TrimSpace(strings.ToLower(sc.ScoreSource))
		if src == "" {
			src = "manual"
		}
		if src != "manual" && src != "calculated" {
			fieldErrors["scores"] = []string{"score_source hanya boleh bernilai manual atau calculated"}
			break
		}
		if code == "" || sc.Score < 0 || sc.Score > 100 {
			fieldErrors["scores"] = []string{"Setiap skor SDGs harus memiliki code valid dan nilai 0..100"}
			break
		}
		cleanedParams := make([]SDGParameterInput, 0, len(sc.Parameters))
		for _, p := range sc.Parameters {
			pname := strings.TrimSpace(p.ParamName)
			if pname == "" {
				fieldErrors["scores"] = []string{"Nama parameter manual SDGs wajib diisi"}
				break
			}
			cleanedParams = append(cleanedParams, SDGParameterInput{
				ParamName:   pname,
				ParamValue:  p.ParamValue,
				TargetValue: p.TargetValue,
				Unit:        strings.TrimSpace(p.Unit),
				Notes:       strings.TrimSpace(p.Notes),
			})
		}
		if len(fieldErrors) > 0 {
			break
		}
		inputs = append(inputs, SDGScoreInput{
			Code:        code,
			Score:       sc.Score,
			ScoreSource: src,
			Notes:       strings.TrimSpace(sc.Notes),
			Parameters:  cleanedParams,
		})
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	var userID int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		userID = user.ID
	}

	if err := h.repo.UpsertSDGScores(r.Context(), id, req.Tahun, req.Bulan, inputs, userID); err != nil {
		switch {
		case errors.Is(err, ErrGampongNotFound):
			response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
		case errors.Is(err, ErrInvalidSDGCode):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"scores": {err.Error()}})
		default:
			response.InternalError(w, r, "Gagal menyimpan skor SDGs", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Skor & parameter SDGs berhasil disimpan", nil)
}

// ReplaceIndicators replaces key indicators for a gampong and period.
func (h *Handler) ReplaceIndicators(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID gampong tidak valid")
		return
	}

	var req replaceIndicatorsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	fieldErrors := map[string][]string{}
	if req.Tahun < 2000 || req.Tahun > 2100 {
		fieldErrors["tahun"] = []string{"Tahun harus antara 2000 dan 2100"}
	}
	if req.Bulan > 12 {
		fieldErrors["bulan"] = []string{"Bulan harus antara 0 (tahunan) sampai 12"}
	}
	inputs := make([]IndicatorInput, 0, len(req.Indicators))
	for _, it := range req.Indicators {
		code := strings.TrimSpace(it.Code)
		label := strings.TrimSpace(it.Label)
		if code == "" || label == "" {
			fieldErrors["indicators"] = []string{"Setiap indikator wajib memiliki code dan label"}
			break
		}
		inputs = append(inputs, IndicatorInput{
			Code:     code,
			Label:    label,
			Value:    it.Value,
			Unit:     strings.TrimSpace(it.Unit),
			ColorKey: strings.TrimSpace(it.ColorKey),
		})
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	var userID int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		userID = user.ID
	}

	if err := h.repo.ReplaceIndicators(r.Context(), id, req.Tahun, req.Bulan, inputs, userID); err != nil {
		if errors.Is(err, ErrGampongNotFound) {
			response.Error(w, http.StatusNotFound, "Gampong tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menyimpan indikator kunci", err)
		return
	}
	response.JSON(w, http.StatusOK, "Indikator kunci berhasil disimpan", nil)
}

func parseSaveGampongRequest(r *http.Request) (SaveGampongInput, map[string][]string, bool) {
	var req saveGampongRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SaveGampongInput{}, nil, false
	}

	req.KodeGampong = strings.TrimSpace(req.KodeGampong)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Slug == "" && req.Nama != "" {
		req.Slug = slugify(req.Nama)
	}
	req.Status = strings.TrimSpace(strings.ToLower(req.Status))
	if req.Status == "" {
		req.Status = "active"
	}

	fieldErrors := map[string][]string{}
	if req.KecamatanID == 0 {
		fieldErrors["kecamatan_id"] = []string{"Kecamatan wajib dipilih"}
	}
	if req.KodeGampong == "" {
		fieldErrors["kode_gampong"] = []string{"Kode gampong wajib diisi"}
	}
	if req.Nama == "" {
		fieldErrors["nama"] = []string{"Nama gampong wajib diisi"}
	}
	if req.Slug == "" {
		fieldErrors["slug"] = []string{"Slug gampong wajib diisi"}
	}
	if req.Status != "active" && req.Status != "draft" {
		fieldErrors["status"] = []string{"Status hanya boleh active atau draft"}
	}

	boundary := ""
	if len(req.BoundaryGeoJSON) > 0 && string(req.BoundaryGeoJSON) != "null" {
		if !json.Valid(req.BoundaryGeoJSON) {
			fieldErrors["boundary_geojson"] = []string{"boundary_geojson harus berupa JSON valid"}
		} else {
			boundary = string(req.BoundaryGeoJSON)
		}
	}

	return SaveGampongInput{
		KecamatanID:     req.KecamatanID,
		KodeGampong:     req.KodeGampong,
		Slug:            req.Slug,
		Nama:            req.Nama,
		Kategori:        strings.TrimSpace(req.Kategori),
		Deskripsi:       strings.TrimSpace(req.Deskripsi),
		CenterLat:       req.CenterLat,
		CenterLng:       req.CenterLng,
		BoundaryGeoJSON: boundary,
		IsEvacuationHub: req.IsEvacuationHub,
		Status:          req.Status,
	}, fieldErrors, true
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}

func parsePositiveInt(raw string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	var b strings.Builder
	prevDash := false
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			b.WriteRune(ch)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
