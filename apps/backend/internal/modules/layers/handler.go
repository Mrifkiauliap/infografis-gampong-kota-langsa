package layers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// Handler exposes map layer and spatial feature endpoints.
type Handler struct {
	repo           Repository
	maxImportBytes int64
}

// NewHandler constructs a layers Handler.
func NewHandler(repo Repository, maxImportBytes int64) *Handler {
	if maxImportBytes <= 0 {
		maxImportBytes = 10 * 1024 * 1024
	}
	return &Handler{
		repo:           repo,
		maxImportBytes: maxImportBytes,
	}
}

type saveCategoryRequest struct {
	ParentID    *uint64 `json:"parent_id"`
	Slug        string  `json:"slug"`
	Nama        string  `json:"nama"`
	IconKey     string  `json:"icon_key"`
	Description string  `json:"description"`
	SortOrder   int32   `json:"sort_order"`
}

type saveLayerRequest struct {
	CategoryID        uint64          `json:"category_id"`
	Slug              string          `json:"slug"`
	Nama              string          `json:"nama"`
	GeometryType      string          `json:"geometry_type"`
	ColorHex          string          `json:"color_hex"`
	IconKey           string          `json:"icon_key"`
	Description       string          `json:"description"`
	DefaultAttributes json.RawMessage `json:"default_attributes"`
	DefaultVisible    bool            `json:"default_visible"`
	SortOrder         int32           `json:"sort_order"`
	IsActive          *bool           `json:"is_active"`
}

// ListCategories returns all hierarchical map layer categories.
func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListCategories(r.Context())
	if err != nil {
		response.InternalError(w, r, "Gagal memuat daftar kategori indikator", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", items)
}

// CreateCategory creates a new category or sub-category for map indicators.
func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	in, fieldErrs, ok := parseSaveCategoryRequest(r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	created, err := h.repo.CreateCategory(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCategoryParent):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"parent_id": {err.Error()}})
		case errors.Is(err, ErrDuplicateCategorySlug):
			response.Error(w, http.StatusConflict, "Slug kategori sudah digunakan")
		default:
			response.InternalError(w, r, "Gagal membuat kategori indikator", err)
		}
		return
	}
	response.JSON(w, http.StatusCreated, "Kategori indikator berhasil dibuat", created)
}

// UpdateCategory updates an existing hierarchical category.
func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID kategori tidak valid")
		return
	}

	in, fieldErrs, validJSON := parseSaveCategoryRequest(r)
	if !validJSON {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	updated, err := h.repo.UpdateCategory(r.Context(), id, in)
	if err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			response.Error(w, http.StatusNotFound, "Kategori indikator tidak ditemukan")
		case errors.Is(err, ErrInvalidCategoryParent):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"parent_id": {err.Error()}})
		case errors.Is(err, ErrDuplicateCategorySlug):
			response.Error(w, http.StatusConflict, "Slug kategori sudah digunakan")
		default:
			response.InternalError(w, r, "Gagal memperbarui kategori indikator", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Kategori indikator berhasil diperbarui", updated)
}

// DeleteCategory deletes a hierarchical category when empty.
func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID kategori tidak valid")
		return
	}
	if err := h.repo.DeleteCategory(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			response.Error(w, http.StatusNotFound, "Kategori indikator tidak ditemukan")
		case errors.Is(err, ErrCategoryInUse):
			response.Error(w, http.StatusConflict, "Kategori tidak dapat dihapus karena masih memiliki sub-kategori atau indikator")
		default:
			response.InternalError(w, r, "Gagal menghapus kategori indikator", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Kategori indikator berhasil dihapus", nil)
}

type saveFeatureRequest struct {
	LayerID    uint64          `json:"layer_id"`
	GampongID  *uint64         `json:"gampong_id"`
	Nama       string          `json:"nama"`
	Deskripsi  string          `json:"deskripsi"`
	Geometry   json.RawMessage `json:"geometry"`
	Properties json.RawMessage `json:"properties"`
	RecordedAt string          `json:"recorded_at"`
}

// GetFeaturesBySlug returns GeoJSON FeatureCollection for a single active layer.
func (h *Handler) GetFeaturesBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "layerSlug"))
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Slug layer wajib diisi")
		return
	}

	res, err := h.repo.GetFeaturesByLayerSlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, ErrLayerNotFound) {
			response.Error(w, http.StatusNotFound, "Lapisan peta tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat fitur lapisan peta", err)
		return
	}

	w.Header().Set("Cache-Control", "private, max-age=120")
	response.JSON(w, http.StatusOK, "OK", res)
}

// ListLayers returns all layers (including inactive) for management UI.
func (h *Handler) ListLayers(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListAllLayers(r.Context())
	if err != nil {
		response.InternalError(w, r, "Gagal memuat daftar lapisan peta", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", items)
}

// ListLayerFeatures returns tabular features inside a layer ID.
func (h *Handler) ListLayerFeatures(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID layer tidak valid")
		return
	}
	items, err := h.repo.ListFeaturesByLayerID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrLayerNotFound) {
			response.Error(w, http.StatusNotFound, "Layer tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat fitur layer", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", items)
}

// CreateLayer creates a new thematic layer.
func (h *Handler) CreateLayer(w http.ResponseWriter, r *http.Request) {
	in, fieldErrs, ok := parseSaveLayerRequest(r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	created, err := h.repo.CreateLayer(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"category_id": {"Kategori layer tidak ditemukan"}})
		case errors.Is(err, ErrDuplicateLayerSlug):
			response.Error(w, http.StatusConflict, "Slug layer sudah digunakan")
		default:
			response.InternalError(w, r, "Gagal membuat layer peta", err)
		}
		return
	}
	response.JSON(w, http.StatusCreated, "Layer peta berhasil dibuat", created)
}

// UpdateLayer updates an existing thematic layer.
func (h *Handler) UpdateLayer(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID layer tidak valid")
		return
	}

	in, fieldErrs, validJSON := parseSaveLayerRequest(r)
	if !validJSON {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	updated, err := h.repo.UpdateLayer(r.Context(), id, in)
	if err != nil {
		switch {
		case errors.Is(err, ErrLayerNotFound):
			response.Error(w, http.StatusNotFound, "Layer tidak ditemukan")
		case errors.Is(err, ErrCategoryNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"category_id": {"Kategori layer tidak ditemukan"}})
		case errors.Is(err, ErrDuplicateLayerSlug):
			response.Error(w, http.StatusConflict, "Slug layer sudah digunakan")
		default:
			response.InternalError(w, r, "Gagal memperbarui layer peta", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Layer peta berhasil diperbarui", updated)
}

// DeleteLayer deletes a thematic layer.
func (h *Handler) DeleteLayer(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID layer tidak valid")
		return
	}
	if err := h.repo.DeleteLayer(r.Context(), id); err != nil {
		if errors.Is(err, ErrLayerNotFound) {
			response.Error(w, http.StatusNotFound, "Layer tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus layer peta", err)
		return
	}
	response.JSON(w, http.StatusOK, "Layer peta berhasil dihapus", nil)
}

// CreateFeature creates a spatial feature inside a layer.
func (h *Handler) CreateFeature(w http.ResponseWriter, r *http.Request) {
	in, fieldErrs, ok := parseSaveFeatureRequest(r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	var userID int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		userID = user.ID
	}

	id, err := h.repo.CreateFeature(r.Context(), in, userID)
	if err != nil {
		if errors.Is(err, ErrLayerNotFound) {
			response.ValidationError(w, "Validasi gagal", map[string][]string{"layer_id": {"Layer tidak ditemukan"}})
			return
		}
		response.InternalError(w, r, "Gagal menambah fitur peta", err)
		return
	}
	response.JSON(w, http.StatusCreated, "Fitur peta berhasil ditambahkan", map[string]uint64{"id": id})
}

// UpdateFeature updates an existing spatial feature.
func (h *Handler) UpdateFeature(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID fitur tidak valid")
		return
	}

	in, fieldErrs, validJSON := parseSaveFeatureRequest(r)
	if !validJSON {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrs)
		return
	}

	if err := h.repo.UpdateFeature(r.Context(), id, in); err != nil {
		switch {
		case errors.Is(err, ErrFeatureNotFound):
			response.Error(w, http.StatusNotFound, "Fitur peta tidak ditemukan")
		case errors.Is(err, ErrLayerNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{"layer_id": {"Layer tidak ditemukan"}})
		default:
			response.InternalError(w, r, "Gagal memperbarui fitur peta", err)
		}
		return
	}
	response.JSON(w, http.StatusOK, "Fitur peta berhasil diperbarui", nil)
}

// DeleteFeature deletes a spatial feature.
func (h *Handler) DeleteFeature(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID fitur tidak valid")
		return
	}
	if err := h.repo.DeleteFeature(r.Context(), id); err != nil {
		if errors.Is(err, ErrFeatureNotFound) {
			response.Error(w, http.StatusNotFound, "Fitur peta tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus fitur peta", err)
		return
	}
	response.JSON(w, http.StatusOK, "Fitur peta berhasil dihapus", nil)
}

// ImportGeoJSON imports a GeoJSON FeatureCollection file or JSON payload into a layer.
func (h *Handler) ImportGeoJSON(w http.ResponseWriter, r *http.Request) {
	layerID, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID layer tidak valid")
		return
	}

	replaceExisting := strings.EqualFold(r.URL.Query().Get("replace"), "true")
	filename := "payload.geojson"

	r.Body = http.MaxBytesReader(w, r.Body, h.maxImportBytes)
	var rawGeoJSON []byte
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(h.maxImportBytes); err != nil {
			response.Error(w, http.StatusBadRequest, "File GeoJSON terlalu besar atau tidak valid")
			return
		}
		if r.FormValue("replace") == "true" {
			replaceExisting = true
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			response.ValidationError(w, "Validasi gagal", map[string][]string{"file": {"File .geojson wajib diunggah"}})
			return
		}
		defer file.Close()
		filename = header.Filename
		rawGeoJSON, err = io.ReadAll(file)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Gagal membaca file GeoJSON")
			return
		}
	} else {
		var err error
		rawGeoJSON, err = io.ReadAll(r.Body)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Gagal membaca payload GeoJSON")
			return
		}
	}

	var fc struct {
		Type     string `json:"type"`
		Features []struct {
			Type       string          `json:"type"`
			Properties map[string]any  `json:"properties"`
			Geometry   json.RawMessage `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(rawGeoJSON, &fc); err != nil || fc.Type != "FeatureCollection" {
		response.ValidationError(w, "Validasi gagal", map[string][]string{
			"file": {"Payload harus berupa GeoJSON FeatureCollection yang valid"},
		})
		return
	}

	inputs := make([]SaveFeatureInput, 0, len(fc.Features))
	for idx, f := range fc.Features {
		geomType, lat, lng, err := inspectGeometry(f.Geometry)
		if err != nil {
			response.ValidationError(w, "Validasi gagal", map[string][]string{
				"features": {fmt.Sprintf("Fitur index %d memiliki geometry tidak valid", idx)},
			})
			return
		}

		nama := fmt.Sprintf("Fitur #%d", idx+1)
		deskripsi := ""
		if v, ok := f.Properties["nama"].(string); ok && strings.TrimSpace(v) != "" {
			nama = strings.TrimSpace(v)
		} else if v, ok := f.Properties["name"].(string); ok && strings.TrimSpace(v) != "" {
			nama = strings.TrimSpace(v)
		}
		if v, ok := f.Properties["deskripsi"].(string); ok {
			deskripsi = strings.TrimSpace(v)
		}

		var propsJSON string
		if len(f.Properties) > 0 {
			if b, err := json.Marshal(f.Properties); err == nil {
				propsJSON = string(b)
			}
		}

		inputs = append(inputs, SaveFeatureInput{
			LayerID:         layerID,
			Nama:            nama,
			Deskripsi:       deskripsi,
			GeometryType:    geomType,
			Latitude:        lat,
			Longitude:       lng,
			GeoJSONGeometry: string(f.Geometry),
			PropertiesJSON:  propsJSON,
		})
	}

	var userID int64
	if user, ok := middleware.UserFromContext(r.Context()); ok {
		userID = user.ID
	}

	count, err := h.repo.ImportGeoJSONFeatures(r.Context(), layerID, replaceExisting, filename, inputs, userID)
	if err != nil {
		if errors.Is(err, ErrLayerNotFound) {
			response.Error(w, http.StatusNotFound, "Layer tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal mengimpor fitur GeoJSON", err)
		return
	}

	response.JSON(w, http.StatusOK, "Import GeoJSON berhasil", map[string]any{
		"imported_count": count,
		"replaced":       replaceExisting,
	})
}

func parseSaveCategoryRequest(r *http.Request) (SaveCategoryInput, map[string][]string, bool) {
	var req saveCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SaveCategoryInput{}, nil, false
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Slug == "" && req.Nama != "" {
		req.Slug = slugify(req.Nama)
	}

	fieldErrors := map[string][]string{}
	if req.Nama == "" {
		fieldErrors["nama"] = []string{"Nama kategori wajib diisi"}
	}
	if req.Slug == "" {
		fieldErrors["slug"] = []string{"Slug kategori wajib diisi"}
	}

	var parentID *uint64
	if req.ParentID != nil && *req.ParentID > 0 {
		v := *req.ParentID
		parentID = &v
	}

	return SaveCategoryInput{
		ParentID:    parentID,
		Slug:        req.Slug,
		Nama:        req.Nama,
		IconKey:     strings.TrimSpace(req.IconKey),
		Description: strings.TrimSpace(req.Description),
		SortOrder:   req.SortOrder,
	}, fieldErrors, true
}

func parseSaveLayerRequest(r *http.Request) (SaveLayerInput, map[string][]string, bool) {
	var req saveLayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SaveLayerInput{}, nil, false
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Slug == "" && req.Nama != "" {
		req.Slug = slugify(req.Nama)
	}
	req.GeometryType = strings.TrimSpace(strings.ToLower(req.GeometryType))
	req.ColorHex = strings.TrimSpace(req.ColorHex)
	if req.ColorHex == "" {
		req.ColorHex = "#2563EB"
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	fieldErrors := map[string][]string{}
	if req.CategoryID == 0 {
		fieldErrors["category_id"] = []string{"Kategori layer wajib dipilih"}
	}
	if req.Nama == "" {
		fieldErrors["nama"] = []string{"Nama layer wajib diisi"}
	}
	if req.Slug == "" {
		fieldErrors["slug"] = []string{"Slug layer wajib diisi"}
	}
	switch req.GeometryType {
	case "polygon", "line", "point", "mixed":
	default:
		fieldErrors["geometry_type"] = []string{"geometry_type harus polygon, line, point, atau mixed"}
	}

	var defaultAttrsJSON string
	if len(req.DefaultAttributes) > 0 && string(req.DefaultAttributes) != "null" {
		if !json.Valid(req.DefaultAttributes) {
			fieldErrors["default_attributes"] = []string{"default_attributes harus berupa JSON valid"}
		} else {
			defaultAttrsJSON = string(req.DefaultAttributes)
		}
	}

	return SaveLayerInput{
		CategoryID:            req.CategoryID,
		Slug:                  req.Slug,
		Nama:                  req.Nama,
		GeometryType:          req.GeometryType,
		ColorHex:              req.ColorHex,
		IconKey:               strings.TrimSpace(req.IconKey),
		Description:           strings.TrimSpace(req.Description),
		DefaultAttributesJSON: defaultAttrsJSON,
		DefaultVisible:        req.DefaultVisible,
		SortOrder:             req.SortOrder,
		IsActive:              isActive,
	}, fieldErrors, true
}

func parseSaveFeatureRequest(r *http.Request) (SaveFeatureInput, map[string][]string, bool) {
	var req saveFeatureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SaveFeatureInput{}, nil, false
	}

	req.Nama = strings.TrimSpace(req.Nama)
	fieldErrors := map[string][]string{}
	if req.LayerID == 0 {
		fieldErrors["layer_id"] = []string{"Layer wajib dipilih"}
	}
	if req.Nama == "" {
		fieldErrors["nama"] = []string{"Nama fitur wajib diisi"}
	}

	geomType, lat, lng, err := inspectGeometry(req.Geometry)
	if err != nil {
		fieldErrors["geometry"] = []string{"Geometry GeoJSON tidak valid"}
	}

	var propsJSON string
	if len(req.Properties) > 0 && string(req.Properties) != "null" {
		if !json.Valid(req.Properties) {
			fieldErrors["properties"] = []string{"Properties harus berupa JSON valid"}
		} else {
			propsJSON = string(req.Properties)
		}
	}

	var recordedAt *time.Time
	if raw := strings.TrimSpace(req.RecordedAt); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			fieldErrors["recorded_at"] = []string{"Format recorded_at harus YYYY-MM-DD"}
		} else {
			recordedAt = &t
		}
	}

	return SaveFeatureInput{
		LayerID:         req.LayerID,
		GampongID:       req.GampongID,
		Nama:            req.Nama,
		Deskripsi:       strings.TrimSpace(req.Deskripsi),
		GeometryType:    geomType,
		Latitude:        lat,
		Longitude:       lng,
		GeoJSONGeometry: string(req.Geometry),
		PropertiesJSON:  propsJSON,
		RecordedAt:      recordedAt,
	}, fieldErrors, true
}

func inspectGeometry(raw json.RawMessage) (string, *float64, *float64, error) {
	if len(raw) == 0 || !json.Valid(raw) {
		return "", nil, nil, errors.New("invalid json")
	}
	var g struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	}
	if err := json.Unmarshal(raw, &g); err != nil || g.Type == "" || len(g.Coordinates) == 0 {
		return "", nil, nil, errors.New("missing type or coordinates")
	}
	if g.Type == "Point" {
		var coords []float64
		if err := json.Unmarshal(g.Coordinates, &coords); err != nil || len(coords) < 2 {
			return "", nil, nil, errors.New("invalid point coordinates")
		}
		lng, lat := coords[0], coords[1]
		return g.Type, &lat, &lng, nil
	}
	return g.Type, nil, nil, nil
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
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
