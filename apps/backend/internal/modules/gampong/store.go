package gampong

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
)

var (
	// ErrGampongNotFound indicates the requested gampong does not exist.
	ErrGampongNotFound = errors.New("gampong not found")
	// ErrKecamatanNotFound indicates the specified kecamatan_id does not exist.
	ErrKecamatanNotFound = errors.New("kecamatan not found")
	// ErrDuplicateGampong indicates duplicate kode_gampong or slug.
	ErrDuplicateGampong = errors.New("kode_gampong atau slug sudah digunakan")
	// ErrInvalidSDGCode indicates an unknown SDG goal code.
	ErrInvalidSDGCode = errors.New("kode SDG tidak dikenal")
)

// CenterPoint represents a lat/lng map coordinate.
type CenterPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// PeriodItem represents an available (tahun, bulan) reporting period.
type PeriodItem struct {
	Tahun uint16 `json:"tahun"`
	Bulan uint8  `json:"bulan"`
}

// KecamatanInfo describes a kecamatan summary.
type KecamatanInfo struct {
	ID            uint64 `json:"id"`
	KodeKecamatan string `json:"kode_kecamatan,omitempty"`
	Nama          string `json:"nama"`
}

// LayerSummary represents a map layer nested inside bootstrap categories.
type LayerSummary struct {
	ID                uint64          `json:"id"`
	CategoryID        uint64          `json:"category_id"`
	Slug              string          `json:"slug"`
	Nama              string          `json:"nama"`
	GeometryType      string          `json:"geometry_type"`
	ColorHex          string          `json:"color_hex"`
	IconKey           string          `json:"icon_key"`
	Description       string          `json:"description,omitempty"`
	DefaultAttributes json.RawMessage `json:"default_attributes,omitempty"`
	DefaultVisible    bool            `json:"default_visible"`
	SortOrder         int32           `json:"sort_order"`
}

// LayerCategoryGroup represents a hierarchical sidebar map layer group.
type LayerCategoryGroup struct {
	ID          uint64         `json:"id"`
	ParentID    *uint64        `json:"parent_id"`
	Slug        string         `json:"slug"`
	Nama        string         `json:"nama"`
	IconKey     string         `json:"icon_key,omitempty"`
	Description string         `json:"description,omitempty"`
	SortOrder   int32          `json:"sort_order"`
	Layers      []LayerSummary `json:"layers"`
}

// BootstrapData matches GET /api/v1/bootstrap in docs/backend/contract.md.
type BootstrapData struct {
	AvailableYears   []uint16             `json:"available_years"`
	DefaultYear      uint16               `json:"default_year"`
	AvailablePeriods []PeriodItem         `json:"available_periods"`
	DefaultPeriod    PeriodItem           `json:"default_period"`
	Kecamatan        []KecamatanInfo      `json:"kecamatan"`
	LayerCategories  []LayerCategoryGroup `json:"layer_categories"`
}

// ListFilter defines filters and paging for gampong listing.
type ListFilter struct {
	KecamatanID int64
	Kategori    string
	Status      string
	Search      string
	Page        int
	PerPage     int
}

// GampongSummary represents an item in GET /api/v1/gampong.
type GampongSummary struct {
	ID              uint64        `json:"id"`
	Slug            string        `json:"slug"`
	KodeGampong     string        `json:"kode_gampong"`
	Nama            string        `json:"nama"`
	Kategori        string        `json:"kategori"`
	Status          string        `json:"status"`
	IsEvacuationHub bool          `json:"is_evacuation_hub"`
	Kecamatan       KecamatanInfo `json:"kecamatan"`
	Center          *CenterPoint  `json:"center"`
	CoverMediaID    *uint64       `json:"cover_media_id"`
}

// GeoJSONFeatureCollection represents an RFC 7946 FeatureCollection.
type GeoJSONFeatureCollection struct {
	Type     string           `json:"type"`
	Features []GeoJSONFeature `json:"features"`
}

// GeoJSONFeature represents an RFC 7946 Feature.
type GeoJSONFeature struct {
	Type       string          `json:"type"`
	Properties map[string]any  `json:"properties"`
	Geometry   json.RawMessage `json:"geometry"`
}

// MediaItem represents a gallery image metadata entry.
type MediaItem struct {
	ID           uint64 `json:"id"`
	Title        string `json:"title"`
	Caption      string `json:"caption"`
	FileEndpoint string `json:"file_endpoint"`
	IsCover      bool   `json:"is_cover"`
}

// SDGParameterItem represents one manual SDG input parameter row.
type SDGParameterItem struct {
	ID          uint64   `json:"id"`
	ParamName   string   `json:"param_name"`
	ParamValue  float64  `json:"param_value"`
	TargetValue *float64 `json:"target_value,omitempty"`
	Unit        string   `json:"unit"`
	Notes       string   `json:"notes,omitempty"`
}

// SDGScoreItem represents a village SDG goal score and its manual parameters.
type SDGScoreItem struct {
	Code        string             `json:"code"`
	Title       string             `json:"title"`
	IconKey     string             `json:"icon_key"`
	ColorHex    string             `json:"color_hex"`
	Score       float64            `json:"score"`
	ScoreSource string             `json:"score_source"`
	Notes       string             `json:"notes,omitempty"`
	Parameters  []SDGParameterItem `json:"parameters"`
}

// StatisticsItem represents core demographic & coastal statistics for a period.
type StatisticsItem struct {
	LuasWilayahKm2      *float64 `json:"luas_wilayah_km2"`
	JumlahPenduduk      *int32   `json:"jumlah_penduduk"`
	KepalaKeluarga      *int32   `json:"kepala_keluarga"`
	GarisPantaiKm       *float64 `json:"garis_pantai_km"`
	EkosistemMangroveHa *float64 `json:"ekosistem_mangrove_ha"`
	SumberData          string   `json:"sumber_data"`
}

// IndicatorItem represents a key progress bar indicator.
type IndicatorItem struct {
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	ColorKey string  `json:"color_key"`
}

// GampongProfile represents full village detail returned by GET /api/v1/gampong/{slug}.
type GampongProfile struct {
	ID               uint64          `json:"id"`
	Slug             string          `json:"slug"`
	KodeGampong      string          `json:"kode_gampong"`
	Nama             string          `json:"nama"`
	Status           string          `json:"status"`
	IsEvacuationHub  bool            `json:"is_evacuation_hub"`
	Kecamatan        KecamatanInfo   `json:"kecamatan"`
	Kota             string          `json:"kota"`
	Kategori         string          `json:"kategori"`
	Deskripsi        string          `json:"deskripsi"`
	Center           *CenterPoint    `json:"center"`
	Tahun            uint16          `json:"tahun"`
	Bulan            uint8           `json:"bulan"`
	AvailablePeriods []PeriodItem    `json:"available_periods"`
	Gallery          []MediaItem     `json:"gallery"`
	SDGScores        []SDGScoreItem  `json:"sdg_scores"`
	Statistics       *StatisticsItem `json:"statistics"`
	KeyIndicators    []IndicatorItem `json:"key_indicators"`
}

// SaveGampongInput holds fields for creating or updating a gampong.
type SaveGampongInput struct {
	KecamatanID     uint64
	KodeGampong     string
	Slug            string
	Nama            string
	Kategori        string
	Deskripsi       string
	CenterLat       *float64
	CenterLng       *float64
	BoundaryGeoJSON string
	IsEvacuationHub bool
	Status          string
}

// SDGParameterInput represents one manual parameter row for an SDG goal.
type SDGParameterInput struct {
	ParamName   string   `json:"param_name"`
	ParamValue  float64  `json:"param_value"`
	TargetValue *float64 `json:"target_value"`
	Unit        string   `json:"unit"`
	Notes       string   `json:"notes"`
}

// SDGScoreInput represents one SDG goal score entry in a monthly/yearly batch update.
type SDGScoreInput struct {
	Code        string
	Score       float64
	ScoreSource string
	Notes       string
	Parameters  []SDGParameterInput
}

// IndicatorInput represents one indicator entry in a period replacement batch.
type IndicatorInput struct {
	Code     string
	Label    string
	Value    float64
	Unit     string
	ColorKey string
}

// Repository defines database operations for the gampong module.
type Repository interface {
	GetBootstrap(ctx context.Context) (BootstrapData, error)
	ListGampong(ctx context.Context, f ListFilter) ([]GampongSummary, int, error)
	ListBoundaries(ctx context.Context, kecamatanID int64, status string) (GeoJSONFeatureCollection, error)
	GetProfileBySlug(ctx context.Context, slug string, statusFilter string, tahun *uint16, bulan *uint8) (GampongProfile, error)
	CreateGampong(ctx context.Context, in SaveGampongInput) (GampongProfile, error)
	UpdateGampong(ctx context.Context, id uint64, in SaveGampongInput) (GampongProfile, error)
	DeleteGampong(ctx context.Context, id uint64) error
	UpsertStatistics(ctx context.Context, gampongID uint64, tahun uint16, bulan uint8, stats StatisticsItem, userID int64) error
	UpsertSDGScores(ctx context.Context, gampongID uint64, tahun uint16, bulan uint8, scores []SDGScoreInput, userID int64) error
	ReplaceIndicators(ctx context.Context, gampongID uint64, tahun uint16, bulan uint8, items []IndicatorInput, userID int64) error
}

// ComputeSDGScoreFromParameters calculates a 0..100 score from manual parameter rows that define a positive target_value.
func ComputeSDGScoreFromParameters(params []SDGParameterInput) (float64, bool) {
	var sum float64
	var count int
	for _, p := range params {
		if p.TargetValue != nil && *p.TargetValue > 0 {
			pct := (p.ParamValue / *p.TargetValue) * 100.0
			if pct < 0 {
				pct = 0
			} else if pct > 100 {
				pct = 100
			}
			sum += pct
			count++
		}
	}
	if count == 0 {
		return 0, false
	}
	avg := math.Round((sum/float64(count))*100) / 100
	return avg, true
}

// MySQLStore implements Repository using sqlc queries.
type MySQLStore struct {
	conn *sql.DB
	q    *db.Queries
}

// NewMySQLStore constructs a MySQL-backed gampong store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{
		conn: conn,
		q:    db.New(conn),
	}
}

// GetBootstrap returns available periods/years, kecamatan list, and nested map layer categories.
func (s *MySQLStore) GetBootstrap(ctx context.Context) (BootstrapData, error) {
	years, err := s.q.ListAvailableYears(ctx)
	if err != nil {
		return BootstrapData{}, fmt.Errorf("list available years: %w", err)
	}
	now := time.Now().UTC()
	defaultYear := uint16(now.Year())
	if len(years) > 0 {
		defaultYear = years[0]
	} else {
		years = []uint16{defaultYear}
	}

	periodRows, err := s.q.ListAvailablePeriods(ctx)
	if err != nil {
		return BootstrapData{}, fmt.Errorf("list available periods: %w", err)
	}
	periods := make([]PeriodItem, 0, len(periodRows))
	for _, p := range periodRows {
		periods = append(periods, PeriodItem{Tahun: p.Tahun, Bulan: p.Bulan})
	}
	defaultPeriod := PeriodItem{Tahun: defaultYear, Bulan: uint8(now.Month())}
	if len(periods) > 0 {
		defaultPeriod = periods[0]
	} else {
		periods = []PeriodItem{defaultPeriod}
	}

	kecRows, err := s.q.ListKecamatan(ctx)
	if err != nil {
		return BootstrapData{}, fmt.Errorf("list kecamatan: %w", err)
	}
	kecamatan := make([]KecamatanInfo, 0, len(kecRows))
	for _, k := range kecRows {
		kecamatan = append(kecamatan, KecamatanInfo{
			ID:            k.ID,
			KodeKecamatan: k.KodeKecamatan,
			Nama:          k.Nama,
		})
	}

	catRows, err := s.q.ListMapLayerCategories(ctx)
	if err != nil {
		return BootstrapData{}, fmt.Errorf("list layer categories: %w", err)
	}
	layerRows, err := s.q.ListMapLayers(ctx, db.ListMapLayersParams{ActiveFilter: 1})
	if err != nil {
		return BootstrapData{}, fmt.Errorf("list active layers: %w", err)
	}

	layersByCat := make(map[uint64][]LayerSummary)
	for _, l := range layerRows {
		var attrs json.RawMessage
		if l.DefaultAttributesJson != "" && json.Valid([]byte(l.DefaultAttributesJson)) {
			attrs = json.RawMessage(l.DefaultAttributesJson)
		}
		layersByCat[l.CategoryID] = append(layersByCat[l.CategoryID], LayerSummary{
			ID:                l.ID,
			CategoryID:        l.CategoryID,
			Slug:              l.Slug,
			Nama:              l.Nama,
			GeometryType:      l.GeometryType,
			ColorHex:          l.ColorHex,
			IconKey:           l.IconKey,
			Description:       l.Description,
			DefaultAttributes: attrs,
			DefaultVisible:    l.DefaultVisible,
			SortOrder:         l.SortOrder,
		})
	}

	categories := make([]LayerCategoryGroup, 0, len(catRows))
	for _, c := range catRows {
		ls := layersByCat[c.ID]
		if ls == nil {
			ls = []LayerSummary{}
		}
		var parentID *uint64
		if c.ParentID.Valid && c.ParentID.Int64 > 0 {
			v := uint64(c.ParentID.Int64)
			parentID = &v
		}
		categories = append(categories, LayerCategoryGroup{
			ID:          c.ID,
			ParentID:    parentID,
			Slug:        c.Slug,
			Nama:        c.Nama,
			IconKey:     c.IconKey,
			Description: c.Description,
			SortOrder:   c.SortOrder,
			Layers:      ls,
		})
	}

	return BootstrapData{
		AvailableYears:   years,
		DefaultYear:      defaultYear,
		AvailablePeriods: periods,
		DefaultPeriod:    defaultPeriod,
		Kecamatan:        kecamatan,
		LayerCategories:  categories,
	}, nil
}

// ListGampong returns filtered, paginated gampong summaries.
func (s *MySQLStore) ListGampong(ctx context.Context, f ListFilter) ([]GampongSummary, int, error) {
	like := ""
	if f.Search != "" {
		like = "%" + f.Search + "%"
	}
	kategoriParam := sql.NullString{String: f.Kategori, Valid: true}

	total, err := s.q.CountFilteredGampong(ctx, db.CountFilteredGampongParams{
		KecamatanID: f.KecamatanID,
		Kategori:    kategoriParam,
		Status:      f.Status,
		Search:      f.Search,
		SearchLike:  like,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count gampong: %w", err)
	}

	rows, err := s.q.ListFilteredGampong(ctx, db.ListFilteredGampongParams{
		KecamatanID: f.KecamatanID,
		Kategori:    kategoriParam,
		Status:      f.Status,
		Search:      f.Search,
		SearchLike:  like,
		Limit:       int32(f.PerPage),
		Offset:      int32((f.Page - 1) * f.PerPage),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list gampong: %w", err)
	}

	out := make([]GampongSummary, 0, len(rows))
	for _, r := range rows {
		var coverID *uint64
		if r.CoverMediaID > 0 {
			v := uint64(r.CoverMediaID)
			coverID = &v
		}
		out = append(out, GampongSummary{
			ID:              r.ID,
			Slug:            r.Slug,
			KodeGampong:     r.KodeGampong,
			Nama:            r.Nama,
			Kategori:        r.Kategori,
			Status:          r.Status,
			IsEvacuationHub: r.IsEvacuationHub,
			Kecamatan: KecamatanInfo{
				ID:   r.KecamatanID,
				Nama: r.KecamatanNama,
			},
			Center:       parseCenter(r.CenterLat, r.CenterLng),
			CoverMediaID: coverID,
		})
	}
	return out, int(total), nil
}

// ListBoundaries builds an RFC 7946 FeatureCollection of gampong boundaries.
func (s *MySQLStore) ListBoundaries(ctx context.Context, kecamatanID int64, status string) (GeoJSONFeatureCollection, error) {
	rows, err := s.q.ListGampongBoundaries(ctx, db.ListGampongBoundariesParams{
		KecamatanID: kecamatanID,
		Status:      status,
	})
	if err != nil {
		return GeoJSONFeatureCollection{}, fmt.Errorf("list boundaries: %w", err)
	}

	features := make([]GeoJSONFeature, 0, len(rows))
	for _, r := range rows {
		if !r.BoundaryGeojson.Valid || !json.Valid([]byte(r.BoundaryGeojson.String)) {
			continue
		}
		props := map[string]any{
			"id":                r.ID,
			"slug":              r.Slug,
			"kode_gampong":      r.KodeGampong,
			"nama":              r.Nama,
			"kecamatan_nama":    r.KecamatanNama,
			"kategori":          r.Kategori,
			"is_evacuation_hub": r.IsEvacuationHub,
		}
		if center := parseCenter(r.CenterLat, r.CenterLng); center != nil {
			props["center_lat"] = center.Lat
			props["center_lng"] = center.Lng
		}
		features = append(features, GeoJSONFeature{
			Type:       "Feature",
			Properties: props,
			Geometry:   json.RawMessage(r.BoundaryGeojson.String),
		})
	}

	return GeoJSONFeatureCollection{
		Type:     "FeatureCollection",
		Features: features,
	}, nil
}

// GetProfileBySlug returns the full profile of a gampong for a target period (or latest available).
func (s *MySQLStore) GetProfileBySlug(ctx context.Context, slug string, statusFilter string, tahun *uint16, bulan *uint8) (GampongProfile, error) {
	row, err := s.q.GetGampongBySlug(ctx, db.GetGampongBySlugParams{
		Slug:   slug,
		Status: statusFilter,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GampongProfile{}, ErrGampongNotFound
		}
		return GampongProfile{}, fmt.Errorf("get gampong by slug: %w", err)
	}
	return s.hydrateProfile(ctx, row, tahun, bulan)
}

func (s *MySQLStore) hydrateProfile(ctx context.Context, row db.GetGampongBySlugRow, tahun *uint16, bulan *uint8) (GampongProfile, error) {
	periodRows, err := s.q.ListGampongAvailablePeriods(ctx, db.ListGampongAvailablePeriodsParams{GampongID: row.ID})
	if err != nil {
		return GampongProfile{}, fmt.Errorf("list gampong periods: %w", err)
	}
	availPeriods := make([]PeriodItem, 0, len(periodRows))
	for _, p := range periodRows {
		availPeriods = append(availPeriods, PeriodItem{Tahun: p.Tahun, Bulan: p.Bulan})
	}

	targetYear := uint16(time.Now().UTC().Year())
	targetMonth := uint8(0)
	if tahun != nil && *tahun > 0 {
		targetYear = *tahun
		if bulan != nil {
			targetMonth = *bulan
		} else {
			for _, p := range availPeriods {
				if p.Tahun == targetYear {
					targetMonth = p.Bulan
					break
				}
			}
		}
	} else if len(availPeriods) > 0 {
		targetYear = availPeriods[0].Tahun
		targetMonth = availPeriods[0].Bulan
	} else {
		latest, err := s.q.GetLatestGampongPeriod(ctx, db.GetLatestGampongPeriodParams{GampongID: row.ID})
		if err == nil && latest.Tahun > 0 {
			targetYear = latest.Tahun
			targetMonth = latest.Bulan
		}
	}
	if bulan != nil {
		targetMonth = *bulan
	}

	mediaRows, err := s.q.ListGampongMedia(ctx, row.ID)
	if err != nil {
		return GampongProfile{}, fmt.Errorf("list media: %w", err)
	}
	gallery := make([]MediaItem, 0, len(mediaRows))
	for _, m := range mediaRows {
		gallery = append(gallery, MediaItem{
			ID:           m.ID,
			Title:        m.Title,
			Caption:      m.Caption,
			FileEndpoint: fmt.Sprintf("/api/v1/media/%d/file", m.ID),
			IsCover:      m.IsCover,
		})
	}

	paramRows, err := s.q.ListGampongSDGParametersByPeriod(ctx, db.ListGampongSDGParametersByPeriodParams{
		GampongID: row.ID,
		Tahun:     targetYear,
		Bulan:     targetMonth,
	})
	if err != nil {
		return GampongProfile{}, fmt.Errorf("list sdg parameters: %w", err)
	}
	paramsByGoal := make(map[string][]SDGParameterItem)
	for _, pr := range paramRows {
		pv, _ := strconv.ParseFloat(pr.ParamValue, 64)
		paramsByGoal[pr.SdgCode] = append(paramsByGoal[pr.SdgCode], SDGParameterItem{
			ID:          pr.ID,
			ParamName:   pr.ParamName,
			ParamValue:  pv,
			TargetValue: parseNullDecimal(pr.TargetValue),
			Unit:        pr.Unit,
			Notes:       pr.Notes,
		})
	}

	sdgRows, err := s.q.ListGampongSDGScoresByPeriod(ctx, db.ListGampongSDGScoresByPeriodParams{
		GampongID: row.ID,
		Tahun:     targetYear,
		Bulan:     targetMonth,
	})
	if err != nil {
		return GampongProfile{}, fmt.Errorf("list sdg scores: %w", err)
	}
	sdgs := make([]SDGScoreItem, 0, len(sdgRows))
	for _, sc := range sdgRows {
		val, _ := strconv.ParseFloat(sc.Score, 64)
		pList := paramsByGoal[sc.Code]
		if pList == nil {
			pList = []SDGParameterItem{}
		}
		sdgs = append(sdgs, SDGScoreItem{
			Code:        sc.Code,
			Title:       sc.Title,
			IconKey:     sc.IconKey,
			ColorHex:    sc.ColorHex,
			Score:       val,
			ScoreSource: sc.ScoreSource,
			Notes:       sc.Notes,
			Parameters:  pList,
		})
	}

	var statsPtr *StatisticsItem
	statRow, err := s.q.GetGampongStatisticsByPeriod(ctx, db.GetGampongStatisticsByPeriodParams{
		GampongID: row.ID,
		Tahun:     targetYear,
		Bulan:     targetMonth,
	})
	if err == nil {
		statsPtr = &StatisticsItem{
			LuasWilayahKm2:      parseNullDecimal(statRow.LuasWilayahKm2),
			JumlahPenduduk:      parseNullInt32(statRow.JumlahPenduduk),
			KepalaKeluarga:      parseNullInt32(statRow.KepalaKeluarga),
			GarisPantaiKm:       parseNullDecimal(statRow.GarisPantaiKm),
			EkosistemMangroveHa: parseNullDecimal(statRow.EkosistemMangroveHa),
			SumberData:          statRow.SumberData,
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return GampongProfile{}, fmt.Errorf("get statistics: %w", err)
	}

	indRows, err := s.q.ListGampongIndicatorsByPeriod(ctx, db.ListGampongIndicatorsByPeriodParams{
		GampongID: row.ID,
		Tahun:     targetYear,
		Bulan:     targetMonth,
	})
	if err != nil {
		return GampongProfile{}, fmt.Errorf("list indicators: %w", err)
	}
	indicators := make([]IndicatorItem, 0, len(indRows))
	for _, ind := range indRows {
		val, _ := strconv.ParseFloat(ind.ValueNumeric, 64)
		indicators = append(indicators, IndicatorItem{
			Code:     ind.Code,
			Label:    ind.Label,
			Value:    val,
			Unit:     ind.Unit,
			ColorKey: ind.ColorKey,
		})
	}

	return GampongProfile{
		ID:              row.ID,
		Slug:            row.Slug,
		KodeGampong:     row.KodeGampong,
		Nama:            row.Nama,
		Status:          row.Status,
		IsEvacuationHub: row.IsEvacuationHub,
		Kecamatan: KecamatanInfo{
			ID:   row.KecamatanID,
			Nama: row.KecamatanNama,
		},
		Kota:             "Kota Langsa, Aceh",
		Kategori:         row.Kategori,
		Deskripsi:        row.Deskripsi,
		Center:           parseCenter(row.CenterLat, row.CenterLng),
		Tahun:            targetYear,
		Bulan:            targetMonth,
		AvailablePeriods: availPeriods,
		Gallery:          gallery,
		SDGScores:        sdgs,
		Statistics:       statsPtr,
		KeyIndicators:    indicators,
	}, nil
}

// CreateGampong inserts a new gampong record.
func (s *MySQLStore) CreateGampong(ctx context.Context, in SaveGampongInput) (GampongProfile, error) {
	exists, err := s.q.KecamatanExistsByID(ctx, in.KecamatanID)
	if err != nil {
		return GampongProfile{}, fmt.Errorf("check kecamatan: %w", err)
	}
	if exists == 0 {
		return GampongProfile{}, ErrKecamatanNotFound
	}

	res, err := s.q.InsertGampong(ctx, db.InsertGampongParams{
		KecamatanID:     in.KecamatanID,
		KodeGampong:     in.KodeGampong,
		Slug:            in.Slug,
		Nama:            in.Nama,
		Kategori:        nullStr(in.Kategori),
		Deskripsi:       nullStr(in.Deskripsi),
		CenterLat:       formatNullFloat(in.CenterLat),
		CenterLng:       formatNullFloat(in.CenterLng),
		BoundaryGeojson: nullStr(in.BoundaryGeoJSON),
		IsEvacuationHub: in.IsEvacuationHub,
		Status:          in.Status,
	})
	if err != nil {
		if isDuplicateErr(err) {
			return GampongProfile{}, ErrDuplicateGampong
		}
		return GampongProfile{}, fmt.Errorf("insert gampong: %w", err)
	}
	_, _ = res.LastInsertId()
	return s.GetProfileBySlug(ctx, in.Slug, "", nil, nil)
}

// UpdateGampong updates an existing gampong record.
func (s *MySQLStore) UpdateGampong(ctx context.Context, id uint64, in SaveGampongInput) (GampongProfile, error) {
	if _, err := s.q.GetGampongByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GampongProfile{}, ErrGampongNotFound
		}
		return GampongProfile{}, fmt.Errorf("lookup gampong: %w", err)
	}

	exists, err := s.q.KecamatanExistsByID(ctx, in.KecamatanID)
	if err != nil {
		return GampongProfile{}, fmt.Errorf("check kecamatan: %w", err)
	}
	if exists == 0 {
		return GampongProfile{}, ErrKecamatanNotFound
	}

	if _, err := s.q.UpdateGampong(ctx, db.UpdateGampongParams{
		KecamatanID:     in.KecamatanID,
		KodeGampong:     in.KodeGampong,
		Slug:            in.Slug,
		Nama:            in.Nama,
		Kategori:        nullStr(in.Kategori),
		Deskripsi:       nullStr(in.Deskripsi),
		CenterLat:       formatNullFloat(in.CenterLat),
		CenterLng:       formatNullFloat(in.CenterLng),
		BoundaryGeojson: nullStr(in.BoundaryGeoJSON),
		IsEvacuationHub: in.IsEvacuationHub,
		Status:          in.Status,
		ID:              id,
	}); err != nil {
		if isDuplicateErr(err) {
			return GampongProfile{}, ErrDuplicateGampong
		}
		return GampongProfile{}, fmt.Errorf("update gampong: %w", err)
	}
	return s.GetProfileBySlug(ctx, in.Slug, "", nil, nil)
}

// DeleteGampong deletes a gampong by ID.
func (s *MySQLStore) DeleteGampong(ctx context.Context, id uint64) error {
	affected, err := s.q.DeleteGampongByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete gampong: %w", err)
	}
	if affected == 0 {
		return ErrGampongNotFound
	}
	return nil
}

// UpsertStatistics inserts or updates monthly/yearly statistics for a gampong.
func (s *MySQLStore) UpsertStatistics(ctx context.Context, gampongID uint64, tahun uint16, bulan uint8, stats StatisticsItem, userID int64) error {
	exists, err := s.q.GampongExistsByID(ctx, gampongID)
	if err != nil {
		return fmt.Errorf("check gampong: %w", err)
	}
	if exists == 0 {
		return ErrGampongNotFound
	}

	return s.q.UpsertGampongStatistics(ctx, db.UpsertGampongStatisticsParams{
		GampongID:           gampongID,
		Tahun:               tahun,
		Bulan:               bulan,
		LuasWilayahKm2:      formatNullDecimal(stats.LuasWilayahKm2, 2),
		JumlahPenduduk:      toNullInt32(stats.JumlahPenduduk),
		KepalaKeluarga:      toNullInt32(stats.KepalaKeluarga),
		GarisPantaiKm:       formatNullDecimal(stats.GarisPantaiKm, 2),
		EkosistemMangroveHa: formatNullDecimal(stats.EkosistemMangroveHa, 2),
		SumberData:          nullStr(stats.SumberData),
		UpdatedBy:           sql.NullInt64{Int64: userID, Valid: userID > 0},
	})
}

// UpsertSDGScores upserts monthly/yearly SDG scores and manual parameters atomically.
func (s *MySQLStore) UpsertSDGScores(ctx context.Context, gampongID uint64, tahun uint16, bulan uint8, scores []SDGScoreInput, userID int64) error {
	exists, err := s.q.GampongExistsByID(ctx, gampongID)
	if err != nil {
		return fmt.Errorf("check gampong: %w", err)
	}
	if exists == 0 {
		return ErrGampongNotFound
	}

	goals, err := s.q.ListSDGGoals(ctx)
	if err != nil {
		return fmt.Errorf("list sdg goals: %w", err)
	}
	goalByCode := make(map[string]uint64, len(goals))
	for _, g := range goals {
		goalByCode[g.Code] = g.ID
	}

	for _, sc := range scores {
		if _, ok := goalByCode[sc.Code]; !ok {
			return fmt.Errorf("%w: %s", ErrInvalidSDGCode, sc.Code)
		}
	}

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sdg tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	userNull := sql.NullInt64{Int64: userID, Valid: userID > 0}
	for _, sc := range scores {
		goalID := goalByCode[sc.Code]
		scoreVal := sc.Score
		src := sc.ScoreSource
		if src == "" {
			src = "manual"
		}
		if src == "calculated" {
			if calc, ok := ComputeSDGScoreFromParameters(sc.Parameters); ok {
				scoreVal = calc
			} else {
				src = "manual"
			}
		}

		if err := qTx.UpsertGampongSDGScore(ctx, db.UpsertGampongSDGScoreParams{
			GampongID:   gampongID,
			SdgGoalID:   goalID,
			Tahun:       tahun,
			Bulan:       bulan,
			Score:       fmt.Sprintf("%.2f", scoreVal),
			ScoreSource: src,
			Notes:       nullStr(sc.Notes),
			UpdatedBy:   userNull,
		}); err != nil {
			return fmt.Errorf("upsert sdg score %s: %w", sc.Code, err)
		}

		if err := qTx.DeleteGampongSDGParametersByGoalPeriod(ctx, db.DeleteGampongSDGParametersByGoalPeriodParams{
			GampongID: gampongID,
			SdgGoalID: goalID,
			Tahun:     tahun,
			Bulan:     bulan,
		}); err != nil {
			return fmt.Errorf("clear sdg params %s: %w", sc.Code, err)
		}

		for idx, p := range sc.Parameters {
			if err := qTx.InsertGampongSDGParameter(ctx, db.InsertGampongSDGParameterParams{
				GampongID:   gampongID,
				SdgGoalID:   goalID,
				Tahun:       tahun,
				Bulan:       bulan,
				ParamName:   p.ParamName,
				ParamValue:  fmt.Sprintf("%.2f", p.ParamValue),
				TargetValue: formatNullDecimal(p.TargetValue, 2),
				Unit:        p.Unit,
				Notes:       nullStr(p.Notes),
				SortOrder:   int32(idx + 1),
				UpdatedBy:   userNull,
			}); err != nil {
				return fmt.Errorf("insert sdg param %s: %w", sc.Code, err)
			}
		}
	}

	return tx.Commit()
}

// ReplaceIndicators replaces all key indicators for a gampong and period atomically.
func (s *MySQLStore) ReplaceIndicators(ctx context.Context, gampongID uint64, tahun uint16, bulan uint8, items []IndicatorInput, userID int64) error {
	exists, err := s.q.GampongExistsByID(ctx, gampongID)
	if err != nil {
		return fmt.Errorf("check gampong: %w", err)
	}
	if exists == 0 {
		return ErrGampongNotFound
	}

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin indicators tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	if err := qTx.DeleteGampongIndicatorsByPeriod(ctx, db.DeleteGampongIndicatorsByPeriodParams{
		GampongID: gampongID,
		Tahun:     tahun,
		Bulan:     bulan,
	}); err != nil {
		return fmt.Errorf("clear indicators: %w", err)
	}

	for idx, it := range items {
		unit := it.Unit
		if unit == "" {
			unit = "%"
		}
		color := it.ColorKey
		if color == "" {
			color = "blue"
		}
		if err := qTx.InsertGampongIndicator(ctx, db.InsertGampongIndicatorParams{
			GampongID:    gampongID,
			Tahun:        tahun,
			Bulan:        bulan,
			Code:         it.Code,
			Label:        it.Label,
			ValueNumeric: fmt.Sprintf("%.2f", it.Value),
			Unit:         unit,
			ColorKey:     color,
			SortOrder:    int32(idx + 1),
			UpdatedBy:    sql.NullInt64{Int64: userID, Valid: userID > 0},
		}); err != nil {
			return fmt.Errorf("insert indicator %s: %w", it.Code, err)
		}
	}

	return tx.Commit()
}

func parseCenter(lat, lng sql.NullString) *CenterPoint {
	if !lat.Valid || !lng.Valid || lat.String == "" || lng.String == "" {
		return nil
	}
	latF, err1 := strconv.ParseFloat(lat.String, 64)
	lngF, err2 := strconv.ParseFloat(lng.String, 64)
	if err1 != nil || err2 != nil {
		return nil
	}
	return &CenterPoint{Lat: latF, Lng: lngF}
}

func parseNullDecimal(s sql.NullString) *float64 {
	if !s.Valid || s.String == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s.String, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseNullInt32(n sql.NullInt32) *int32 {
	if !n.Valid {
		return nil
	}
	v := n.Int32
	return &v
}

func nullStr(v string) sql.NullString {
	return sql.NullString{String: v, Valid: v != ""}
}

func formatNullFloat(v *float64) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: fmt.Sprintf("%.7f", *v), Valid: true}
}

func formatNullDecimal(v *float64, prec int) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: fmt.Sprintf("%.*f", prec, *v), Valid: true}
}

func toNullInt32(v *int32) sql.NullInt32 {
	if v == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *v, Valid: true}
}

func isDuplicateErr(err error) bool {
	return err != nil && (contains(err.Error(), "Duplicate entry") || contains(err.Error(), "1062"))
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
