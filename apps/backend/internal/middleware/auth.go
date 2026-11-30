package middleware

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/langsa-gampong/infografis-backend/internal/response"
)

type contextKey string

const (
	authUserContextKey   contextKey = "auth_user"
	authClaimsContextKey contextKey = "auth_claims"
)

// RoleInfo describes the role assigned to an authenticated user.
type RoleInfo struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// AuthUser represents the authenticated principal and current permissions loaded per request.
type AuthUser struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	Email              string     `json:"email"`
	IsActive           bool       `json:"-"`
	TokenInvalidBefore *time.Time `json:"-"`
	Role               RoleInfo   `json:"role"`
	Permissions        []string   `json:"permissions"`
}

// HasPermission reports whether the authenticated user holds the specified permission code.
func (u AuthUser) HasPermission(code string) bool {
	return slices.Contains(u.Permissions, code)
}

// UserLoader fetches the latest user, role, permissions, and revocation state from storage.
type UserLoader interface {
	LoadAuthUser(ctx context.Context, userID int64) (AuthUser, error)
	IsAccessTokenRevoked(ctx context.Context, jti string) (bool, error)
}

// ErrUserNotFound indicates that the user referenced by the token no longer exists.
var ErrUserNotFound = errors.New("user not found")

// JWTClaims represents the signed token payload.
type JWTClaims struct {
	UserID    int64  `json:"uid"`
	TokenType string `json:"typ"`
	SessionID string `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

// UserFromContext extracts the authenticated user placed by AuthJWT.
func UserFromContext(ctx context.Context) (AuthUser, bool) {
	u, ok := ctx.Value(authUserContextKey).(AuthUser)
	return u, ok
}

// ClaimsFromContext extracts the verified JWTClaims placed by AuthJWT.
func ClaimsFromContext(ctx context.Context) (JWTClaims, bool) {
	c, ok := ctx.Value(authClaimsContextKey).(JWTClaims)
	return c, ok
}

// WithAuthUser returns a copy of ctx containing the given AuthUser (useful in tests).
func WithAuthUser(ctx context.Context, user AuthUser) context.Context {
	return context.WithValue(ctx, authUserContextKey, user)
}

// WithAuthClaims returns a copy of ctx containing the given JWTClaims (useful in tests).
func WithAuthClaims(ctx context.Context, claims JWTClaims) context.Context {
	return context.WithValue(ctx, authClaimsContextKey, claims)
}

// AuthJWT validates the Bearer JWT access token, checks revocation, and loads fresh role permissions.
func AuthJWT(jwtSecret string, loader UserLoader) func(http.Handler) http.Handler {
	return authMiddleware(jwtSecret, loader, true)
}

// OptionalAuthJWT attaches AuthUser to context when a valid Bearer token is provided,
// while allowing unauthenticated requests through as anonymous public viewers.
func OptionalAuthJWT(jwtSecret string, loader UserLoader) func(http.Handler) http.Handler {
	return authMiddleware(jwtSecret, loader, false)
}

func authMiddleware(jwtSecret string, loader UserLoader, required bool) func(http.Handler) http.Handler {
	secretBytes := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken, ok := extractBearerToken(r.Header.Get("Authorization"))
			if !ok {
				if !required {
					next.ServeHTTP(w, r)
					return
				}
				response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Token autentikasi wajib disertakan")
				return
			}

			claims := &JWTClaims{}
			token, err := jwt.ParseWithClaims(rawToken, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return secretBytes, nil
			})
			if err != nil || !token.Valid || claims.UserID <= 0 || claims.TokenType != "access" || claims.ID == "" {
				response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
				return
			}

			revoked, err := loader.IsAccessTokenRevoked(r.Context(), claims.ID)
			if err != nil {
				response.InternalError(w, r, "Gagal memverifikasi status token", err)
				return
			}
			if revoked {
				response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Token sudah logout atau dicabut")
				return
			}

			user, err := loader.LoadAuthUser(r.Context(), claims.UserID)
			if err != nil {
				if errors.Is(err, ErrUserNotFound) {
					response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Akun pengguna tidak ditemukan")
					return
				}
				response.InternalError(w, r, "Gagal memverifikasi akun pengguna", err)
				return
			}

			if !user.IsActive {
				response.ErrorWithAudit(w, r, http.StatusForbidden, "Akun pengguna sedang dinonaktifkan")
				return
			}

			if user.TokenInvalidBefore != nil && claims.IssuedAt != nil && claims.IssuedAt.Time.Before(*user.TokenInvalidBefore) {
				response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Sesi telah berakhir, silakan login ulang")
				return
			}

			response.SetAuditUser(r.Context(), user.ID, user.Role.Slug)
			ctx := WithAuthUser(r.Context(), user)
			ctx = WithAuthClaims(ctx, *claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequirePermission enforces that the authenticated user possesses the given permission code.
func RequirePermission(code string) func(http.Handler) http.Handler {
	return RequireAnyPermission(code)
}

// RequireAnyPermission enforces that the authenticated user possesses at least one listed permission.
func RequireAnyPermission(codes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				response.ErrorWithAudit(w, r, http.StatusUnauthorized, "Autentikasi diperlukan")
				return
			}

			for _, code := range codes {
				if user.HasPermission(code) {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.ErrorWithAudit(w, r, http.StatusForbidden, "Anda tidak memiliki izin untuk mengakses resource ini")
		})
	}
}

func extractBearerToken(header string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(header), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	return token, token != ""
}
