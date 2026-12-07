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
	// ErrCategoryInUse indicates the category still contains sub-categories or layers.
	ErrCategoryInUse = errors.New("kategori masih memiliki sub-kategori atau indikator")
	// ErrDuplicateCategorySlug indicates duplicate category slug.
	ErrDuplicateCategorySlug = errors.New("slug kategori sudah digunakan")
	// ErrInvalidCategoryParent indicates an invalid or cyclic parent_id on a category.
	ErrInvalidCategoryParent = errors.New("kategori induk tidak valid atau membentuk siklus")
	// ErrFeatureNotFound indicates the requested map feature does not exist.
	ErrFeatureNotFound = errors.New("feature not found")
	// ErrDuplicateLayerSlug indicates duplicate layer slug.
	ErrDuplicateLayerSlug = errors.New("slug layer sudah digunakan")
)

// CategoryItem represents a hierarchical legend category.
type CategoryItem struct {
	ID          uint64  `json:"id"`
	ParentID    *uint64 `json:"parent_id"`
	Slug        string  `json:"slug"`
	Nama        string  `json:"nama"`
	IconKey     string  `json:"icon_key"`
	Description string  `json:"description"`
	SortOrder   int32   `json:"sort_order"`
}

// SaveCategoryInput holds validated fields to create or update a layer category.
type SaveCategoryInput struct {
	ParentID    *uint64
	Slug        string
	Nama        string
	IconKey     string
	Description string
	SortOrder   int32
}

// LayerItem represents a thematic map layer / spatial indicator configuration.
type LayerItem struct {
	ID                uint64          `json:"id"`
	CategoryID        uint64          `json:"category_id"`
	Slug              string          `json:"slug"`
	Nama              string          `json:"nama"`
	GeometryType      string          `json:"geometry_type"`
	ColorHex          string          `json:"color_hex"`
	IconKey           string          `json:"icon_key"`
	Description       string          `json:"description"`
	DefaultAttributes json.RawMessage `json:"default_attributes,omitempty"`
	DefaultVisible    bool            `json:"default_visible"`
	SortOrder         int32           `json:"sort_order"`
	IsActive          bool            `json:"is_active"`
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
	CategoryID            uint64
	Slug                  string
	Nama                  string
	GeometryType          string
	ColorHex              string
	IconKey               string
	Description           string
	DefaultAttributesJSON string
	DefaultVisible        bool
	SortOrder             int32
	IsActive              bool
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

// Repository defines database operations for map categories, layers, and features.
type Repository interface {
	ListCategories(ctx context.Context) ([]CategoryItem, error)
	CreateCategory(ctx context.Context, in SaveCategoryInput) (CategoryItem, error)
	UpdateCategory(ctx context.Context, id uint64, in SaveCategoryInput) (CategoryItem, error)
	DeleteCategory(ctx context.Context, id uint64) error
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

// ListCategories returns all hierarchical map layer categories sorted by sort_order.
func (s *MySQLStore) ListCategories(ctx context.Context) ([]CategoryItem, error) {
	rows, err := s.q.ListMapLayerCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	out := make([]CategoryItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapCategoryRow(r.ID, r.ParentID, r.Slug, r.Nama, r.IconKey, r.Description, r.SortOrder))
	}
	return out, nil
}

// CreateCategory inserts a new hierarchical map layer category.
func (s *MySQLStore) CreateCategory(ctx context.Context, in SaveCategoryInput) (CategoryItem, error) {
	if in.ParentID != nil && *in.ParentID > 0 {
		exists, err := s.q.MapLayerCategoryExists(ctx, *in.ParentID)
		if err != nil {
			return CategoryItem{}, fmt.Errorf("check parent category: %w", err)
		}
		if exists == 0 {
			return CategoryItem{}, ErrInvalidCategoryParent
		}
	}

	res, err := s.q.InsertMapLayerCategory(ctx, db.InsertMapLayerCategoryParams{
		ParentID:    toNullInt64(in.ParentID),
		Slug:        in.Slug,
		Nama:        in.Nama,
		IconKey:     nullStr(in.IconKey),
		Description: nullStr(in.Description),
		SortOrder:   in.SortOrder,
	})
	if err != nil {
		if isDuplicateErr(err) {
			return CategoryItem{}, ErrDuplicateCategorySlug
		}
		return CategoryItem{}, fmt.Errorf("insert category: %w", err)
	}
	id, _ := res.LastInsertId()
	r, err := s.q.GetMapLayerCategoryByID(ctx, uint64(id))
	if err != nil {
		return CategoryItem{}, fmt.Errorf("reload category: %w", err)
	}
	return mapCategoryRow(r.ID, r.ParentID, r.Slug, r.Nama, r.IconKey, r.Description, r.SortOrder), nil
}

// UpdateCategory updates an existing hierarchical map layer category while preventing parent cycles.
func (s *MySQLStore) UpdateCategory(ctx context.Context, id uint64, in SaveCategoryInput) (CategoryItem, error) {
	if _, err := s.q.GetMapLayerCategoryByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryItem{}, ErrCategoryNotFound
		}
		return CategoryItem{}, fmt.Errorf("lookup category: %w", err)
	}

	if in.ParentID != nil && *in.ParentID > 0 {
		if *in.ParentID == id {
			return CategoryItem{}, ErrInvalidCategoryParent
		}
		all, err := s.q.ListMapLayerCategories(ctx)
		if err != nil {
			return CategoryItem{}, fmt.Errorf("list categories for cycle check: %w", err)
		}
		parentMap := make(map[uint64]*uint64, len(all))
		for _, c := range all {
			if c.ParentID.Valid && c.ParentID.Int64 > 0 {
				v := uint64(c.ParentID.Int64)
				parentMap[c.ID] = &v
			}
		}
		if _, ok := parentMap[*in.ParentID]; !ok {
			exists := false
			for _, c := range all {
				if c.ID == *in.ParentID {
					exists = true
					break
				}
			}
			if !exists {
				return CategoryItem{}, ErrInvalidCategoryParent
			}
		}
		cur := in.ParentID
		for cur != nil && *cur > 0 {
			if *cur == id {
				return CategoryItem{}, ErrInvalidCategoryParent
			}
			cur = parentMap[*cur]
		}
	}

	if _, err := s.q.UpdateMapLayerCategory(ctx, db.UpdateMapLayerCategoryParams{
		ParentID:    toNullInt64(in.ParentID),
		Slug:        in.Slug,
		Nama:        in.Nama,
		IconKey:     nullStr(in.IconKey),
		Description: nullStr(in.Description),
		SortOrder:   in.SortOrder,
		ID:          id,
	}); err != nil {
		if isDuplicateErr(err) {
			return CategoryItem{}, ErrDuplicateCategorySlug
		}
		return CategoryItem{}, fmt.Errorf("update category: %w", err)
	}

	r, err := s.q.GetMapLayerCategoryByID(ctx, id)
	if err != nil {
		return CategoryItem{}, fmt.Errorf("reload category: %w", err)
	}
	return mapCategoryRow(r.ID, r.ParentID, r.Slug, r.Nama, r.IconKey, r.Description, r.SortOrder), nil
}

// DeleteCategory deletes a category only if it has no child categories and no layers.
func (s *MySQLStore) DeleteCategory(ctx context.Context, id uint64) error {
	if _, err := s.q.GetMapLayerCategoryByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCategoryNotFound
		}
		return fmt.Errorf("lookup category: %w", err)
	}

	children, err := s.q.CountChildMapLayerCategories(ctx, sql.NullInt64{Int64: int64(id), Valid: true})
	if err != nil {
		return fmt.Errorf("count child categories: %w", err)
	}
	if children > 0 {
		return ErrCategoryInUse
	}

	layersCount, err := s.q.CountMapLayersByCategoryID(ctx, id)
	if err != nil {
		return fmt.Errorf("count category layers: %w", err)
	}
	if layersCount > 0 {
		return ErrCategoryInUse
	}

	affected, err := s.q.DeleteMapLayerCategoryByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if affected == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

// ListAllLayers returns all layers regardless of is_active status.
func (s *MySQLStore) ListAllLayers(ctx context.Context) ([]LayerItem, error) {
	rows, err := s.q.ListMapLayers(ctx, db.ListMapLayersParams{ActiveFilter: -1})
	if err != nil {
		return nil, fmt.Errorf("list all layers: %w", err)
	}
	out := make([]LayerItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapLayerItem(r.ID, r.CategoryID, r.Slug, r.Nama, r.GeometryType, r.ColorHex, r.IconKey, r.Description, r.DefaultAttributesJson, r.DefaultVisible, r.SortOrder, r.IsActive))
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
		CategoryID:            in.CategoryID,
		Slug:                  in.Slug,
		Nama:                  in.Nama,
		GeometryType:          in.GeometryType,
		ColorHex:              in.ColorHex,
		IconKey:               sql.NullString{String: in.IconKey, Valid: in.IconKey != ""},
		Description:           nullStr(in.Description),
		DefaultAttributesJson: nullStr(in.DefaultAttributesJSON),
		DefaultVisible:        in.DefaultVisible,
		SortOrder:             in.SortOrder,
		IsActive:              in.IsActive,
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
	return mapLayerItem(r.ID, r.CategoryID, r.Slug, r.Nama, r.GeometryType, r.ColorHex, r.IconKey, r.Description, r.DefaultAttributesJson, r.DefaultVisible, r.SortOrder, r.IsActive), nil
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
		CategoryID:            in.CategoryID,
		Slug:                  in.Slug,
		Nama:                  in.Nama,
		GeometryType:          in.GeometryType,
		ColorHex:              in.ColorHex,
		IconKey:               sql.NullString{String: in.IconKey, Valid: in.IconKey != ""},
		Description:           nullStr(in.Description),
		DefaultAttributesJson: nullStr(in.DefaultAttributesJSON),
		DefaultVisible:        in.DefaultVisible,
		SortOrder:             in.SortOrder,
		IsActive:              in.IsActive,
		ID:                    id,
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
	return mapLayerItem(r.ID, r.CategoryID, r.Slug, r.Nama, r.GeometryType, r.ColorHex, r.IconKey, r.Description, r.DefaultAttributesJson, r.DefaultVisible, r.SortOrder, r.IsActive), nil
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

func mapCategoryRow(id uint64, parentID sql.NullInt64, slug, nama, iconKey, desc string, sortOrder int32) CategoryItem {
	var pPtr *uint64
	if parentID.Valid && parentID.Int64 > 0 {
		v := uint64(parentID.Int64)
		pPtr = &v
	}
	return CategoryItem{
		ID:          id,
		ParentID:    pPtr,
		Slug:        slug,
		Nama:        nama,
		IconKey:     iconKey,
		Description: desc,
		SortOrder:   sortOrder,
	}
}

func mapLayerItem(id, catID uint64, slug, nama, geomType, colorHex, iconKey, desc, attrsJSON string, defVis bool, sortOrder int32, isActive bool) LayerItem {
	var attrs json.RawMessage
	if attrsJSON != "" && json.Valid([]byte(attrsJSON)) {
		attrs = json.RawMessage(attrsJSON)
	}
	return LayerItem{
		ID:                id,
		CategoryID:        catID,
		Slug:              slug,
		Nama:              nama,
		GeometryType:      geomType,
		ColorHex:          colorHex,
		IconKey:           iconKey,
		Description:       desc,
		DefaultAttributes: attrs,
		DefaultVisible:    defVis,
		SortOrder:         sortOrder,
		IsActive:          isActive,
	}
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
