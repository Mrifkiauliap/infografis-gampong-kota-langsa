package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
)

var (
	// ErrPlanNotFound indicates the requested infrastructure plan does not exist.
	ErrPlanNotFound = errors.New("rencana infrastruktur tidak ditemukan")
	// ErrGampongNotFound indicates the referenced gampong does not exist.
	ErrGampongNotFound = errors.New("gampong tidak ditemukan")
)

// PlanItem represents one future infrastructure plan record.
type PlanItem struct {
	ID            uint64   `json:"id"`
	GampongID     uint64   `json:"gampong_id"`
	GampongNama   string   `json:"gampong_nama"`
	GampongSlug   string   `json:"gampong_slug"`
	NamaRencana   string   `json:"nama_rencana"`
	Kategori      string   `json:"kategori"`
	StatusRencana string   `json:"status_rencana"`
	TahunTarget   *uint16  `json:"tahun_target"`
	BulanTarget   *uint8   `json:"bulan_target"`
	EstimasiBiaya *float64 `json:"estimasi_biaya"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Deskripsi     string   `json:"deskripsi,omitempty"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

// SavePlanInput holds validated fields for creating or updating an infrastructure plan.
type SavePlanInput struct {
	GampongID     uint64
	NamaRencana   string
	Kategori      string
	StatusRencana string
	TahunTarget   *uint16
	BulanTarget   *uint8
	EstimasiBiaya *float64
	Latitude      *float64
	Longitude     *float64
	Deskripsi     string
}

// Repository defines storage operations for future infrastructure plans.
type Repository interface {
	List(ctx context.Context, gampongID int64, status string) ([]PlanItem, error)
	Create(ctx context.Context, in SavePlanInput, userID int64) (PlanItem, error)
	Update(ctx context.Context, id uint64, in SavePlanInput) (PlanItem, error)
	Delete(ctx context.Context, id uint64) error
}

// MySQLStore implements Repository using sqlc.
type MySQLStore struct {
	q *db.Queries
}

// NewMySQLStore constructs an infrastructure plan store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{q: db.New(conn)}
}

// List returns infrastructure plans optionally filtered by gampong_id or status_rencana.
func (s *MySQLStore) List(ctx context.Context, gampongID int64, status string) ([]PlanItem, error) {
	rows, err := s.q.ListInfrastructurePlans(ctx, db.ListInfrastructurePlansParams{
		GampongID:     gampongID,
		StatusRencana: status,
	})
	if err != nil {
		return nil, fmt.Errorf("list infrastructure plans: %w", err)
	}
	out := make([]PlanItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapRow(r.ID, r.GampongID, r.GampongNama, r.GampongSlug, r.NamaRencana, r.Kategori, r.StatusRencana, r.TahunTarget, r.BulanTarget, r.EstimasiBiaya, r.Latitude, r.Longitude, r.Deskripsi, r.CreatedAt, r.UpdatedAt))
	}
	return out, nil
}

// Create inserts a new future infrastructure plan.
func (s *MySQLStore) Create(ctx context.Context, in SavePlanInput, userID int64) (PlanItem, error) {
	cnt, err := s.q.GampongExistsByID(ctx, in.GampongID)
	if err != nil {
		return PlanItem{}, fmt.Errorf("check gampong: %w", err)
	}
	if cnt == 0 {
		return PlanItem{}, ErrGampongNotFound
	}

	res, err := s.q.InsertInfrastructurePlan(ctx, db.InsertInfrastructurePlanParams{
		GampongID:     in.GampongID,
		NamaRencana:   in.NamaRencana,
		Kategori:      in.Kategori,
		StatusRencana: in.StatusRencana,
		TahunTarget:   toNullUint16(in.TahunTarget),
		BulanTarget:   toNullUint8(in.BulanTarget),
		EstimasiBiaya: formatNullDecimal(in.EstimasiBiaya, 2),
		Latitude:      formatNullDecimal(in.Latitude, 7),
		Longitude:     formatNullDecimal(in.Longitude, 7),
		Deskripsi:     nullStr(in.Deskripsi),
		CreatedBy:     sql.NullInt64{Int64: userID, Valid: userID > 0},
	})
	if err != nil {
		return PlanItem{}, fmt.Errorf("insert infrastructure plan: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.getByID(ctx, uint64(id))
}

// Update modifies an existing future infrastructure plan.
func (s *MySQLStore) Update(ctx context.Context, id uint64, in SavePlanInput) (PlanItem, error) {
	if _, err := s.q.GetInfrastructurePlanByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PlanItem{}, ErrPlanNotFound
		}
		return PlanItem{}, fmt.Errorf("lookup infrastructure plan: %w", err)
	}
	cnt, err := s.q.GampongExistsByID(ctx, in.GampongID)
	if err != nil {
		return PlanItem{}, fmt.Errorf("check gampong: %w", err)
	}
	if cnt == 0 {
		return PlanItem{}, ErrGampongNotFound
	}

	if _, err := s.q.UpdateInfrastructurePlan(ctx, db.UpdateInfrastructurePlanParams{
		GampongID:     in.GampongID,
		NamaRencana:   in.NamaRencana,
		Kategori:      in.Kategori,
		StatusRencana: in.StatusRencana,
		TahunTarget:   toNullUint16(in.TahunTarget),
		BulanTarget:   toNullUint8(in.BulanTarget),
		EstimasiBiaya: formatNullDecimal(in.EstimasiBiaya, 2),
		Latitude:      formatNullDecimal(in.Latitude, 7),
		Longitude:     formatNullDecimal(in.Longitude, 7),
		Deskripsi:     nullStr(in.Deskripsi),
		ID:            id,
	}); err != nil {
		return PlanItem{}, fmt.Errorf("update infrastructure plan: %w", err)
	}
	return s.getByID(ctx, id)
}

// Delete deletes a future infrastructure plan by ID.
func (s *MySQLStore) Delete(ctx context.Context, id uint64) error {
	affected, err := s.q.DeleteInfrastructurePlanByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete infrastructure plan: %w", err)
	}
	if affected == 0 {
		return ErrPlanNotFound
	}
	return nil
}

func (s *MySQLStore) getByID(ctx context.Context, id uint64) (PlanItem, error) {
	r, err := s.q.GetInfrastructurePlanByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PlanItem{}, ErrPlanNotFound
		}
		return PlanItem{}, fmt.Errorf("get infrastructure plan: %w", err)
	}
	return mapRow(r.ID, r.GampongID, r.GampongNama, r.GampongSlug, r.NamaRencana, r.Kategori, r.StatusRencana, r.TahunTarget, r.BulanTarget, r.EstimasiBiaya, r.Latitude, r.Longitude, r.Deskripsi, r.CreatedAt, r.UpdatedAt), nil
}

func mapRow(id, gid uint64, gnama, gslug, nama, kat, status string, th, bl sql.NullInt16, biaya, lat, lng sql.NullString, desk string, cAt, uAt time.Time) PlanItem {
	var thPtr *uint16
	if th.Valid && th.Int16 > 0 {
		v := uint16(th.Int16)
		thPtr = &v
	}
	var blPtr *uint8
	if bl.Valid && bl.Int16 > 0 {
		v := uint8(bl.Int16)
		blPtr = &v
	}
	return PlanItem{
		ID:            id,
		GampongID:     gid,
		GampongNama:   gnama,
		GampongSlug:   gslug,
		NamaRencana:   nama,
		Kategori:      kat,
		StatusRencana: status,
		TahunTarget:   thPtr,
		BulanTarget:   blPtr,
		EstimasiBiaya: parseNullDecimal(biaya),
		Latitude:      parseNullDecimal(lat),
		Longitude:     parseNullDecimal(lng),
		Deskripsi:     desk,
		CreatedAt:     cAt.UTC().Format(time.RFC3339),
		UpdatedAt:     uAt.UTC().Format(time.RFC3339),
	}
}

func toNullUint16(v *uint16) sql.NullInt16 {
	if v == nil || *v == 0 {
		return sql.NullInt16{}
	}
	return sql.NullInt16{Int16: int16(*v), Valid: true}
}

func toNullUint8(v *uint8) sql.NullInt16 {
	if v == nil || *v == 0 {
		return sql.NullInt16{}
	}
	return sql.NullInt16{Int16: int16(*v), Valid: true}
}

func parseNullDecimal(s sql.NullString) *float64 {
	if !s.Valid || s.String == "" {
		return nil
	}
	f, err := strconv.ParseFloat(s.String, 64)
	if err != nil {
		return nil
	}
	return &f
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
