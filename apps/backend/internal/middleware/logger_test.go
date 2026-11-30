package middleware_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

func TestRequestLoggerLevelsAndRecoverer(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)

	handler := middleware.RequestLogger()(middleware.Recoverer(false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			response.JSON(w, http.StatusOK, "OK", nil)
		case "/warn":
			response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Token tidak valid")
		case "/err":
			response.InternalError(w, r, "Gagal query DB", errors.New("dial tcp timeout"))
		case "/panic":
			panic("nil pointer boom")
		}
	})))

	for _, path := range []string{"/ok", "/warn", "/err", "/panic"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if path == "/panic" && rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 from Recoverer, got %d", rec.Code)
		}
	}

	out := buf.String()
	for _, needle := range []string{
		"level=INFO",
		"level=WARN",
		`reason="Token tidak valid"`,
		"level=ERROR",
		"dial tcp timeout",
		"panic recovered",
		"nil pointer boom",
	} {
		if !strings.Contains(out, needle) {
			t.Fatalf("expected log output to contain %q, got:\n%s", needle, out)
		}
	}
}
