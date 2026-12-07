package auth_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/modules/auth"
)

type memAuthRepo struct {
	creds         auth.UserCredentials
	conflictEmail string
	refreshTokens map[string]auth.RefreshTokenRecord
	revokedJTIs   map[string]bool
}

func newMemAuthRepo(creds auth.UserCredentials) *memAuthRepo {
	return &memAuthRepo{
		creds:         creds,
		refreshTokens: map[string]auth.RefreshTokenRecord{},
		revokedJTIs:    map[string]bool{},
	}
}

func (m *memAuthRepo) FindByEmail(_ context.Context, email string) (auth.UserCredentials, error) {
	if email != m.creds.User.Email {
		return auth.UserCredentials{}, middleware.ErrUserNotFound
	}
	return m.creds, nil
}

func (m *memAuthRepo) LoadAuthUser(_ context.Context, userID int64) (middleware.AuthUser, error) {
	if userID != m.creds.User.ID {
		return middleware.AuthUser{}, middleware.ErrUserNotFound
	}
	return m.creds.User, nil
}

func (m *memAuthRepo) IsAccessTokenRevoked(_ context.Context, jti string) (bool, error) {
	return m.revokedJTIs[jti], nil
}

func (m *memAuthRepo) UpdateLastLogin(_ context.Context, _ int64, _ time.Time) error { return nil }
func (m *memAuthRepo) UpdateProfile(_ context.Context, userID int64, name, email string) (middleware.AuthUser, error) {
	if userID != m.creds.User.ID {
		return middleware.AuthUser{}, middleware.ErrUserNotFound
	}
	if m.conflictEmail != "" && email == m.conflictEmail {
		return middleware.AuthUser{}, auth.ErrEmailAlreadyUsed
	}
	m.creds.User.Name = name
	m.creds.User.Email = email
	return m.creds.User, nil
}
func (m *memAuthRepo) UpdatePasswordHash(_ context.Context, _ int64, hash string) error {
	m.creds.PasswordHash = hash
	return nil
}
func (m *memAuthRepo) GetPasswordHash(_ context.Context, _ int64) (string, error) {
	return m.creds.PasswordHash, nil
}

func (m *memAuthRepo) SaveRefreshToken(_ context.Context, userID int64, sessionID, tokenHash string, expiresAt time.Time) error {
	m.refreshTokens[tokenHash] = auth.RefreshTokenRecord{
		ID:        int64(len(m.refreshTokens) + 1),
		UserID:    userID,
		SessionID: sessionID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (m *memAuthRepo) FindRefreshTokenByHash(_ context.Context, tokenHash string) (auth.RefreshTokenRecord, error) {
	rec, ok := m.refreshTokens[tokenHash]
	if !ok {
		return auth.RefreshTokenRecord{}, auth.ErrRefreshTokenNotFound
	}
	return rec, nil
}

func (m *memAuthRepo) RotateRefreshToken(_ context.Context, oldHash string, newUserID int64, sessionID, newHash string, newExpiresAt, now time.Time) error {
	rec, ok := m.refreshTokens[oldHash]
	if !ok || rec.RevokedAt.Valid {
		return auth.ErrRefreshTokenRevoked
	}
	rec.RevokedAt = sql.NullTime{Time: now, Valid: true}
	m.refreshTokens[oldHash] = rec
	m.refreshTokens[newHash] = auth.RefreshTokenRecord{
		ID:        int64(len(m.refreshTokens) + 1),
		UserID:    newUserID,
		SessionID: sessionID,
		TokenHash: newHash,
		ExpiresAt: newExpiresAt,
	}
	return nil
}

func (m *memAuthRepo) RevokeRefreshToken(_ context.Context, tokenHash string, now time.Time) error {
	if rec, ok := m.refreshTokens[tokenHash]; ok && !rec.RevokedAt.Valid {
		rec.RevokedAt = sql.NullTime{Time: now, Valid: true}
		m.refreshTokens[tokenHash] = rec
	}
	return nil
}

func (m *memAuthRepo) RevokeRefreshTokensBySessionID(_ context.Context, sessionID string, now time.Time) error {
	for k, rec := range m.refreshTokens {
		if rec.SessionID == sessionID && !rec.RevokedAt.Valid {
			rec.RevokedAt = sql.NullTime{Time: now, Valid: true}
			m.refreshTokens[k] = rec
		}
	}
	return nil
}

func (m *memAuthRepo) RevokeAccessToken(_ context.Context, jti string, _ int64, _, _ time.Time) error {
	m.revokedJTIs[jti] = true
	return nil
}

func (m *memAuthRepo) RevokeAllUserSessions(_ context.Context, userID int64, now time.Time) error {
	m.creds.User.TokenInvalidBefore = &now
	for k, rec := range m.refreshTokens {
		if rec.UserID == userID && !rec.RevokedAt.Valid {
			rec.RevokedAt = sql.NullTime{Time: now, Valid: true}
			m.refreshTokens[k] = rec
		}
	}
	return nil
}

func TestLoginRefreshAndLogoutRevokesAccessAndRefresh(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("SecretPass123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := newMemAuthRepo(auth.UserCredentials{
		PasswordHash: string(hash),
		User: middleware.AuthUser{
			ID:          1,
			Name:        "Admin FST",
			Email:       "admin@unsam.ac.id",
			IsActive:    true,
			Role:        middleware.RoleInfo{ID: 1, Slug: "admin", Name: "Super Admin"},
			Permissions: []string{"map:read", "roles:manage"},
		},
	})

	const accessSecret = "access-secret-123456"
	h := auth.NewHandler(repo, accessSecret, "refresh-secret-123456", 15*time.Minute, 7*24*time.Hour)
	authMW := middleware.AuthJWT(accessSecret, repo)
	protectedMe := authMW(http.HandlerFunc(h.Me))
	protectedLogout := authMW(http.HandlerFunc(h.Logout))

	// Invalid password -> 401
	body := bytes.NewBufferString(`{"email":"admin@unsam.ac.id","password":"wrong"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", rec.Code)
	}

	// Valid password -> 200 + access_token + refresh_token
	body = bytes.NewBufferString(`{"email":"admin@unsam.ac.id","password":"SecretPass123"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
	rec = httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid login, got %d: %s", rec.Code, rec.Body.String())
	}

	var loginParsed struct {
		Success bool `json:"success"`
		Data    struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			User         struct {
				Permissions []string `json:"permissions"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &loginParsed); err != nil {
		t.Fatalf("unmarshal login response: %v", err)
	}
	if !loginParsed.Success || loginParsed.Data.AccessToken == "" || loginParsed.Data.RefreshToken == "" || len(loginParsed.Data.User.Permissions) != 2 {
		t.Fatalf("unexpected login payload: %+v", loginParsed)
	}

	// Refresh token rotation -> 200 + new tokens
	refreshBody, _ := json.Marshal(map[string]string{"refresh_token": loginParsed.Data.RefreshToken})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	rec = httptest.NewRecorder()
	h.Refresh(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on refresh, got %d: %s", rec.Code, rec.Body.String())
	}

	var refreshParsed struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &refreshParsed); err != nil {
		t.Fatalf("unmarshal refresh response: %v", err)
	}
	if refreshParsed.Data.RefreshToken == "" || refreshParsed.Data.RefreshToken == loginParsed.Data.RefreshToken {
		t.Fatalf("expected rotated refresh token")
	}

	// Reusing old refresh token -> 401
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	rec = httptest.NewRecorder()
	h.Refresh(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 reusing revoked refresh token, got %d", rec.Code)
	}

	// Access /auth/me before logout -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+refreshParsed.Data.AccessToken)
	rec = httptest.NewRecorder()
	protectedMe.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 before logout, got %d", rec.Code)
	}

	// Logout with ONLY Bearer access token (empty body) -> revokes BOTH access token & paired refresh token
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+refreshParsed.Data.AccessToken)
	rec = httptest.NewRecorder()
	protectedLogout.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", rec.Code)
	}

	// Same access token after logout -> MUST be 401
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+refreshParsed.Data.AccessToken)
	rec = httptest.NewRecorder()
	protectedMe.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 using access token after logout, got %d", rec.Code)
	}

	// Paired refresh token after logout -> MUST also be 401
	pairedRefreshBody, _ := json.Marshal(map[string]string{"refresh_token": refreshParsed.Data.RefreshToken})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(pairedRefreshBody))
	rec = httptest.NewRecorder()
	h.Refresh(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 using paired refresh token after logout, got %d", rec.Code)
	}
}

func TestUpdateOwnProfileValidationConflictAndSuccess(t *testing.T) {
	repo := newMemAuthRepo(auth.UserCredentials{
		PasswordHash: "unused",
		User: middleware.AuthUser{
			ID:       1,
			Name:     "Petugas Lama",
			Email:    "petugas@langsakota.go.id",
			IsActive: true,
			Role:     middleware.RoleInfo{ID: 5, Slug: "petugas", Name: "Petugas Lapangan"},
		},
	})
	repo.conflictEmail = "admin@langsakota.go.id"

	const accessSecret = "access-secret-123456"
	h := auth.NewHandler(repo, accessSecret, "refresh-secret-123456", 15*time.Minute, 24*time.Hour)
	protectedUpdate := middleware.AuthJWT(accessSecret, repo)(http.HandlerFunc(h.UpdateProfile))

	loginRec := httptest.NewRecorder()
	// Login directly with hashed password not needed — generate signed token via Login or test hash
	hash, _ := bcrypt.GenerateFromPassword([]byte("SecretPass123"), bcrypt.MinCost)
	repo.creds.PasswordHash = string(hash)
	h.Login(loginRec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"petugas@langsakota.go.id","password":"SecretPass123"}`)))
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", loginRec.Code)
	}
	var loginParsed struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginParsed)

	// Invalid email -> 422
	req := httptest.NewRequest(http.MethodPut, "/api/v1/auth/me", bytes.NewBufferString(`{"name":"Petugas Baru","email":"bukan-email"}`))
	req.Header.Set("Authorization", "Bearer "+loginParsed.Data.AccessToken)
	rec := httptest.NewRecorder()
	protectedUpdate.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on invalid email, got %d: %s", rec.Code, rec.Body.String())
	}

	// Duplicate email -> 409
	req = httptest.NewRequest(http.MethodPut, "/api/v1/auth/me", bytes.NewBufferString(`{"name":"Petugas Baru","email":"admin@langsakota.go.id"}`))
	req.Header.Set("Authorization", "Bearer "+loginParsed.Data.AccessToken)
	rec = httptest.NewRecorder()
	protectedUpdate.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on conflict email, got %d: %s", rec.Code, rec.Body.String())
	}

	// Valid profile update -> 200
	req = httptest.NewRequest(http.MethodPut, "/api/v1/auth/me", bytes.NewBufferString(`{"name":"Petugas Lapangan Langsa","email":"petugas.baru@langsakota.go.id"}`))
	req.Header.Set("Authorization", "Bearer "+loginParsed.Data.AccessToken)
	rec = httptest.NewRecorder()
	protectedUpdate.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid update, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.creds.User.Name != "Petugas Lapangan Langsa" || repo.creds.User.Email != "petugas.baru@langsakota.go.id" {
		t.Fatalf("expected repo user updated, got %+v", repo.creds.User)
	}
}
