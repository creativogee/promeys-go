package permission

import (
	"errors"
	"net/http"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for permission operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new permission handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreatePermission handles creating a new permission.
func (h *Handler) CreatePermission(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	perm, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, perm)
}

// GetPermission handles getting a permission by ID.
func (h *Handler) GetPermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "permission id is required")
		return
	}

	perm, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, perm)
}

// ListPermissions handles listing permissions with filters.
func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("resource"); v != "" {
		resource := Resource(v)
		filter.Resource = &resource
	}
	if v := r.URL.Query().Get("action"); v != "" {
		action := Action(v)
		filter.Action = &action
	}
	if v := r.URL.Query().Get("name"); v != "" {
		filter.Name = &v
	}
	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	permissions, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, permissions, filter.Page, filter.Limit(), total)
}

// UpdatePermission handles updating a permission.
func (h *Handler) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "permission id is required")
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	perm, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, perm)
}

// DeletePermission handles deleting a permission.
func (h *Handler) DeletePermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "permission id is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "permission not found")
	case errors.Is(err, ErrAlreadyExists):
		httputil.Conflict(w, "permission already exists")
	case errors.Is(err, ErrInUse):
		httputil.Conflict(w, "permission is in use")
	default:
		httputil.PanicInternalError(err)
	}
}
