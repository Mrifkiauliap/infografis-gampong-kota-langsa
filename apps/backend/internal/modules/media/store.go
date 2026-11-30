package media

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
)

var (
	// ErrMediaNotFound indicates the requested media entry does not exist.
	ErrMediaNotFound = errors.New("media not found")
	// ErrGampongNotFound indicates the target gampong does not exist.
	ErrGampongNotFound = errors.New("gampong not found")
)

// MediaRecord represents a stored gampong_media entry.
type MediaRecord struct {
	ID           uint64    `json:"id"`
	GampongID    uint64    `json:"gampong_id"`
	Title        string    `json:"title"`
	Caption      string    `json:"caption"`
	FilePath     string    `json:"-"`
	FileEndpoint string    `json:"file_endpoint"`
	MimeType     string    `json:"mime_type"`
	IsCover      bool      `json:"is_cover"`
	SortOrder    int32     `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
}

// Repository defines database operations for gampong gallery media.
type Repository interface {
	GampongExists(ctx context.Context, gampongID uint64) (bool, error)
	CreateMedia(ctx context.Context, gampongID uint64, uploadedBy int64, title, caption, filePath, mimeType string, isCover bool, sortOrder int32) (MediaRecord, error)
	GetMedia(ctx context.Context, mediaID uint64) (MediaRecord, error)
	DeleteMedia(ctx context.Context, mediaID uint64) (string, error)
}

// MySQLStore implements Repository using sqlc queries.
type MySQLStore struct {
	conn *sql.DB
	q    *db.Queries
}

// NewMySQLStore constructs a MySQL-backed media store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{
		conn: conn,
		q:    db.New(conn),
	}
}

// GampongExists reports whether gampongID exists.
func (s *MySQLStore) GampongExists(ctx context.Context, gampongID uint64) (bool, error) {
	count, err := s.q.GampongExistsByID(ctx, gampongID)
	return count > 0, err
}

// CreateMedia stores uploaded file metadata and optionally clears previous cover photos atomically.
func (s *MySQLStore) CreateMedia(ctx context.Context, gampongID uint64, uploadedBy int64, title, caption, filePath, mimeType string, isCover bool, sortOrder int32) (MediaRecord, error) {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return MediaRecord{}, fmt.Errorf("begin media tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	if isCover {
		if err := qTx.ClearGampongMediaCover(ctx, gampongID); err != nil {
			return MediaRecord{}, fmt.Errorf("clear existing cover: %w", err)
		}
	}

	res, err := qTx.InsertGampongMedia(ctx, db.InsertGampongMediaParams{
		GampongID:  gampongID,
		UploadedBy: sql.NullInt64{Int64: uploadedBy, Valid: uploadedBy > 0},
		Title:      sql.NullString{String: title, Valid: title != ""},
		Caption:    sql.NullString{String: caption, Valid: caption != ""},
		FilePath:   filePath,
		MimeType:   mimeType,
		IsCover:    isCover,
		SortOrder:  sortOrder,
	})
	if err != nil {
		return MediaRecord{}, fmt.Errorf("insert media: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return MediaRecord{}, fmt.Errorf("last insert id: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return MediaRecord{}, fmt.Errorf("commit media tx: %w", err)
	}

	return s.GetMedia(ctx, uint64(id))
}

// GetMedia retrieves a single media record.
func (s *MySQLStore) GetMedia(ctx context.Context, mediaID uint64) (MediaRecord, error) {
	row, err := s.q.GetMediaByID(ctx, mediaID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MediaRecord{}, ErrMediaNotFound
		}
		return MediaRecord{}, fmt.Errorf("get media: %w", err)
	}
	return MediaRecord{
		ID:           row.ID,
		GampongID:    row.GampongID,
		Title:        row.Title,
		Caption:      row.Caption,
		FilePath:     row.FilePath,
		FileEndpoint: fmt.Sprintf("/api/v1/media/%d/file", row.ID),
		MimeType:     row.MimeType,
		IsCover:      row.IsCover,
		SortOrder:    row.SortOrder,
		CreatedAt:    row.CreatedAt,
	}, nil
}

// DeleteMedia deletes the metadata row and returns its relative file_path for disk cleanup.
func (s *MySQLStore) DeleteMedia(ctx context.Context, mediaID uint64) (string, error) {
	row, err := s.q.GetMediaByID(ctx, mediaID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrMediaNotFound
		}
		return "", fmt.Errorf("lookup media: %w", err)
	}
	affected, err := s.q.DeleteMediaByID(ctx, mediaID)
	if err != nil {
		return "", fmt.Errorf("delete media: %w", err)
	}
	if affected == 0 {
		return "", ErrMediaNotFound
	}
	return row.FilePath, nil
}
