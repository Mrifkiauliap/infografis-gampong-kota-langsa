package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

type stubLoader struct {
	user    middleware.AuthUser
	revoked map[string]bool
	err     error
}

func (s stubLoader) LoadAuthUser(_ context.Context, _ int64) (middleware.AuthUser, error) {
	return s.user, s.err
}

func (s stubLoader) IsAccessTokenRevoked(_ context.Context, jti string) (bool, error) {
	return s.revoked[jti], nil
}

func signTestToken(t *testing.T, secret string, userID int64, tokenType, jti string) string {
	t.Helper()
	claims := middleware.JWTClaims{
		UserID:    userID,
		TokenType: tokenType,
		SessionID: "sess-1",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return tok
}

func TestAuthJWTAndRequirePermission(t *testing.T) {
	const secret = "test-secret-key-min-16-chars"
	loader := stubLoader{
		user: middleware.AuthUser{
			ID:          7,
			Name:        "Peneliti",
			Email:       "peneliti@unsam.ac.id",
			IsActive:    true,
			Role:        middleware.RoleInfo{ID: 3, Slug: "viewer", Name: "Viewer"},
			Permissions: []string{"map:read"},
		},
		revoked: map[string]bool{
			"revoked-jti": true,
		},
	}

	protectedRead := middleware.AuthJWT(secret, loader)(
		middleware.RequirePermission("map:read")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})),
	)

	protectedWrite := middleware.AuthJWT(secret, loader)(
		middleware.RequirePermission("gampong:write")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})),
	)

	// Missing token -> 401
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gampong", nil)
	protectedRead.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Valid token + allowed permission -> 200
	token := signTestToken(t, secret, 7, "access", "active-jti")
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/gampong", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	protectedRead.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with map:read, got %d", rec.Code)
	}

	// Revoked (logged out) access token -> 401
	revokedToken := signTestToken(t, secret, 7, "access", "revoked-jti")
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/gampong", nil)
	req.Header.Set("Authorization", "Bearer "+revokedToken)
	protectedRead.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked access token, got %d", rec.Code)
	}

	// Refresh token used as access token -> 401
	refreshToken := signTestToken(t, secret, 7, "refresh", "refresh-jti")
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/gampong", nil)
	req.Header.Set("Authorization", "Bearer "+refreshToken)
	protectedRead.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when using refresh token as bearer access token, got %d", rec.Code)
	}

	// Valid token + missing permission -> 403
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/gampong", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	protectedWrite.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without gampong:write, got %d", rec.Code)
	}
}

func TestOptionalAuthJWT(t *testing.T) {
	const secret = "test-secret-key-min-16-chars"
	loader := stubLoader{
		user: middleware.AuthUser{
			ID:          7,
			Name:        "Admin",
			Email:       "admin@unsam.ac.id",
			IsActive:    true,
			Role:        middleware.RoleInfo{ID: 1, Slug: "admin", Name: "Super Admin"},
			Permissions: []string{"map:read", "gampong:read_draft"},
		},
		revoked: map[string]bool{},
	}

	handler := middleware.OptionalAuthJWT(secret, loader)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := middleware.UserFromContext(r.Context()); ok {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Anonymous viewer -> allowed without user in context (200)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/gampong", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for anonymous public request, got %d", rec.Code)
	}

	// Authenticated user -> user loaded into context (202)
	token := signTestToken(t, secret, 7, "access", "valid-opt-jti")
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gampong", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 when valid bearer token is present, got %d", rec.Code)
	}
}
