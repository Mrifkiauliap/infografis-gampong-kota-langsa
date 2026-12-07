package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// Handler handles authentication, token refresh, and password endpoints.
type Handler struct {
	repo             Repository
	jwtAccessSecret  []byte
	jwtRefreshSecret []byte
	accessTTL        time.Duration
	refreshTTL       time.Duration
}

// NewHandler creates an auth Handler with separate access and refresh token configurations.
func NewHandler(repo Repository, jwtAccessSecret, jwtRefreshSecret string, accessTTL, refreshTTL time.Duration) *Handler {
	return &Handler{
		repo:             repo,
		jwtAccessSecret:  []byte(jwtAccessSecret),
		jwtRefreshSecret: []byte(jwtRefreshSecret),
		accessTTL:        accessTTL,
		refreshTTL:       refreshTTL,
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
	AllDevices   bool   `json:"all_devices"`
}

type tokenResponse struct {
	AccessToken      string              `json:"access_token"`
	RefreshToken     string              `json:"refresh_token"`
	TokenType        string              `json:"token_type"`
	ExpiresIn        int64               `json:"expires_in"`
	ExpiresAt        string              `json:"expires_at"`
	RefreshExpiresAt string              `json:"refresh_expires_at"`
	User             middleware.AuthUser `json:"user"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type updateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Login authenticates a user by email and password and issues access + refresh tokens.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	fieldErrors := map[string][]string{}
	if req.Email == "" {
		fieldErrors["email"] = []string{"Email wajib diisi"}
	}
	if req.Password == "" {
		fieldErrors["password"] = []string{"Password wajib diisi"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	creds, err := h.repo.FindByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, middleware.ErrUserNotFound) {
			response.Error(w, http.StatusUnauthorized, "Email atau password salah")
			return
		}
		response.InternalError(w, r, "Gagal memproses login", err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(creds.PasswordHash), []byte(req.Password)); err != nil {
		response.Error(w, http.StatusUnauthorized, "Email atau password salah")
		return
	}

	if !creds.User.IsActive {
		response.Error(w, http.StatusForbidden, "Akun pengguna sedang dinonaktifkan")
		return
	}

	sessionID, err := randomHex(16)
	if err != nil {
		response.InternalError(w, r, "Gagal membuat sesi login", err)
		return
	}

	now := time.Now().UTC()
	pair, refreshHash, refreshExp, err := h.createTokenPair(creds.User, sessionID, now)
	if err != nil {
		response.InternalError(w, r, "Gagal membuat token autentikasi", err)
		return
	}

	if err := h.repo.SaveRefreshToken(r.Context(), creds.User.ID, sessionID, refreshHash, refreshExp); err != nil {
		response.InternalError(w, r, "Gagal menyimpan sesi login", err)
		return
	}
	_ = h.repo.UpdateLastLogin(r.Context(), creds.User.ID, now)

	response.JSON(w, http.StatusOK, "Login berhasil", pair)
}

// Refresh validates a refresh token, rotates it in storage, and issues a new token pair.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.RefreshToken = strings.TrimSpace(req.RefreshToken)
	if req.RefreshToken == "" {
		response.ValidationError(w, "Validasi gagal", map[string][]string{
			"refresh_token": {"Refresh token wajib diisi"},
		})
		return
	}

	claims := &middleware.JWTClaims{}
	parsed, err := jwt.ParseWithClaims(req.RefreshToken, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return h.jwtRefreshSecret, nil
	})
	if err != nil || !parsed.Valid || claims.UserID <= 0 || claims.TokenType != "refresh" {
		response.Error(w, http.StatusUnauthorized, "Refresh token tidak valid atau sudah kedaluwarsa")
		return
	}

	oldHash := hashToken(req.RefreshToken)
	stored, err := h.repo.FindRefreshTokenByHash(r.Context(), oldHash)
	if err != nil {
		if errors.Is(err, ErrRefreshTokenNotFound) {
			response.Error(w, http.StatusUnauthorized, "Sesi refresh token tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memverifikasi refresh token", err)
		return
	}

	now := time.Now().UTC()
	if stored.RevokedAt.Valid || stored.ExpiresAt.Before(now) {
		response.Error(w, http.StatusUnauthorized, "Refresh token sudah dicabut atau kedaluwarsa")
		return
	}

	user, err := h.repo.LoadAuthUser(r.Context(), stored.UserID)
	if err != nil {
		if errors.Is(err, middleware.ErrUserNotFound) {
			response.Error(w, http.StatusUnauthorized, "Akun pengguna tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat data pengguna", err)
		return
	}
	if !user.IsActive {
		response.Error(w, http.StatusForbidden, "Akun pengguna sedang dinonaktifkan")
		return
	}

	sessionID := stored.SessionID
	if sessionID == "" {
		sessionID = claims.SessionID
	}
	if sessionID == "" {
		sessionID, _ = randomHex(16)
	}

	pair, newHash, newExp, err := h.createTokenPair(user, sessionID, now)
	if err != nil {
		response.InternalError(w, r, "Gagal membuat token baru", err)
		return
	}

	if err := h.repo.RotateRefreshToken(r.Context(), oldHash, user.ID, sessionID, newHash, newExp, now); err != nil {
		if errors.Is(err, ErrRefreshTokenRevoked) {
			response.Error(w, http.StatusUnauthorized, "Refresh token sudah digunakan atau dicabut")
			return
		}
		response.InternalError(w, r, "Gagal memperbarui sesi login", err)
		return
	}

	response.JSON(w, http.StatusOK, "Token berhasil diperbarui", pair)
}

// Me returns the currently authenticated user, role, and active permission codes.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Autentikasi diperlukan")
		return
	}
	response.JSON(w, http.StatusOK, "OK", user)
}

// UpdateProfile allows the signed-in user to edit their own display name and email address.
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Autentikasi diperlukan")
		return
	}

	var req updateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	fieldErrors := map[string][]string{}
	if req.Name == "" {
		fieldErrors["name"] = []string{"Nama lengkap wajib diisi"}
	} else if len(req.Name) > 120 {
		fieldErrors["name"] = []string{"Nama lengkap maksimal 120 karakter"}
	}
	if req.Email == "" || !strings.Contains(req.Email, "@") || !strings.Contains(req.Email, ".") || strings.ContainsAny(req.Email, " \t\n") {
		fieldErrors["email"] = []string{"Format email tidak valid"}
	} else if len(req.Email) > 191 {
		fieldErrors["email"] = []string{"Email maksimal 191 karakter"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	updated, err := h.repo.UpdateProfile(r.Context(), user.ID, req.Name, req.Email)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyUsed) {
			response.Error(w, http.StatusConflict, "Email sudah digunakan oleh akun lain")
			return
		}
		response.InternalError(w, r, "Gagal memperbarui profil akun", err)
		return
	}

	response.JSON(w, http.StatusOK, "Profil akun berhasil diperbarui", updated)
}

// ChangePassword updates the current user's password and invalidates all active tokens/sessions.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Autentikasi diperlukan")
		return
	}

	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	fieldErrors := map[string][]string{}
	if req.CurrentPassword == "" {
		fieldErrors["current_password"] = []string{"Password saat ini wajib diisi"}
	}
	if len(req.NewPassword) < 8 {
		fieldErrors["new_password"] = []string{"Password baru minimal 8 karakter"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	currentHash, err := h.repo.GetPasswordHash(r.Context(), user.ID)
	if err != nil {
		response.InternalError(w, r, "Gagal membaca data akun", err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(req.CurrentPassword)); err != nil {
		response.ValidationError(w, "Validasi gagal", map[string][]string{
			"current_password": {"Password saat ini tidak sesuai"},
		})
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.InternalError(w, r, "Gagal memproses password baru", err)
		return
	}

	if err := h.repo.UpdatePasswordHash(r.Context(), user.ID, string(newHash)); err != nil {
		response.InternalError(w, r, "Gagal menyimpan password baru", err)
		return
	}

	if err := h.repo.RevokeAllUserSessions(r.Context(), user.ID, time.Now().UTC()); err != nil {
		response.InternalError(w, r, "Password diperbarui, namun gagal mencabut sesi lama", err)
		return
	}

	response.JSON(w, http.StatusOK, "Password berhasil diperbarui", nil)
}

// Logout immediately revokes the current access token (by JTI) and its paired refresh token(s).
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Autentikasi diperlukan")
		return
	}

	var req logoutRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	now := time.Now().UTC()
	if req.AllDevices {
		if err := h.repo.RevokeAllUserSessions(r.Context(), user.ID, now); err != nil {
			response.InternalError(w, r, "Gagal mengakhiri semua sesi", err)
			return
		}
		response.JSON(w, http.StatusOK, "Logout berhasil", nil)
		return
	}

	if claims, hasClaims := middleware.ClaimsFromContext(r.Context()); hasClaims && claims.ID != "" {
		exp := now.Add(h.accessTTL)
		if claims.ExpiresAt != nil {
			exp = claims.ExpiresAt.Time.UTC()
		}
		if err := h.repo.RevokeAccessToken(r.Context(), claims.ID, user.ID, exp, now); err != nil {
			response.InternalError(w, r, "Gagal mencabut access token", err)
			return
		}
		if claims.SessionID != "" {
			if err := h.repo.RevokeRefreshTokensBySessionID(r.Context(), claims.SessionID, now); err != nil {
				response.InternalError(w, r, "Gagal mencabut refresh token sesi", err)
				return
			}
		}
	}

	if tok := strings.TrimSpace(req.RefreshToken); tok != "" {
		if err := h.repo.RevokeRefreshToken(r.Context(), hashToken(tok), now); err != nil {
			response.InternalError(w, r, "Gagal mencabut refresh token", err)
			return
		}
	}

	response.JSON(w, http.StatusOK, "Logout berhasil", nil)
}

func (h *Handler) createTokenPair(user middleware.AuthUser, sessionID string, now time.Time) (tokenResponse, string, time.Time, error) {
	accessExp := now.Add(h.accessTTL)
	refreshExp := now.Add(h.refreshTTL)

	accessJTI, err := randomHex(16)
	if err != nil {
		return tokenResponse{}, "", time.Time{}, err
	}
	refreshJTI, err := randomHex(16)
	if err != nil {
		return tokenResponse{}, "", time.Time{}, err
	}

	accessClaims := middleware.JWTClaims{
		UserID:    user.ID,
		TokenType: "access",
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        accessJTI,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExp),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(h.jwtAccessSecret)
	if err != nil {
		return tokenResponse{}, "", time.Time{}, err
	}

	refreshClaims := middleware.JWTClaims{
		UserID:    user.ID,
		TokenType: "refresh",
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        refreshJTI,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExp),
		},
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(h.jwtRefreshSecret)
	if err != nil {
		return tokenResponse{}, "", time.Time{}, err
	}

	resp := tokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		TokenType:        "Bearer",
		ExpiresIn:        int64(h.accessTTL.Seconds()),
		ExpiresAt:        accessExp.Format(time.RFC3339),
		RefreshExpiresAt: refreshExp.Format(time.RFC3339),
		User:             user,
	}

	return resp, hashToken(refreshToken), refreshExp, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
