package role

import (
	"errors"
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/permission"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for role operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new role handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateRole handles creating a new role.
func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	role, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, role)
}

// GetRole handles getting a role by ID.
func (h *Handler) GetRole(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "role id is required")
		return
	}

	role, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, role)
}

// ListRoles handles listing roles with filters.
func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("name"); v != "" {
		filter.Name = &v
	}
	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	roles, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, roles, filter.Page, filter.Limit(), total)
}

// UpdateRole handles updating a role.
func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "role id is required")
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	role, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, role)
}

// DeleteRole handles deleting a role.
func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "role id is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// GetRolePermissions handles getting permissions for a role.
func (h *Handler) GetRolePermissions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "role id is required")
		return
	}

	permissions, err := h.service.GetRolePermissions(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, permissions)
}

// AssignPermission handles assigning a permission to a role.
func (h *Handler) AssignPermission(w http.ResponseWriter, r *http.Request) {
	roleID := r.PathValue("roleId")
	if roleID == "" {
		httputil.BadRequest(w, "role id is required")
		return
	}

	var body struct {
		PermissionID string `json:"permission_id" validate:"required"`
	}
	if !httputil.BindRequest(w, r, &body) {
		return
	}

	params := AssignPermissionParams{
		RoleID:       roleID,
		PermissionID: body.PermissionID,
	}

	if err := h.service.AssignPermission(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// UnassignPermission handles removing a permission from a role.
func (h *Handler) UnassignPermission(w http.ResponseWriter, r *http.Request) {
	roleID := r.PathValue("roleId")
	permissionID := r.PathValue("permissionId")
	if roleID == "" || permissionID == "" {
		httputil.BadRequest(w, "role id and permission id are required")
		return
	}

	if err := h.service.UnassignPermission(r.Context(), roleID, permissionID); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// GetAdminRoles handles getting roles for an admin.
func (h *Handler) GetAdminRoles(w http.ResponseWriter, r *http.Request) {
	adminID := r.PathValue("adminId")
	if adminID == "" {
		httputil.BadRequest(w, "admin id is required")
		return
	}

	roles, err := h.service.GetAdminRoles(r.Context(), adminID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, roles)
}

// AssignRole handles assigning a role to an admin.
func (h *Handler) AssignRole(w http.ResponseWriter, r *http.Request) {
	adminID := r.PathValue("adminId")
	if adminID == "" {
		httputil.BadRequest(w, "admin id is required")
		return
	}

	var body struct {
		RoleID string `json:"role_id" validate:"required"`
	}
	if !httputil.BindRequest(w, r, &body) {
		return
	}

	params := AssignRoleParams{
		AdminID: adminID,
		RoleID:  body.RoleID,
	}

	if err := h.service.AssignRole(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// UnassignRole handles removing a role from an admin.
func (h *Handler) UnassignRole(w http.ResponseWriter, r *http.Request) {
	adminID := r.PathValue("adminId")
	roleID := r.PathValue("roleId")
	if adminID == "" || roleID == "" {
		httputil.BadRequest(w, "admin id and role id are required")
		return
	}

	if err := h.service.UnassignRole(r.Context(), adminID, roleID); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "role not found")
	case errors.Is(err, ErrAlreadyExists):
		httputil.Conflict(w, "role already exists")
	case errors.Is(err, ErrInUse):
		httputil.Conflict(w, "role is in use")
	case errors.Is(err, ErrRoleAlreadyAssigned):
		httputil.Conflict(w, "role already assigned")
	case errors.Is(err, ErrPermissionAlreadyAssigned):
		httputil.Conflict(w, "permission already assigned")
	case errors.Is(err, permission.ErrNotFound):
		httputil.NotFound(w, "permission not found")
	default:
		httputil.PanicInternalError(err)
	}
}
