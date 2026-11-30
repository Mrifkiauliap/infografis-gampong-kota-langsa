package rbac

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "github.com/langsa-gampong/infografis-backend/internal/database/sqlc"
)

var (
	// ErrRoleNotFound indicates the requested role does not exist.
	ErrRoleNotFound = errors.New("role not found")
	// ErrRoleSlugExists indicates a duplicate role slug.
	ErrRoleSlugExists = errors.New("role slug already exists")
	// ErrInvalidPermissions indicates one or more permission codes do not exist.
	ErrInvalidPermissions = errors.New("invalid permission codes")
)

// PermissionItem describes a single permission in the system catalog.
type PermissionItem struct {
	ID          uint64 `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
}

// RoleDetail represents a role with user count and assigned permission codes.
type RoleDetail struct {
	ID              uint64    `json:"id"`
	Slug            string    `json:"slug"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	IsSystem        bool      `json:"is_system"`
	UserCount       int64     `json:"user_count"`
	PermissionCodes []string  `json:"permission_codes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Repository defines persistence operations for dynamic RBAC management.
type Repository interface {
	ListPermissions(ctx context.Context) ([]PermissionItem, error)
	ListRoles(ctx context.Context) ([]RoleDetail, error)
	GetRole(ctx context.Context, id uint64) (RoleDetail, error)
	CreateRole(ctx context.Context, slug, name, description string, permissionCodes []string) (RoleDetail, error)
	UpdateRole(ctx context.Context, id uint64, name, description string, permissionCodes []string) (RoleDetail, error)
	DeleteRole(ctx context.Context, id uint64) error
}

// MySQLStore implements Repository using sqlc queries.
type MySQLStore struct {
	conn *sql.DB
	q    *db.Queries
}

// NewMySQLStore constructs a MySQL-backed RBAC store.
func NewMySQLStore(conn *sql.DB) *MySQLStore {
	return &MySQLStore{
		conn: conn,
		q:    db.New(conn),
	}
}

// ListPermissions returns all seeded system permissions ordered by group.
func (s *MySQLStore) ListPermissions(ctx context.Context) ([]PermissionItem, error) {
	rows, err := s.q.ListPermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	out := make([]PermissionItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, PermissionItem{
			ID:          r.ID,
			Code:        r.Code,
			Name:        r.Name,
			GroupName:   r.GroupName,
			Description: r.Description,
		})
	}
	return out, nil
}

// ListRoles returns all roles together with their user counts and permission codes.
func (s *MySQLStore) ListRoles(ctx context.Context) ([]RoleDetail, error) {
	rows, err := s.q.ListRolesWithUserCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	pairs, err := s.q.ListAllRolePermissionPairs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list role permission pairs: %w", err)
	}

	permMap := make(map[uint64][]string)
	for _, p := range pairs {
		permMap[p.RoleID] = append(permMap[p.RoleID], p.Code)
	}

	out := make([]RoleDetail, 0, len(rows))
	for _, r := range rows {
		codes := permMap[r.ID]
		if codes == nil {
			codes = []string{}
		}
		out = append(out, RoleDetail{
			ID:              r.ID,
			Slug:            r.Slug,
			Name:            r.Name,
			Description:     r.Description,
			IsSystem:        r.IsSystem,
			UserCount:       r.UserCount,
			PermissionCodes: codes,
			CreatedAt:       r.CreatedAt,
			UpdatedAt:       r.UpdatedAt,
		})
	}
	return out, nil
}

// GetRole retrieves a single role and its assigned permission codes.
func (s *MySQLStore) GetRole(ctx context.Context, id uint64) (RoleDetail, error) {
	r, err := s.q.GetRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RoleDetail{}, ErrRoleNotFound
		}
		return RoleDetail{}, fmt.Errorf("get role: %w", err)
	}
	codes, err := s.q.ListRolePermissionCodes(ctx, r.ID)
	if err != nil {
		return RoleDetail{}, fmt.Errorf("list role permission codes: %w", err)
	}
	return RoleDetail{
		ID:              r.ID,
		Slug:            r.Slug,
		Name:            r.Name,
		Description:     r.Description,
		IsSystem:        r.IsSystem,
		UserCount:       r.UserCount,
		PermissionCodes: codes,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}, nil
}

// CreateRole creates a new role and attaches validated permissions atomically.
func (s *MySQLStore) CreateRole(ctx context.Context, slug, name, description string, permissionCodes []string) (RoleDetail, error) {
	exists, err := s.q.RoleSlugExists(ctx, slug)
	if err != nil {
		return RoleDetail{}, fmt.Errorf("check role slug: %w", err)
	}
	if exists > 0 {
		return RoleDetail{}, ErrRoleSlugExists
	}

	permIDs, err := s.resolvePermissionIDs(ctx, s.q, permissionCodes)
	if err != nil {
		return RoleDetail{}, err
	}

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return RoleDetail{}, fmt.Errorf("begin create role tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	res, err := qTx.InsertRole(ctx, db.InsertRoleParams{
		Slug:        slug,
		Name:        name,
		Description: sql.NullString{String: description, Valid: description != ""},
	})
	if err != nil {
		return RoleDetail{}, fmt.Errorf("insert role: %w", err)
	}
	roleID, err := res.LastInsertId()
	if err != nil {
		return RoleDetail{}, fmt.Errorf("last insert id: %w", err)
	}

	for _, pid := range permIDs {
		if err := qTx.InsertRolePermission(ctx, db.InsertRolePermissionParams{
			RoleID:       uint64(roleID),
			PermissionID: pid,
		}); err != nil {
			return RoleDetail{}, fmt.Errorf("assign role permission: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return RoleDetail{}, fmt.Errorf("commit create role: %w", err)
	}
	return s.GetRole(ctx, uint64(roleID))
}

// UpdateRole updates role metadata and replaces its assigned permission codes atomically.
func (s *MySQLStore) UpdateRole(ctx context.Context, id uint64, name, description string, permissionCodes []string) (RoleDetail, error) {
	if _, err := s.q.GetRoleByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RoleDetail{}, ErrRoleNotFound
		}
		return RoleDetail{}, fmt.Errorf("lookup role: %w", err)
	}

	permIDs, err := s.resolvePermissionIDs(ctx, s.q, permissionCodes)
	if err != nil {
		return RoleDetail{}, err
	}

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return RoleDetail{}, fmt.Errorf("begin update role tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	qTx := s.q.WithTx(tx)
	if err := qTx.UpdateRole(ctx, db.UpdateRoleParams{
		Name:        name,
		Description: sql.NullString{String: description, Valid: description != ""},
		ID:          id,
	}); err != nil {
		return RoleDetail{}, fmt.Errorf("update role: %w", err)
	}

	if err := qTx.DeleteRolePermissionsByRoleID(ctx, id); err != nil {
		return RoleDetail{}, fmt.Errorf("clear role permissions: %w", err)
	}
	for _, pid := range permIDs {
		if err := qTx.InsertRolePermission(ctx, db.InsertRolePermissionParams{
			RoleID:       id,
			PermissionID: pid,
		}); err != nil {
			return RoleDetail{}, fmt.Errorf("insert role permission: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return RoleDetail{}, fmt.Errorf("commit update role: %w", err)
	}
	return s.GetRole(ctx, id)
}

// DeleteRole removes a role by ID.
func (s *MySQLStore) DeleteRole(ctx context.Context, id uint64) error {
	return s.q.DeleteRoleByID(ctx, id)
}

func (s *MySQLStore) resolvePermissionIDs(ctx context.Context, q *db.Queries, codes []string) ([]uint64, error) {
	if len(codes) == 0 {
		return []uint64{}, nil
	}
	unique := make([]string, 0, len(codes))
	seen := make(map[string]struct{}, len(codes))
	for _, c := range codes {
		if _, ok := seen[c]; !ok {
			seen[c] = struct{}{}
			unique = append(unique, c)
		}
	}

	rows, err := q.ListPermissionsByCodes(ctx, unique)
	if err != nil {
		return nil, fmt.Errorf("resolve permissions: %w", err)
	}
	if len(rows) != len(unique) {
		return nil, ErrInvalidPermissions
	}

	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	return ids, nil
}
