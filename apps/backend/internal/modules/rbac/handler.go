package rbac

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/langsa-gampong/infografis-backend/internal/response"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Handler exposes RBAC role and permission endpoints.
type Handler struct {
	repo Repository
}

// NewHandler constructs an RBAC Handler.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type permissionGroup struct {
	GroupName   string           `json:"group_name"`
	Permissions []PermissionItem `json:"permissions"`
}

type roleRequest struct {
	Name            string   `json:"name"`
	Slug            string   `json:"slug"`
	Description     string   `json:"description"`
	PermissionCodes []string `json:"permission_codes"`
}

// ListPermissions returns all system permissions grouped by group_name.
func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListPermissions(r.Context())
	if err != nil {
		response.InternalError(w, r, "Gagal memuat daftar permission", err)
		return
	}

	groups := make([]permissionGroup, 0)
	idxByName := make(map[string]int)
	for _, it := range items {
		idx, ok := idxByName[it.GroupName]
		if !ok {
			idx = len(groups)
			idxByName[it.GroupName] = idx
			groups = append(groups, permissionGroup{
				GroupName:   it.GroupName,
				Permissions: []PermissionItem{},
			})
		}
		groups[idx].Permissions = append(groups[idx].Permissions, it)
	}

	response.JSON(w, http.StatusOK, "OK", groups)
}

// ListRoles returns all roles along with user counts and assigned permission codes.
func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.repo.ListRoles(r.Context())
	if err != nil {
		response.InternalError(w, r, "Gagal memuat daftar peran", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", roles)
}

// GetRole returns a single role detail by ID.
func (h *Handler) GetRole(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID role tidak valid")
		return
	}

	role, err := h.repo.GetRole(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			response.Error(w, http.StatusNotFound, "Role tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat detail role", err)
		return
	}
	response.JSON(w, http.StatusOK, "OK", role)
}

// CreateRole creates a custom role and assigns selected permissions.
func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req roleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Slug == "" && req.Name != "" {
		req.Slug = slugify(req.Name)
	}

	fieldErrors := map[string][]string{}
	if req.Name == "" {
		fieldErrors["name"] = []string{"Nama peran wajib diisi"}
	}
	if req.Slug == "" || !slugPattern.MatchString(req.Slug) {
		fieldErrors["slug"] = []string{"Slug hanya boleh huruf kecil, angka, dan tanda hubung (-)"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	created, err := h.repo.CreateRole(r.Context(), req.Slug, req.Name, req.Description, cleanCodes(req.PermissionCodes))
	if err != nil {
		switch {
		case errors.Is(err, ErrRoleSlugExists):
			response.Error(w, http.StatusConflict, "Slug peran sudah digunakan")
		case errors.Is(err, ErrInvalidPermissions):
			response.ValidationError(w, "Validasi gagal", map[string][]string{
				"permission_codes": {"Terdapat kode permission yang tidak dikenal sistem"},
			})
		default:
			response.InternalError(w, r, "Gagal membuat peran baru", err)
		}
		return
	}

	response.JSON(w, http.StatusCreated, "Peran berhasil dibuat", created)
}

// UpdateRole edits role metadata and syncs assigned permissions.
func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID role tidak valid")
		return
	}

	existing, err := h.repo.GetRole(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			response.Error(w, http.StatusNotFound, "Role tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat peran", err)
		return
	}

	var req roleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	codes := cleanCodes(req.PermissionCodes)

	fieldErrors := map[string][]string{}
	if req.Name == "" {
		fieldErrors["name"] = []string{"Nama peran wajib diisi"}
	}
	if existing.IsSystem && (!slices.Contains(codes, "users:manage") || !slices.Contains(codes, "roles:manage")) {
		fieldErrors["permission_codes"] = []string{"Role sistem wajib mempertahankan izin users:manage dan roles:manage"}
	}
	if len(fieldErrors) > 0 {
		response.ValidationError(w, "Validasi gagal", fieldErrors)
		return
	}

	updated, err := h.repo.UpdateRole(r.Context(), id, req.Name, req.Description, codes)
	if err != nil {
		if errors.Is(err, ErrInvalidPermissions) {
			response.ValidationError(w, "Validasi gagal", map[string][]string{
				"permission_codes": {"Terdapat kode permission yang tidak dikenal sistem"},
			})
			return
		}
		response.InternalError(w, r, "Gagal memperbarui peran", err)
		return
	}

	response.JSON(w, http.StatusOK, "Peran berhasil diperbarui", updated)
}

// DeleteRole deletes a non-system role that has no assigned users.
func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID role tidak valid")
		return
	}

	existing, err := h.repo.GetRole(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			response.Error(w, http.StatusNotFound, "Role tidak ditemukan")
			return
		}
		response.InternalError(w, r, "Gagal memuat peran", err)
		return
	}

	if existing.IsSystem {
		response.Error(w, http.StatusConflict, "Role sistem tidak dapat dihapus")
		return
	}
	if existing.UserCount > 0 {
		response.Error(w, http.StatusConflict, "Role masih digunakan oleh akun pengguna")
		return
	}

	if err := h.repo.DeleteRole(r.Context(), id); err != nil {
		response.InternalError(w, r, "Gagal menghapus peran", err)
		return
	}
	response.JSON(w, http.StatusOK, "Peran berhasil dihapus", nil)
}

func parseID(raw string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}

func cleanCodes(codes []string) []string {
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if t := strings.TrimSpace(c); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	var b strings.Builder
	prevDash := false
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			b.WriteRune(ch)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
