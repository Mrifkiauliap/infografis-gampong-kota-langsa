package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/langsa-gampong/infografis-backend/internal/config"
	"github.com/langsa-gampong/infografis-backend/internal/server"
)

func TestNewRouterBuildsWithoutPanicAndProtectsMutations(t *testing.T) {
	router := server.NewRouter(config.Config{
		AppEnv:           "test",
		JWTSecret:        "test-secret-key-min-16-chars",
		JWTRefreshSecret: "test-refresh-key-min-16-chars",
	}, nil, nil)

	// Unauthenticated POST to protected mutation route must return 401 (not 404/panic)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/gampong", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated POST /api/v1/gampong, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/evacuation-snapshots", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated POST /api/v1/evacuation-snapshots, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/infrastructure-plans", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated POST /api/v1/infrastructure-plans, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/layer-categories", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated POST /api/v1/layer-categories, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/auth/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated PUT /api/v1/auth/me, got %d", rec.Code)
	}
}
