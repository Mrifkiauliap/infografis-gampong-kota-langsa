package users_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/modules/users"
)

type memUsersRepo struct{}

func (m memUsersRepo) ListUsers(_ context.Context, _ users.ListFilter) ([]users.UserItem, int, error) {
	return []users.UserItem{}, 0, nil
}
func (m memUsersRepo) GetUser(_ context.Context, _ uint64) (users.UserItem, error) {
	return users.UserItem{}, users.ErrUserNotFound
}
func (m memUsersRepo) CreateUser(_ context.Context, name, email, _ string, roleID uint64, isActive bool) (users.UserItem, error) {
	return users.UserItem{
		ID:       2,
		Name:     name,
		Email:    email,
		IsActive: isActive,
		Role:     middleware.RoleInfo{ID: int64(roleID), Slug: "viewer", Name: "Viewer"},
	}, nil
}
func (m memUsersRepo) UpdateUser(_ context.Context, id uint64, name string, roleID uint64, isActive bool) (users.UserItem, error) {
	return users.UserItem{ID: id, Name: name, IsActive: isActive, Role: middleware.RoleInfo{ID: int64(roleID)}}, nil
}
func (m memUsersRepo) ResetPassword(_ context.Context, _ uint64, _ string, _ time.Time) error {
	return nil
}
func (m memUsersRepo) DeleteUser(_ context.Context, _ uint64) error { return nil }

func TestUserSelfGuardAndCreate(t *testing.T) {
	h := users.NewHandler(memUsersRepo{})
	r := chi.NewRouter()
	r.Post("/users", h.Create)
	r.Delete("/users/{id}", h.Delete)

	// Cannot delete self -> 409
	req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
	req = req.WithContext(middleware.WithAuthUser(req.Context(), middleware.AuthUser{ID: 1}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on self delete, got %d", rec.Code)
	}

	// Valid create -> 201
	body := bytes.NewBufferString(`{"name":"Dosen","email":"dosen@unsam.ac.id","password":"Password123!","role_id":3}`)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/users", body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating user, got %d: %s", rec.Code, rec.Body.String())
	}
}
