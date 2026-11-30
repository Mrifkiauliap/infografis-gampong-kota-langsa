package rbac_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/modules/rbac"
)

type memRBACRepo struct {
	roles map[uint64]rbac.RoleDetail
}

func (m *memRBACRepo) ListPermissions(_ context.Context) ([]rbac.PermissionItem, error) {
	return []rbac.PermissionItem{
		{ID: 1, Code: "map:read", Name: "Lihat Peta", GroupName: "Peta & Gampong"},
		{ID: 2, Code: "users:manage", Name: "Kelola User", GroupName: "Pengguna & RBAC"},
		{ID: 3, Code: "roles:manage", Name: "Kelola Role", GroupName: "Pengguna & RBAC"},
	}, nil
}

func (m *memRBACRepo) ListRoles(_ context.Context) ([]rbac.RoleDetail, error) {
	out := make([]rbac.RoleDetail, 0, len(m.roles))
	for _, r := range m.roles {
		out = append(out, r)
	}
	return out, nil
}

func (m *memRBACRepo) GetRole(_ context.Context, id uint64) (rbac.RoleDetail, error) {
	r, ok := m.roles[id]
	if !ok {
		return rbac.RoleDetail{}, rbac.ErrRoleNotFound
	}
	return r, nil
}

func (m *memRBACRepo) CreateRole(_ context.Context, slug, name, description string, permissionCodes []string) (rbac.RoleDetail, error) {
	for _, r := range m.roles {
		if r.Slug == slug {
			return rbac.RoleDetail{}, rbac.ErrRoleSlugExists
		}
	}
	id := uint64(len(m.roles) + 1)
	role := rbac.RoleDetail{
		ID:              id,
		Slug:            slug,
		Name:            name,
		Description:     description,
		PermissionCodes: permissionCodes,
	}
	m.roles[id] = role
	return role, nil
}

func (m *memRBACRepo) UpdateRole(_ context.Context, id uint64, name, description string, permissionCodes []string) (rbac.RoleDetail, error) {
	r := m.roles[id]
	r.Name = name
	r.Description = description
	r.PermissionCodes = permissionCodes
	m.roles[id] = r
	return r, nil
}

func (m *memRBACRepo) DeleteRole(_ context.Context, id uint64) error {
	delete(m.roles, id)
	return nil
}

func TestRBACSystemProtectionAndCreate(t *testing.T) {
	repo := &memRBACRepo{
		roles: map[uint64]rbac.RoleDetail{
			1: {ID: 1, Slug: "admin", Name: "Super Admin", IsSystem: true, UserCount: 1, PermissionCodes: []string{"map:read", "users:manage", "roles:manage"}},
			2: {ID: 2, Slug: "peneliti", Name: "Peneliti", IsSystem: false, UserCount: 1, PermissionCodes: []string{"map:read"}},
		},
	}

	h := rbac.NewHandler(repo)
	r := chi.NewRouter()
	r.Get("/permissions", h.ListPermissions)
	r.Post("/roles", h.CreateRole)
	r.Put("/roles/{id}", h.UpdateRole)
	r.Delete("/roles/{id}", h.DeleteRole)

	// Cannot delete system role -> 409
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/roles/1", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 deleting system role, got %d", rec.Code)
	}

	// Cannot delete role still assigned to users -> 409
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/roles/2", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 deleting in-use role, got %d", rec.Code)
	}

	// System role update must retain roles:manage & users:manage -> 422
	badUpdate := bytes.NewBufferString(`{"name":"Super Admin","permission_codes":["map:read"]}`)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/roles/1", badUpdate))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 stripping core system permissions, got %d", rec.Code)
	}

	// Create new custom role -> 201
	createBody := bytes.NewBufferString(`{"name":"Editor Pesisir","permission_codes":["map:read"]}`)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/roles", createBody))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating role, got %d: %s", rec.Code, rec.Body.String())
	}

	var created struct {
		Data rbac.RoleDetail `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if created.Data.Slug != "editor-pesisir" {
		t.Fatalf("expected auto-slug editor-pesisir, got %q", created.Data.Slug)
	}
}
