package health

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// Handler serves system health and data freshness metadata.
type Handler struct {
	db *sql.DB
}

// NewHandler constructs a health Handler backed by the given database pool.
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// StatusResponse matches the GET /api/v1/health payload in docs/backend/contract.md.
type StatusResponse struct {
	Status         string  `json:"status"`
	Database       string  `json:"database"`
	LatestDataDate *string `json:"latest_data_date"`
	ServerTime     string  `json:"server_time"`
}

// Check verifies database connectivity and returns the latest recorded data date if available.
func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "connected"
	overallStatus := "healthy"
	var latestDate *string

	if h.db == nil {
		dbStatus = "disconnected"
		overallStatus = "degraded"
		slog.Warn("health check: database pool is nil")
	} else if err := h.db.PingContext(ctx); err != nil {
		dbStatus = "disconnected"
		overallStatus = "degraded"
		slog.Error("health check: database ping failed", slog.Any("error", err))
	} else {
		var rawDate sql.NullString
		err := h.db.QueryRowContext(ctx, `SELECT DATE_FORMAT(MAX(updated_at), '%Y-%m-%d') FROM gampong_statistics`).Scan(&rawDate)
		if err != nil {
			slog.Warn("health check: gagal membaca latest_data_date", slog.Any("error", err))
		} else if rawDate.Valid && rawDate.String != "" {
			latestDate = &rawDate.String
		}
	}

	statusCode := http.StatusOK
	if dbStatus != "connected" {
		statusCode = http.StatusServiceUnavailable
	}

	response.JSON(w, statusCode, "OK", StatusResponse{
		Status:         overallStatus,
		Database:       dbStatus,
		LatestDataDate: latestDate,
		ServerTime:     time.Now().UTC().Format(time.RFC3339),
	})
}
