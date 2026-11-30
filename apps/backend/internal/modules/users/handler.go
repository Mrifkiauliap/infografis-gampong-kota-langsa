package users

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/langsa-gampong/infografis-backend/internal/middleware"
	"github.com/langsa-gampong/infografis-backend/internal/response"
)

// Handler exposes admin user management endpoints.
type Handler struct {
	repo Repository
}

// NewHandler constructs a users Handler.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleID   uint64 `json:"role_id"`
	IsActive *bool  `json:"is_active"`
}

type updateUserRequest struct {
	Name     string `json:"name"`
	RoleID   uint64 `json:"role_id"`
	IsActive *bool  `json:"is_active"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// List returns paginated user accounts with optional role_id, is_active, and search filters.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := parsePositiveInt(q.Get("page"), 1)
	perPage := min(parsePositiveInt(q.Get("per_page"), 20), 100)

	var roleID int64
	if rawRole := strings.TrimSpace(q.Get("role_id")); rawRole != "" {
		parsed, err := strconv.ParseInt(rawRole, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(w, http.StatusBadRequest, "Parameter role_id tidak valid")
			return
		}
		roleID = parsed
	}

	activeFilter := int64(-1)
	if rawActive := strings.TrimSpace(q.Get("is_active")); rawActive != "" {
		b, err := strconv.ParseBool(rawActive)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Parameter is_active harus true atau false")
			return
		}
		if b {
			activeFilter = 1
		} else {
			activeFilter = 0
		}
	}

	items, total, err := h.repo.ListUsers(r.Context(), ListFilter{
		RoleID:       roleID,
		ActiveFilter: activeFilter,
		Search:       strings.TrimSpace(q.Get("q")),
		Page:         page,
		PerPage:      perPage,
	})
	if err != nil {
		response.InternalError(w, r, "Gagal memuat daftar pengguna", err)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	response.Paginated(w, http.StatusOK, "OK", items, response.PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		TotalItems: total,
		TotalPages: totalPages,
	})
}

// Create inserts a new user account.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	fieldErrors := map[string][]string{}
	if req.Name == "" {
		fieldErrors["name"] = []string{"Nama wajib diisi"}
	}
	if req.Email == "" || !strings.Contains(req.Email, "@") {
		fieldErrors["email"] = []string{"Format email tidak valid"}
	}
	if len(req.Password) < 8 {
		fieldErrors["password"] = []string{"Password minimal 8 karakter"}
	}
	if req.RoleID == 0 {
		fieldErrors["role_id"] = []string{"Role wajib dipilih"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.InternalError(w, r, "Gagal memproses password", err)
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	created, err := h.repo.CreateUser(r.Context(), req.Name, req.Email, string(hash), req.RoleID, isActive)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailExists):
			response.Error(w, http.StatusConflict, "Email sudah terdaftar")
		case errors.Is(err, ErrRoleNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{
				"role_id": {"Role tidak ditemukan"},
			})
		default:
			response.InternalError(w, r, "Gagal membuat akun pengguna", err)
		}
		return
	}

	response.JSON(w, http.StatusCreated, "Pengguna berhasil dibuat", created)
}

// Update updates a user's name, role, and active status.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID pengguna tidak valid")
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	fieldErrors := map[string][]string{}
	if req.Name == "" {
		fieldErrors["name"] = []string{"Nama wajib diisi"}
	}
	if req.RoleID == 0 {
		fieldErrors["role_id"] = []string{"Role wajib dipilih"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if caller, ok := middleware.UserFromContext(r.Context()); ok && uint64(caller.ID) == id && !isActive {
		response.Error(w, http.StatusConflict, "Anda tidak dapat menonaktifkan akun Anda sendiri")
		return
	}

	updated, err := h.repo.UpdateUser(r.Context(), id, req.Name, req.RoleID, isActive)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			response.Error(w, http.StatusNotFound, "Pengguna tidak ditemukan")
		case errors.Is(err, ErrRoleNotFound):
			response.ValidationError(w, "Validasi gagal", map[string][]string{
				"role_id": {"Role tidak ditemukan"},
			})
		default:
			response.InternalError(w, r, "Gagal memperbarui pengguna", err)
		}
		return
	}

	response.JSON(w, http.StatusOK, "Pengguna berhasil diperbarui", updated)
}

// ResetPassword changes a user's password and revokes all active refresh tokens.
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID pengguna tidak valid")
		return
	}

	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if len(req.NewPassword) < 8 {
		response.ValidationError(w, "Validasi gagal", map[string][]string{
			"new_password": {"Password baru minimal 8 karakter"},
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.InternalError(w, r, "Gagal memproses password", err)
		return
	}

	if err := h.repo.ResetPassword(r.Context(), id, string(hash), time.Now().UTC()); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Error(w, http.StatusNotFound, "Pengguna tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal mereset password", err)
		return
	}

	response.JSON(w, http.StatusOK, "Password pengguna berhasil direset", nil)
}

// Delete removes a user account while preventing self-deletion.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID pengguna tidak valid")
		return
	}

	if caller, ok := middleware.UserFromContext(r.Context()); ok && uint64(caller.ID) == id {
		response.Error(w, http.StatusConflict, "Anda tidak dapat menghapus akun Anda sendiri")
		return
	}

	if err := h.repo.DeleteUser(r.Context(), id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Error(w, http.StatusNotFound, "Pengguna tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal menghapus pengguna", err)
		return
	}

	response.JSON(w, http.StatusOK, "Pengguna berhasil dihapus", nil)
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}

func parsePositiveInt(raw string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
