package evacuation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
)

var (
	// ErrSnapshotNotFound indicates the requested evacuation snapshot does not exist.
	ErrSnapshotNotFound = errors.New("snapshot evakuasi tidak ditemukan")
	// ErrGampongNotFound indicates the referenced gampong does not exist.
	ErrGampongNotFound = errors.New("gampong tidak ditemukan")
)

// SnapshotItem represents one saved flood evacuation location snapshot.
type SnapshotItem struct {
	ID             uint64          `json:"id"`
	GampongID      *uint64         `json:"gampong_id"`
	GampongNama    string          `json:"gampong_nama"`
	GampongSlug    string          `json:"gampong_slug"`
	NamaLokasi     string          `json:"nama_lokasi"`
	AsalLat        float64         `json:"asal_lat"`
	AsalLng        float64         `json:"asal_lng"`
	TujuanNama     string          `json:"tujuan_nama"`
	TujuanLat      float64         `json:"tujuan_lat"`
	TujuanLng      float64         `json:"tujuan_lng"`
	AhcHazardLevel string          `json:"ahc_hazard_level"`
	AhcParameters  json.RawMessage `json:"ahc_parameters,omitempty"`
	RouteGeoJSON   json.RawMessage `json:"route_geojson,omitempty"`
	KedalamanCm    *float64        `json:"kedalaman_cm"`
	PeriodeBulan   string          `json:"periode_bulan,omitempty"`
	Catatan        string          `json:"catatan,omitempty"`
	CreatedAt      string          `json:"created_at"`
	UpdatedAt      string          `json:"updated_at"`
}

// SaveSnapshotInput carries validated fields to create or update an evacuation snapshot.
type SaveSnapshotInput struct {
	GampongID      *uint64
	NamaLokasi     string
	AsalLat        float64
	AsalLng        float64
	TujuanNama     string
	TujuanLat      float64
	TujuanLng      float64
	AhcHazardLevel string
	AhcParameters  string
	RouteGeoJSON   string
	KedalamanCm    *float64
	PeriodeBulan   string
	Catatan        string
}

// Repository defines persistence operations for evacuation snapshots.
type Repository interface {
	List(ctx context.Context, gampongID int64, ahcLevel string) ([]SnapshotItem, error)
	Create(ctx context.Context, in SaveSnapshotInput, userID int64) (SnapshotItem, error)
	Update(ctx context.Context, id uint64, in SaveSnapshotInput) (SnapshotItem, error)
	Delete(ctx context.Context, id uint64) error
}

// MySQLStore implements Repository using sqlc.
type MySQLStore struct {
	q *db.Queries
}

// NewMySQLStore builds a MySQLStore for evacuation snapshots.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{q: db.New(conn)}
}

// List retrieves evacuation snapshots filtered by gampong or AHC hazard level.
func (s *MySQLStore) List(ctx context.Context, gampongID int64, ahcLevel string) ([]SnapshotItem, error) {
	rows, err := s.q.ListEvacuationSnapshots(ctx, db.ListEvacuationSnapshotsParams{
		GampongID:      gampongID,
		AhcHazardLevel: ahcLevel,
	})
	if err != nil {
		return nil, fmt.Errorf("list evacuation snapshots: %w", err)
	}
	out := make([]SnapshotItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapRow(r.ID, r.GampongID, r.GampongNama, r.GampongSlug, r.NamaLokasi, r.AsalLat, r.AsalLng, r.TujuanNama, r.TujuanLat, r.TujuanLng, r.AhcHazardLevel, r.AhcParametersJson, r.RouteGeojson, r.KedalamanCm, r.PeriodeBulan, r.Catatan, r.CreatedAt, r.UpdatedAt))
	}
	return out, nil
}

// Create stores a new evacuation snapshot.
func (s *MySQLStore) Create(ctx context.Context, in SaveSnapshotInput, userID int64) (SnapshotItem, error) {
	if in.GampongID != nil {
		cnt, err := s.q.GampongExistsByID(ctx, *in.GampongID)
		if err != nil {
			return SnapshotItem{}, fmt.Errorf("check gampong: %w", err)
		}
		if cnt == 0 {
			return SnapshotItem{}, ErrGampongNotFound
		}
	}

	res, err := s.q.InsertEvacuationSnapshot(ctx, db.InsertEvacuationSnapshotParams{
		GampongID:         toNullInt64(in.GampongID),
		NamaLokasi:        in.NamaLokasi,
		AsalLat:           fmt.Sprintf("%.7f", in.AsalLat),
		AsalLng:           fmt.Sprintf("%.7f", in.AsalLng),
		TujuanNama:        in.TujuanNama,
		TujuanLat:         fmt.Sprintf("%.7f", in.TujuanLat),
		TujuanLng:         fmt.Sprintf("%.7f", in.TujuanLng),
		AhcHazardLevel:    in.AhcHazardLevel,
		AhcParametersJson: nullStr(in.AhcParameters),
		RouteGeojson:      nullStr(in.RouteGeoJSON),
		KedalamanCm:       formatNullDecimal(in.KedalamanCm, 2),
		PeriodeBulan:      nullStr(in.PeriodeBulan),
		Catatan:           nullStr(in.Catatan),
		CreatedBy:         sql.NullInt64{Int64: userID, Valid: userID > 0},
	})
	if err != nil {
		return SnapshotItem{}, fmt.Errorf("insert evacuation snapshot: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.getByID(ctx, uint64(id))
}

// Update modifies an existing evacuation snapshot.
func (s *MySQLStore) Update(ctx context.Context, id uint64, in SaveSnapshotInput) (SnapshotItem, error) {
	if _, err := s.q.GetEvacuationSnapshotByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SnapshotItem{}, ErrSnapshotNotFound
		}
		return SnapshotItem{}, fmt.Errorf("lookup evacuation snapshot: %w", err)
	}
	if in.GampongID != nil {
		cnt, err := s.q.GampongExistsByID(ctx, *in.GampongID)
		if err != nil {
			return SnapshotItem{}, fmt.Errorf("check gampong: %w", err)
		}
		if cnt == 0 {
			return SnapshotItem{}, ErrGampongNotFound
		}
	}

	if _, err := s.q.UpdateEvacuationSnapshot(ctx, db.UpdateEvacuationSnapshotParams{
		GampongID:         toNullInt64(in.GampongID),
		NamaLokasi:        in.NamaLokasi,
		AsalLat:           fmt.Sprintf("%.7f", in.AsalLat),
		AsalLng:           fmt.Sprintf("%.7f", in.AsalLng),
		TujuanNama:        in.TujuanNama,
		TujuanLat:         fmt.Sprintf("%.7f", in.TujuanLat),
		TujuanLng:         fmt.Sprintf("%.7f", in.TujuanLng),
		AhcHazardLevel:    in.AhcHazardLevel,
		AhcParametersJson: nullStr(in.AhcParameters),
		RouteGeojson:      nullStr(in.RouteGeoJSON),
		KedalamanCm:       formatNullDecimal(in.KedalamanCm, 2),
		PeriodeBulan:      nullStr(in.PeriodeBulan),
		Catatan:           nullStr(in.Catatan),
		ID:                id,
	}); err != nil {
		return SnapshotItem{}, fmt.Errorf("update evacuation snapshot: %w", err)
	}
	return s.getByID(ctx, id)
}

// Delete removes an evacuation snapshot by ID.
func (s *MySQLStore) Delete(ctx context.Context, id uint64) error {
	affected, err := s.q.DeleteEvacuationSnapshotByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete evacuation snapshot: %w", err)
	}
	if affected == 0 {
		return ErrSnapshotNotFound
	}
	return nil
}

func (s *MySQLStore) getByID(ctx context.Context, id uint64) (SnapshotItem, error) {
	r, err := s.q.GetEvacuationSnapshotByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SnapshotItem{}, ErrSnapshotNotFound
		}
		return SnapshotItem{}, fmt.Errorf("get evacuation snapshot: %w", err)
	}
	return mapRow(r.ID, r.GampongID, r.GampongNama, r.GampongSlug, r.NamaLokasi, r.AsalLat, r.AsalLng, r.TujuanNama, r.TujuanLat, r.TujuanLng, r.AhcHazardLevel, r.AhcParametersJson, r.RouteGeojson, r.KedalamanCm, r.PeriodeBulan, r.Catatan, r.CreatedAt, r.UpdatedAt), nil
}

func mapRow(id uint64, gid sql.NullInt64, gnama, gslug, nama, alat, alng, tnama, tlat, tlng, ahc, ahcJSON, rgeo string, kedalaman sql.NullString, per, cat string, cAt, uAt time.Time) SnapshotItem {
	var gPtr *uint64
	if gid.Valid && gid.Int64 > 0 {
		v := uint64(gid.Int64)
		gPtr = &v
	}
	aLat, _ := strconv.ParseFloat(alat, 64)
	aLng, _ := strconv.ParseFloat(alng, 64)
	dLat, _ := strconv.ParseFloat(tlat, 64)
	dLng, _ := strconv.ParseFloat(tlng, 64)

	var ahcRaw, routeRaw json.RawMessage
	if ahcJSON != "" && json.Valid([]byte(ahcJSON)) {
		ahcRaw = json.RawMessage(ahcJSON)
	}
	if rgeo != "" && json.Valid([]byte(rgeo)) {
		routeRaw = json.RawMessage(rgeo)
	}

	var kedPtr *float64
	if kedalaman.Valid && kedalaman.String != "" {
		if f, err := strconv.ParseFloat(kedalaman.String, 64); err == nil {
			kedPtr = &f
		}
	}

	return SnapshotItem{
		ID:             id,
		GampongID:      gPtr,
		GampongNama:    gnama,
		GampongSlug:    gslug,
		NamaLokasi:     nama,
		AsalLat:        aLat,
		AsalLng:        aLng,
		TujuanNama:     tnama,
		TujuanLat:      dLat,
		TujuanLng:      dLng,
		AhcHazardLevel: ahc,
		AhcParameters:  ahcRaw,
		RouteGeoJSON:   routeRaw,
		KedalamanCm:    kedPtr,
		PeriodeBulan:   per,
		Catatan:        cat,
		CreatedAt:      cAt.UTC().Format(time.RFC3339),
		UpdatedAt:      uAt.UTC().Format(time.RFC3339),
	}
}

func toNullInt64(v *uint64) sql.NullInt64 {
	if v == nil || *v == 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func nullStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func formatNullDecimal(v *float64, prec int) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: fmt.Sprintf("%.*f", prec, *v), Valid: true}
}
