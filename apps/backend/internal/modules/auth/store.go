package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

var (
	// ErrRefreshTokenNotFound indicates that the hashed refresh token does not exist in storage.
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	// ErrRefreshTokenRevoked indicates that the refresh token was already revoked or rotated.
	ErrRefreshTokenRevoked = errors.New("refresh token already revoked")
	// ErrEmailAlreadyUsed indicates another account already owns the requested email address.
	ErrEmailAlreadyUsed = errors.New("email already used")
)

// UserCredentials holds stored login data for password verification.
type UserCredentials struct {
	User         middleware.AuthUser
	PasswordHash string
}

// RefreshTokenRecord represents a persisted refresh token row.
type RefreshTokenRecord struct {
	ID        int64
	UserID    int64
	SessionID string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt sql.NullTime
}

// Repository defines database operations required by the auth module and JWT middleware.
type Repository interface {
	FindByEmail(ctx context.Context, email string) (UserCredentials, error)
	LoadAuthUser(ctx context.Context, userID int64) (middleware.AuthUser, error)
	IsAccessTokenRevoked(ctx context.Context, jti string) (bool, error)
	UpdateLastLogin(ctx context.Context, userID int64, at time.Time) error
	UpdateProfile(ctx context.Context, userID int64, name, email string) (middleware.AuthUser, error)
	UpdatePasswordHash(ctx context.Context, userID int64, hash string) error
	GetPasswordHash(ctx context.Context, userID int64) (string, error)

	SaveRefreshToken(ctx context.Context, userID int64, sessionID, tokenHash string, expiresAt time.Time) error
	FindRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshTokenRecord, error)
	RotateRefreshToken(ctx context.Context, oldHash string, newUserID int64, sessionID, newHash string, newExpiresAt, now time.Time) error
	RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error
	RevokeRefreshTokensBySessionID(ctx context.Context, sessionID string, now time.Time) error
	RevokeAccessToken(ctx context.Context, jti string, userID int64, expiresAt, now time.Time) error
	RevokeAllUserSessions(ctx context.Context, userID int64, now time.Time) error
}

// MySQLStore implements Repository against MySQL/MariaDB using sqlc-generated queries.
type MySQLStore struct {
	conn *sql.DB
	q    *db.Queries
}

// NewMySQLStore constructs a MySQL-backed auth store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{
		conn: conn,
		q:    db.New(conn),
	}
}

// FindByEmail retrieves user credentials, role, and permission codes for login.
func (s *MySQLStore) FindByEmail(ctx context.Context, email string) (UserCredentials, error) {
	row, err := s.q.FindAuthUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserCredentials{}, middleware.ErrUserNotFound
		}
		return UserCredentials{}, fmt.Errorf("find user by email: %w", err)
	}

	perms, err := s.q.ListRolePermissionCodes(ctx, row.RoleID)
	if err != nil {
		return UserCredentials{}, fmt.Errorf("load role permissions: %w", err)
	}

	return UserCredentials{
		PasswordHash: row.PasswordHash,
		User: middleware.AuthUser{
			ID:                 int64(row.ID),
			Name:               row.Name,
			Email:              row.Email,
			IsActive:           row.IsActive,
			TokenInvalidBefore: nullTimePtr(row.TokenInvalidBefore),
			Role: middleware.RoleInfo{
				ID:   int64(row.RoleID),
				Slug: row.RoleSlug,
				Name: row.RoleName,
			},
			Permissions: perms,
		},
	}, nil
}

// LoadAuthUser satisfies middleware.UserLoader to fetch fresh role permissions per request.
func (s *MySQLStore) LoadAuthUser(ctx context.Context, userID int64) (middleware.AuthUser, error) {
	row, err := s.q.FindAuthUserByID(ctx, uint64(userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return middleware.AuthUser{}, middleware.ErrUserNotFound
		}
		return middleware.AuthUser{}, fmt.Errorf("load auth user: %w", err)
	}

	perms, err := s.q.ListRolePermissionCodes(ctx, row.RoleID)
	if err != nil {
		return middleware.AuthUser{}, fmt.Errorf("load role permissions: %w", err)
	}

	return middleware.AuthUser{
		ID:                 int64(row.ID),
		Name:               row.Name,
		Email:              row.Email,
		IsActive:           row.IsActive,
		TokenInvalidBefore: nullTimePtr(row.TokenInvalidBefore),
		Role: middleware.RoleInfo{
			ID:   int64(row.RoleID),
			Slug: row.RoleSlug,
			Name: row.RoleName,
		},
		Permissions: perms,
	}, nil
}

// IsAccessTokenRevoked reports whether the access token JTI has been revoked.
func (s *MySQLStore) IsAccessTokenRevoked(ctx context.Context, jti string) (bool, error) {
	count, err := s.q.IsAccessTokenRevoked(ctx, jti)
	if err != nil {
		return false, fmt.Errorf("check revoked access token: %w", err)
	}
	return count > 0, nil
}

// UpdateLastLogin records the timestamp of a successful login.
func (s *MySQLStore) UpdateLastLogin(ctx context.Context, userID int64, at time.Time) error {
	return s.q.UpdateUserLastLogin(ctx, db.UpdateUserLastLoginParams{
		LastLoginAt: sql.NullTime{Time: at.UTC(), Valid: true},
		ID:          uint64(userID),
	})
}

// UpdateProfile updates name and email for userID after checking email uniqueness.
func (s *MySQLStore) UpdateProfile(ctx context.Context, userID int64, name, email string) (middleware.AuthUser, error) {
	conflicts, err := s.q.CountOtherUsersByEmail(ctx, db.CountOtherUsersByEmailParams{
		Email: email,
		ID:    uint64(userID),
	})
	if err != nil {
		return middleware.AuthUser{}, fmt.Errorf("check email conflict: %w", err)
	}
	if conflicts > 0 {
		return middleware.AuthUser{}, ErrEmailAlreadyUsed
	}

	if err := s.q.UpdateOwnProfile(ctx, db.UpdateOwnProfileParams{
		Name:  name,
		Email: email,
		ID:    uint64(userID),
	}); err != nil {
		return middleware.AuthUser{}, fmt.Errorf("update own profile: %w", err)
	}

	return s.LoadAuthUser(ctx, userID)
}

// GetPasswordHash returns the stored bcrypt password hash for userID.
func (s *MySQLStore) GetPasswordHash(ctx context.Context, userID int64) (string, error) {
	hash, err := s.q.GetUserPasswordHash(ctx, uint64(userID))
	if errors.Is(err, sql.ErrNoRows) {
		return "", middleware.ErrUserNotFound
	}
	return hash, err
}

// UpdatePasswordHash updates the user's bcrypt password hash.
func (s *MySQLStore) UpdatePasswordHash(ctx context.Context, userID int64, hash string) error {
	return s.q.UpdateUserPasswordHash(ctx, db.UpdateUserPasswordHashParams{
		PasswordHash: hash,
		ID:           uint64(userID),
	})
}

// SaveRefreshToken persists a hashed refresh token bound to sessionID for the given user.
func (s *MySQLStore) SaveRefreshToken(ctx context.Context, userID int64, sessionID, tokenHash string, expiresAt time.Time) error {
	_, err := s.q.InsertRefreshToken(ctx, db.InsertRefreshTokenParams{
		UserID:    uint64(userID),
		SessionID: sql.NullString{String: sessionID, Valid: sessionID != ""},
		TokenHash: tokenHash,
		ExpiresAt: expiresAt.UTC(),
	})
	return err
}

// FindRefreshTokenByHash looks up a refresh token record by its SHA-256 hex digest.
func (s *MySQLStore) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshTokenRecord, error) {
	row, err := s.q.FindRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RefreshTokenRecord{}, ErrRefreshTokenNotFound
		}
		return RefreshTokenRecord{}, fmt.Errorf("find refresh token: %w", err)
	}
	return RefreshTokenRecord{
		ID:        int64(row.ID),
		UserID:    int64(row.UserID),
		SessionID: row.SessionID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt,
	}, nil
}

// RotateRefreshToken atomically revokes oldHash and stores newHash in a database transaction.
func (s *MySQLStore) RotateRefreshToken(ctx context.Context, oldHash string, newUserID int64, sessionID, newHash string, newExpiresAt, now time.Time) error {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin refresh rotation tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	affected, err := qTx.RevokeRefreshTokenByHash(ctx, db.RevokeRefreshTokenByHashParams{
		RevokedAt: sql.NullTime{Time: now.UTC(), Valid: true},
		TokenHash: oldHash,
	})
	if err != nil {
		return fmt.Errorf("revoke old refresh token: %w", err)
	}
	if affected == 0 {
		return ErrRefreshTokenRevoked
	}

	if _, err := qTx.InsertRefreshToken(ctx, db.InsertRefreshTokenParams{
		UserID:    uint64(newUserID),
		SessionID: sql.NullString{String: sessionID, Valid: sessionID != ""},
		TokenHash: newHash,
		ExpiresAt: newExpiresAt.UTC(),
	}); err != nil {
		return fmt.Errorf("insert rotated refresh token: %w", err)
	}

	return tx.Commit()
}

// RevokeRefreshToken marks a refresh token hash as revoked.
func (s *MySQLStore) RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := s.q.RevokeRefreshTokenByHash(ctx, db.RevokeRefreshTokenByHashParams{
		RevokedAt: sql.NullTime{Time: now.UTC(), Valid: true},
		TokenHash: tokenHash,
	})
	return err
}

// RevokeRefreshTokensBySessionID revokes active refresh tokens belonging to a session ID.
func (s *MySQLStore) RevokeRefreshTokensBySessionID(ctx context.Context, sessionID string, now time.Time) error {
	return s.q.RevokeRefreshTokensBySessionID(ctx, db.RevokeRefreshTokensBySessionIDParams{
		RevokedAt: sql.NullTime{Time: now.UTC(), Valid: true},
		SessionID: sql.NullString{String: sessionID, Valid: sessionID != ""},
	})
}

// RevokeAccessToken blacklists an access token JTI until its natural expiration and purges stale entries.
func (s *MySQLStore) RevokeAccessToken(ctx context.Context, jti string, userID int64, expiresAt, now time.Time) error {
	if err := s.q.RevokeAccessToken(ctx, db.RevokeAccessTokenParams{
		Jti:       jti,
		UserID:    uint64(userID),
		ExpiresAt: expiresAt.UTC(),
		RevokedAt: now.UTC(),
	}); err != nil {
		return err
	}
	_ = s.q.PurgeExpiredRevokedAccessTokens(ctx, now.UTC())
	return nil
}

// RevokeAllUserSessions revokes all active refresh tokens and invalidates prior access tokens for userID.
func (s *MySQLStore) RevokeAllUserSessions(ctx context.Context, userID int64, now time.Time) error {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin revoke sessions tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	if err := qTx.SetUserTokenInvalidBefore(ctx, db.SetUserTokenInvalidBeforeParams{
		TokenInvalidBefore: sql.NullTime{Time: now.UTC(), Valid: true},
		ID:                 uint64(userID),
	}); err != nil {
		return fmt.Errorf("set token_invalid_before: %w", err)
	}

	if err := qTx.RevokeAllUserRefreshTokens(ctx, db.RevokeAllUserRefreshTokensParams{
		RevokedAt: sql.NullTime{Time: now.UTC(), Valid: true},
		UserID:    uint64(userID),
	}); err != nil {
		return fmt.Errorf("revoke all refresh tokens: %w", err)
	}

	return tx.Commit()
}

// EnsureBootstrapAdmin creates an initial admin user if no user exists yet and credentials are provided.
func EnsureBootstrapAdmin(ctx context.Context, conn *sql.DB, name, email, password string) error {
	if email == "" || password == "" {
		return nil
	}
	if name == "" {
		name = "Super Admin"
	}

	q := db.New(conn)
	total, err := q.CountUsers(ctx)
	if err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if total > 0 {
		return nil
	}

	adminRoleID, err := q.GetRoleIDBySlug(ctx, "admin")
	if err != nil {
		return fmt.Errorf("lookup admin role (pastikan migrations/0002_seed.up.sql sudah dijalankan): %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash bootstrap password: %w", err)
	}

	if _, err := q.InsertUser(ctx, db.InsertUserParams{
		RoleID:       adminRoleID,
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		IsActive:     true,
	}); err != nil {
		return fmt.Errorf("insert bootstrap admin: %w", err)
	}
	return nil
}

type roleSeedAccount struct {
	RoleSlug string
	Name     string
	Email    string
}

// EnsureBootstrapRoleAccounts idempotently seeds default government/field role accounts when enabled.
// Existing accounts (matched by email) are never overwritten.
func EnsureBootstrapRoleAccounts(ctx context.Context, conn *sql.DB, enabled bool, defaultPassword string) error {
	if !enabled || defaultPassword == "" {
		return nil
	}

	seeds := []roleSeedAccount{
		{RoleSlug: "staff-pemerintah", Name: "Staf Pemerintah Kota", Email: "staf.pemko@langsakota.go.id"},
		{RoleSlug: "petugas", Name: "Petugas Lapangan", Email: "petugas@langsakota.go.id"},
		{RoleSlug: "perangkat-gampong", Name: "Perangkat Gampong", Email: "gampong@langsakota.go.id"},
		{RoleSlug: "viewer", Name: "Peninjau Publik Terdaftar", Email: "peninjau@langsakota.go.id"},
	}

	q := db.New(conn)
	for _, s := range seeds {
		_, err := q.FindAuthUserByEmail(ctx, s.Email)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check seed account %s: %w", s.Email, err)
		}

		roleID, err := q.GetRoleIDBySlug(ctx, s.RoleSlug)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return fmt.Errorf("lookup role %s: %w", s.RoleSlug, err)
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash password for %s: %w", s.Email, err)
		}

		if _, err := q.InsertUser(ctx, db.InsertUserParams{
			RoleID:       roleID,
			Name:         s.Name,
			Email:        s.Email,
			PasswordHash: string(hash),
			IsActive:     true,
		}); err != nil {
			return fmt.Errorf("insert seed account %s: %w", s.Email, err)
		}
	}
	return nil
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time.UTC()
	return &t
}
