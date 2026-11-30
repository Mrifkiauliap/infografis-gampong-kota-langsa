package layers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
)

var (
	// ErrLayerNotFound indicates the requested map layer does not exist.
	ErrLayerNotFound = errors.New("layer not found")
	// ErrCategoryNotFound indicates the specified category_id does not exist.
	ErrCategoryNotFound = errors.New("layer category not found")
	// ErrFeatureNotFound indicates the requested map feature does not exist.
	ErrFeatureNotFound = errors.New("feature not found")
	// ErrDuplicateLayerSlug indicates duplicate layer slug.
	ErrDuplicateLayerSlug = errors.New("slug layer sudah digunakan")
)

// LayerItem represents a thematic map layer configuration.
type LayerItem struct {
	ID             uint64 `json:"id"`
	CategoryID     uint64 `json:"category_id"`
	Slug           string `json:"slug"`
	Nama           string `json:"nama"`
	GeometryType   string `json:"geometry_type"`
	ColorHex       string `json:"color_hex"`
	IconKey        string `json:"icon_key"`
	DefaultVisible bool   `json:"default_visible"`
	SortOrder      int32  `json:"sort_order"`
	IsActive       bool   `json:"is_active"`
}

// LayerInfoSummary represents lightweight layer metadata returned with features.
type LayerInfoSummary struct {
	Slug     string `json:"slug"`
	Nama     string `json:"nama"`
	ColorHex string `json:"color_hex"`
	IconKey  string `json:"icon_key"`
}

// FeatureCollection represents an RFC 7946 FeatureCollection.
type FeatureCollection struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

// Feature represents an RFC 7946 GeoJSON Feature.
type Feature struct {
	Type       string          `json:"type"`
	Properties map[string]any  `json:"properties"`
	Geometry   json.RawMessage `json:"geometry"`
}

// LayerFeaturesResponse matches GET /api/v1/layers/{layerSlug}/features.
type LayerFeaturesResponse struct {
	Layer             LayerInfoSummary  `json:"layer"`
	FeatureCollection FeatureCollection `json:"feature_collection"`
}

// SaveLayerInput holds fields to create or update a map layer.
type SaveLayerInput struct {
	CategoryID     uint64
	Slug           string
	Nama           string
	GeometryType   string
	ColorHex       string
	IconKey        string
	DefaultVisible bool
	SortOrder      int32
	IsActive       bool
}

// SaveFeatureInput holds fields to create or update a map feature.
type SaveFeatureInput struct {
	LayerID         uint64
	GampongID       *uint64
	Nama            string
	Deskripsi       string
	GeometryType    string
	Latitude        *float64
	Longitude       *float64
	GeoJSONGeometry string
	PropertiesJSON  string
	RecordedAt      *time.Time
}

// FeatureRecord represents a stored map_features row for admin management.
type FeatureRecord struct {
	ID              uint64          `json:"id"`
	LayerID         uint64          `json:"layer_id"`
	GampongID       *uint64         `json:"gampong_id"`
	GampongSlug     string          `json:"gampong_slug,omitempty"`
	Nama            string          `json:"nama"`
	Deskripsi       string          `json:"deskripsi"`
	GeometryType    string          `json:"geometry_type"`
	Latitude        *string         `json:"latitude"`
	Longitude       *string         `json:"longitude"`
	Geometry        json.RawMessage `json:"geometry"`
	Properties      json.RawMessage `json:"properties,omitempty"`
	RecordedAt      *string         `json:"recorded_at"`
}

// Repository defines database operations for map layers and features.
type Repository interface {
	GetFeaturesByLayerSlug(ctx context.Context, slug string) (LayerFeaturesResponse, error)
	ListAllLayers(ctx context.Context) ([]LayerItem, error)
	ListFeaturesByLayerID(ctx context.Context, layerID uint64) ([]FeatureRecord, error)
	CreateLayer(ctx context.Context, in SaveLayerInput) (LayerItem, error)
	UpdateLayer(ctx context.Context, id uint64, in SaveLayerInput) (LayerItem, error)
	DeleteLayer(ctx context.Context, id uint64) error
	CreateFeature(ctx context.Context, in SaveFeatureInput, userID int64) (uint64, error)
	UpdateFeature(ctx context.Context, id uint64, in SaveFeatureInput) error
	DeleteFeature(ctx context.Context, id uint64) error
	ImportGeoJSONFeatures(ctx context.Context, layerID uint64, replaceExisting bool, filename string, features []SaveFeatureInput, userID int64) (int, error)
}

// MySQLStore implements Repository using sqlc queries.
type MySQLStore struct {
	conn *sql.DB
	q    *db.Queries
}

// NewMySQLStore constructs a MySQL-backed layers store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{
		conn: conn,
		q:    db.New(conn),
	}
}

// GetFeaturesByLayerSlug loads an active layer and its GeoJSON FeatureCollection.
func (s *MySQLStore) GetFeaturesByLayerSlug(ctx context.Context, slug string) (LayerFeaturesResponse, error) {
	layer, err := s.q.GetMapLayerBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LayerFeaturesResponse{}, ErrLayerNotFound
		}
		return LayerFeaturesResponse{}, fmt.Errorf("get layer by slug: %w", err)
	}
	if !layer.IsActive {
		return LayerFeaturesResponse{}, ErrLayerNotFound
	}

	rows, err := s.q.ListMapFeaturesByLayerID(ctx, layer.ID)
	if err != nil {
		return LayerFeaturesResponse{}, fmt.Errorf("list layer features: %w", err)
	}

	features := make([]Feature, 0, len(rows))
	for _, r := range rows {
		if !json.Valid([]byte(r.GeojsonGeometry)) {
			continue
		}
		props := map[string]any{
			"id":        r.ID,
			"nama":      r.Nama,
			"deskripsi": r.Deskripsi,
		}
		if r.GampongSlug != "" {
			props["gampong_slug"] = r.GampongSlug
		}
		if r.RecordedAt.Valid {
			props["recorded_at"] = r.RecordedAt.Time.Format("2006-01-02")
		}
		if r.PropertiesJson != "" && json.Valid([]byte(r.PropertiesJson)) {
			var attrs any
			if err := json.Unmarshal([]byte(r.PropertiesJson), &attrs); err == nil {
				props["attributes"] = attrs
			}
		}

		features = append(features, Feature{
			Type:       "Feature",
			Properties: props,
			Geometry:   json.RawMessage(r.GeojsonGeometry),
		})
	}

	return LayerFeaturesResponse{
		Layer: LayerInfoSummary{
			Slug:     layer.Slug,
			Nama:     layer.Nama,
			ColorHex: layer.ColorHex,
			IconKey:  layer.IconKey,
		},
		FeatureCollection: FeatureCollection{
			Type:     "FeatureCollection",
			Features: features,
		},
	}, nil
}

// ListAllLayers returns all layers regardless of is_active status.
func (s *MySQLStore) ListAllLayers(ctx context.Context) ([]LayerItem, error) {
	rows, err := s.q.ListMapLayers(ctx, db.ListMapLayersParams{ActiveFilter: -1})
	if err != nil {
		return nil, fmt.Errorf("list all layers: %w", err)
	}
	out := make([]LayerItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, LayerItem{
			ID:             r.ID,
			CategoryID:     r.CategoryID,
			Slug:           r.Slug,
			Nama:           r.Nama,
			GeometryType:   r.GeometryType,
			ColorHex:       r.ColorHex,
			IconKey:        r.IconKey,
			DefaultVisible: r.DefaultVisible,
			SortOrder:      r.SortOrder,
			IsActive:       r.IsActive,
		})
	}
	return out, nil
}

// ListFeaturesByLayerID returns tabular feature records for a layer.
func (s *MySQLStore) ListFeaturesByLayerID(ctx context.Context, layerID uint64) ([]FeatureRecord, error) {
	if _, err := s.q.GetMapLayerByID(ctx, layerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLayerNotFound
		}
		return nil, fmt.Errorf("lookup layer: %w", err)
	}

	rows, err := s.q.ListMapFeaturesByLayerID(ctx, layerID)
	if err != nil {
		return nil, fmt.Errorf("list features: %w", err)
	}
	out := make([]FeatureRecord, 0, len(rows))
	for _, r := range rows {
		var gid *uint64
		if r.GampongID.Valid && r.GampongID.Int64 > 0 {
			v := uint64(r.GampongID.Int64)
			gid = &v
		}
		var lat, lng, recAt *string
		if r.Latitude.Valid {
			v := r.Latitude.String
			lat = &v
		}
		if r.Longitude.Valid {
			v := r.Longitude.String
			lng = &v
		}
		if r.RecordedAt.Valid {
			v := r.RecordedAt.Time.Format("2006-01-02")
			recAt = &v
		}
		var props json.RawMessage
		if r.PropertiesJson != "" && json.Valid([]byte(r.PropertiesJson)) {
			props = json.RawMessage(r.PropertiesJson)
		}

		out = append(out, FeatureRecord{
			ID:           r.ID,
			LayerID:      r.LayerID,
			GampongID:    gid,
			GampongSlug:  r.GampongSlug,
			Nama:         r.Nama,
			Deskripsi:    r.Deskripsi,
			GeometryType: r.GeometryType,
			Latitude:     lat,
			Longitude:    lng,
			Geometry:     json.RawMessage(r.GeojsonGeometry),
			Properties:   props,
			RecordedAt:   recAt,
		})
	}
	return out, nil
}

// CreateLayer creates a new thematic map layer.
func (s *MySQLStore) CreateLayer(ctx context.Context, in SaveLayerInput) (LayerItem, error) {
	exists, err := s.q.MapLayerCategoryExists(ctx, in.CategoryID)
	if err != nil {
		return LayerItem{}, fmt.Errorf("check category: %w", err)
	}
	if exists == 0 {
		return LayerItem{}, ErrCategoryNotFound
	}

	res, err := s.q.InsertMapLayer(ctx, db.InsertMapLayerParams{
		CategoryID:     in.CategoryID,
		Slug:           in.Slug,
		Nama:           in.Nama,
		GeometryType:   in.GeometryType,
		ColorHex:       in.ColorHex,
		IconKey:        sql.NullString{String: in.IconKey, Valid: in.IconKey != ""},
		DefaultVisible: in.DefaultVisible,
		SortOrder:      in.SortOrder,
		IsActive:       in.IsActive,
	})
	if err != nil {
		if isDuplicateErr(err) {
			return LayerItem{}, ErrDuplicateLayerSlug
		}
		return LayerItem{}, fmt.Errorf("insert layer: %w", err)
	}
	id, _ := res.LastInsertId()
	r, err := s.q.GetMapLayerByID(ctx, uint64(id))
	if err != nil {
		return LayerItem{}, fmt.Errorf("reload layer: %w", err)
	}
	return LayerItem{
		ID:             r.ID,
		CategoryID:     r.CategoryID,
		Slug:           r.Slug,
		Nama:           r.Nama,
		GeometryType:   r.GeometryType,
		ColorHex:       r.ColorHex,
		IconKey:        r.IconKey,
		DefaultVisible: r.DefaultVisible,
		SortOrder:      r.SortOrder,
		IsActive:       r.IsActive,
	}, nil
}

// UpdateLayer updates an existing map layer.
func (s *MySQLStore) UpdateLayer(ctx context.Context, id uint64, in SaveLayerInput) (LayerItem, error) {
	if _, err := s.q.GetMapLayerByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LayerItem{}, ErrLayerNotFound
		}
		return LayerItem{}, fmt.Errorf("lookup layer: %w", err)
	}

	exists, err := s.q.MapLayerCategoryExists(ctx, in.CategoryID)
	if err != nil {
		return LayerItem{}, fmt.Errorf("check category: %w", err)
	}
	if exists == 0 {
		return LayerItem{}, ErrCategoryNotFound
	}

	if _, err := s.q.UpdateMapLayer(ctx, db.UpdateMapLayerParams{
		CategoryID:     in.CategoryID,
		Slug:           in.Slug,
		Nama:           in.Nama,
		GeometryType:   in.GeometryType,
		ColorHex:       in.ColorHex,
		IconKey:        sql.NullString{String: in.IconKey, Valid: in.IconKey != ""},
		DefaultVisible: in.DefaultVisible,
		SortOrder:      in.SortOrder,
		IsActive:       in.IsActive,
		ID:             id,
	}); err != nil {
		if isDuplicateErr(err) {
			return LayerItem{}, ErrDuplicateLayerSlug
		}
		return LayerItem{}, fmt.Errorf("update layer: %w", err)
	}

	r, err := s.q.GetMapLayerByID(ctx, id)
	if err != nil {
		return LayerItem{}, fmt.Errorf("reload layer: %w", err)
	}
	return LayerItem{
		ID:             r.ID,
		CategoryID:     r.CategoryID,
		Slug:           r.Slug,
		Nama:           r.Nama,
		GeometryType:   r.GeometryType,
		ColorHex:       r.ColorHex,
		IconKey:        r.IconKey,
		DefaultVisible: r.DefaultVisible,
		SortOrder:      r.SortOrder,
		IsActive:       r.IsActive,
	}, nil
}

// DeleteLayer deletes a map layer by ID.
func (s *MySQLStore) DeleteLayer(ctx context.Context, id uint64) error {
	affected, err := s.q.DeleteMapLayerByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete layer: %w", err)
	}
	if affected == 0 {
		return ErrLayerNotFound
	}
	return nil
}

// CreateFeature inserts a single spatial feature.
func (s *MySQLStore) CreateFeature(ctx context.Context, in SaveFeatureInput, userID int64) (uint64, error) {
	if _, err := s.q.GetMapLayerByID(ctx, in.LayerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrLayerNotFound
		}
		return 0, fmt.Errorf("lookup layer: %w", err)
	}

	res, err := s.q.InsertMapFeature(ctx, db.InsertMapFeatureParams{
		LayerID:         in.LayerID,
		GampongID:       toNullInt64(in.GampongID),
		Nama:            in.Nama,
		Deskripsi:       nullStr(in.Deskripsi),
		GeometryType:    in.GeometryType,
		Latitude:        formatNullCoord(in.Latitude),
		Longitude:       formatNullCoord(in.Longitude),
		GeojsonGeometry: in.GeoJSONGeometry,
		PropertiesJson:  nullStr(in.PropertiesJSON),
		RecordedAt:      toNullTime(in.RecordedAt),
		CreatedBy:       sql.NullInt64{Int64: userID, Valid: userID > 0},
	})
	if err != nil {
		return 0, fmt.Errorf("insert feature: %w", err)
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

// UpdateFeature updates an existing spatial feature.
func (s *MySQLStore) UpdateFeature(ctx context.Context, id uint64, in SaveFeatureInput) error {
	if _, err := s.q.GetMapLayerByID(ctx, in.LayerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrLayerNotFound
		}
		return fmt.Errorf("lookup layer: %w", err)
	}

	affected, err := s.q.UpdateMapFeature(ctx, db.UpdateMapFeatureParams{
		LayerID:         in.LayerID,
		GampongID:       toNullInt64(in.GampongID),
		Nama:            in.Nama,
		Deskripsi:       nullStr(in.Deskripsi),
		GeometryType:    in.GeometryType,
		Latitude:        formatNullCoord(in.Latitude),
		Longitude:       formatNullCoord(in.Longitude),
		GeojsonGeometry: in.GeoJSONGeometry,
		PropertiesJson:  nullStr(in.PropertiesJSON),
		RecordedAt:      toNullTime(in.RecordedAt),
		ID:              id,
	})
	if err != nil {
		return fmt.Errorf("update feature: %w", err)
	}
	if affected == 0 {
		return ErrFeatureNotFound
	}
	return nil
}

// DeleteFeature removes a map feature by ID.
func (s *MySQLStore) DeleteFeature(ctx context.Context, id uint64) error {
	affected, err := s.q.DeleteMapFeatureByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete feature: %w", err)
	}
	if affected == 0 {
		return ErrFeatureNotFound
	}
	return nil
}

// ImportGeoJSONFeatures imports a batch of GeoJSON features into layerID inside a transaction.
func (s *MySQLStore) ImportGeoJSONFeatures(ctx context.Context, layerID uint64, replaceExisting bool, filename string, features []SaveFeatureInput, userID int64) (int, error) {
	if _, err := s.q.GetMapLayerByID(ctx, layerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrLayerNotFound
		}
		return 0, fmt.Errorf("lookup layer: %w", err)
	}

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin geojson import tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	if replaceExisting {
		if err := qTx.DeleteMapFeaturesByLayerID(ctx, layerID); err != nil {
			return 0, fmt.Errorf("clear layer features: %w", err)
		}
	}

	for _, f := range features {
		if _, err := qTx.InsertMapFeature(ctx, db.InsertMapFeatureParams{
			LayerID:         layerID,
			GampongID:       toNullInt64(f.GampongID),
			Nama:            f.Nama,
			Deskripsi:       nullStr(f.Deskripsi),
			GeometryType:    f.GeometryType,
			Latitude:        formatNullCoord(f.Latitude),
			Longitude:       formatNullCoord(f.Longitude),
			GeojsonGeometry: f.GeoJSONGeometry,
			PropertiesJson:  nullStr(f.PropertiesJSON),
			RecordedAt:      toNullTime(f.RecordedAt),
			CreatedBy:       sql.NullInt64{Int64: userID, Valid: userID > 0},
		}); err != nil {
			return 0, fmt.Errorf("insert imported feature: %w", err)
		}
	}

	if userID > 0 {
		total := uint32(len(features))
		_, _ = qTx.InsertImportLog(ctx, db.InsertImportLogParams{
			UserID:      uint64(userID),
			ImportType:  "geojson",
			Filename:    filename,
			TotalRows:   total,
			SuccessRows: total,
			FailedRows:  0,
		})
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit geojson import: %w", err)
	}
	return len(features), nil
}

func toNullInt64(v *uint64) sql.NullInt64 {
	if v == nil || *v == 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func nullStr(v string) sql.NullString {
	return sql.NullString{String: v, Valid: v != ""}
}

func formatNullCoord(v *float64) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: fmt.Sprintf("%.7f", *v), Valid: true}
}

func toNullTime(v *time.Time) sql.NullTime {
	if v == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: v.UTC(), Valid: true}
}

func isDuplicateErr(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	for _, needle := range []string{"Duplicate entry", "1062"} {
		for i := 0; i+len(needle) <= len(s); i++ {
			if s[i:i+len(needle)] == needle {
				return true
			}
		}
	}
	return false
}
