package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
	"github.com/langsa-gampong/infografis-backend/internal/middleware"
)

var (
	// ErrUserNotFound indicates the requested user account does not exist.
	ErrUserNotFound = errors.New("user not found")
	// ErrEmailExists indicates a duplicate user email.
	ErrEmailExists = errors.New("email already exists")
	// ErrRoleNotFound indicates the specified role_id does not exist.
	ErrRoleNotFound = errors.New("role not found")
)

// ListFilter defines optional filters for user pagination.
type ListFilter struct {
	RoleID       int64
	ActiveFilter int64 // -1 = all, 0 = inactive, 1 = active
	Search       string
	Page         int
	PerPage      int
}

// UserItem represents a user record returned by admin user endpoints.
type UserItem struct {
	ID          uint64              `json:"id"`
	Name        string              `json:"name"`
	Email       string              `json:"email"`
	IsActive    bool                `json:"is_active"`
	Role        middleware.RoleInfo `json:"role"`
	LastLoginAt *time.Time          `json:"last_login_at"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// Repository defines database operations for user management.
type Repository interface {
	ListUsers(ctx context.Context, f ListFilter) ([]UserItem, int, error)
	GetUser(ctx context.Context, id uint64) (UserItem, error)
	CreateUser(ctx context.Context, name, email, passwordHash string, roleID uint64, isActive bool) (UserItem, error)
	UpdateUser(ctx context.Context, id uint64, name string, roleID uint64, isActive bool) (UserItem, error)
	ResetPassword(ctx context.Context, id uint64, passwordHash string, now time.Time) error
	DeleteUser(ctx context.Context, id uint64) error
}

// MySQLStore implements Repository using sqlc queries.
type MySQLStore struct {
	conn *sql.DB
	q    *db.Queries
}

// NewMySQLStore constructs a MySQL-backed users store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{
		conn: conn,
		q:    db.New(conn),
	}
}

// ListUsers returns paginated users matching f along with total row count.
func (s *MySQLStore) ListUsers(ctx context.Context, f ListFilter) ([]UserItem, int, error) {
	like := ""
	if f.Search != "" {
		like = "%" + f.Search + "%"
	}

	total, err := s.q.CountFilteredUsers(ctx, db.CountFilteredUsersParams{
		RoleID:       f.RoleID,
		ActiveFilter: f.ActiveFilter,
		Search:       f.Search,
		SearchLike:   like,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	offset := (f.Page - 1) * f.PerPage
	rows, err := s.q.ListFilteredUsers(ctx, db.ListFilteredUsersParams{
		RoleID:       f.RoleID,
		ActiveFilter: f.ActiveFilter,
		Search:       f.Search,
		SearchLike:   like,
		Limit:        int32(f.PerPage),
		Offset:       int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	out := make([]UserItem, 0, len(rows))
	for _, r := range rows {
		var lastLogin *time.Time
		if r.LastLoginAt.Valid {
			t := r.LastLoginAt.Time.UTC()
			lastLogin = &t
		}
		out = append(out, UserItem{
			ID:       r.ID,
			Name:     r.Name,
			Email:    r.Email,
			IsActive: r.IsActive,
			Role: middleware.RoleInfo{
				ID:   int64(r.RoleID),
				Slug: r.RoleSlug,
				Name: r.RoleName,
			},
			LastLoginAt: lastLogin,
			CreatedAt:   r.CreatedAt,
			UpdatedAt:   r.UpdatedAt,
		})
	}
	return out, int(total), nil
}

// GetUser retrieves a single user with role information.
func (s *MySQLStore) GetUser(ctx context.Context, id uint64) (UserItem, error) {
	r, err := s.q.GetUserWithRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserItem{}, ErrUserNotFound
		}
		return UserItem{}, fmt.Errorf("get user: %w", err)
	}
	var lastLogin *time.Time
	if r.LastLoginAt.Valid {
		t := r.LastLoginAt.Time.UTC()
		lastLogin = &t
	}
	return UserItem{
		ID:       r.ID,
		Name:     r.Name,
		Email:    r.Email,
		IsActive: r.IsActive,
		Role: middleware.RoleInfo{
			ID:   int64(r.RoleID),
			Slug: r.RoleSlug,
			Name: r.RoleName,
		},
		LastLoginAt: lastLogin,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}, nil
}

// CreateUser inserts a new user account after validating email uniqueness and role existence.
func (s *MySQLStore) CreateUser(ctx context.Context, name, email, passwordHash string, roleID uint64, isActive bool) (UserItem, error) {
	emailExists, err := s.q.UserEmailExists(ctx, email)
	if err != nil {
		return UserItem{}, fmt.Errorf("check email: %w", err)
	}
	if emailExists > 0 {
		return UserItem{}, ErrEmailExists
	}

	roleExists, err := s.q.RoleExistsByID(ctx, roleID)
	if err != nil {
		return UserItem{}, fmt.Errorf("check role: %w", err)
	}
	if roleExists == 0 {
		return UserItem{}, ErrRoleNotFound
	}

	res, err := s.q.InsertUser(ctx, db.InsertUserParams{
		RoleID:       roleID,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		IsActive:     isActive,
	})
	if err != nil {
		return UserItem{}, fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return UserItem{}, fmt.Errorf("last insert id: %w", err)
	}
	return s.GetUser(ctx, uint64(id))
}

// UpdateUser modifies name, role_id, and active state for an existing user.
func (s *MySQLStore) UpdateUser(ctx context.Context, id uint64, name string, roleID uint64, isActive bool) (UserItem, error) {
	if _, err := s.q.GetUserWithRoleByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserItem{}, ErrUserNotFound
		}
		return UserItem{}, fmt.Errorf("lookup user: %w", err)
	}

	roleExists, err := s.q.RoleExistsByID(ctx, roleID)
	if err != nil {
		return UserItem{}, fmt.Errorf("check role: %w", err)
	}
	if roleExists == 0 {
		return UserItem{}, ErrRoleNotFound
	}

	if err := s.q.UpdateUserAdminFields(ctx, db.UpdateUserAdminFieldsParams{
		Name:     name,
		RoleID:   roleID,
		IsActive: isActive,
		ID:       id,
	}); err != nil {
		return UserItem{}, fmt.Errorf("update user: %w", err)
	}
	return s.GetUser(ctx, id)
}

// ResetPassword updates a user's password hash and revokes their active refresh tokens atomically.
func (s *MySQLStore) ResetPassword(ctx context.Context, id uint64, passwordHash string, now time.Time) error {
	if _, err := s.q.GetUserWithRoleByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		return fmt.Errorf("lookup user: %w", err)
	}

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin reset password tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	if err := qTx.UpdateUserPasswordHash(ctx, db.UpdateUserPasswordHashParams{
		PasswordHash: passwordHash,
		ID:           id,
	}); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	if err := qTx.SetUserTokenInvalidBefore(ctx, db.SetUserTokenInvalidBeforeParams{
		TokenInvalidBefore: sql.NullTime{Time: now.UTC(), Valid: true},
		ID:                 id,
	}); err != nil {
		return fmt.Errorf("set token_invalid_before: %w", err)
	}

	if err := qTx.RevokeAllUserRefreshTokens(ctx, db.RevokeAllUserRefreshTokensParams{
		RevokedAt: sql.NullTime{Time: now.UTC(), Valid: true},
		UserID:    id,
	}); err != nil {
		return fmt.Errorf("revoke user tokens: %w", err)
	}

	return tx.Commit()
}

// DeleteUser deletes a user account by ID.
func (s *MySQLStore) DeleteUser(ctx context.Context, id uint64) error {
	affected, err := s.q.DeleteUserByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFound
	}
	return nil
}
