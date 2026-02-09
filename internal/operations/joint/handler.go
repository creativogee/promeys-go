package joint

import (
	"errors"
	"net/http"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for joint operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new joint handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GenerateJoint handles joint code generation (business only).
func (h *Handler) GenerateJoint(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params GenerateJointParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Set parent from auth context
	params.ParentID = userID
	params.ParentType = userType

	joint, err := h.service.Generate(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, joint)
}

// UseJoint handles using a joint code to link accounts.
func (h *Handler) UseJoint(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params UseJointParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Set child from auth context
	params.ChildID = userID
	params.ChildType = userType

	joint, err := h.service.Use(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, joint)
}

// GetJoint handles getting a joint by ID.
func (h *Handler) GetJoint(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "joint id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, userType); err != nil {
		h.handleError(w, err)
		return
	}

	joint, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, joint)
}

// GetJointByCode handles getting a joint by code.
func (h *Handler) GetJointByCode(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	code := r.PathValue("code")
	if code == "" {
		httputil.BadRequest(w, "joint code is required")
		return
	}

	joint, err := h.service.GetByCode(r.Context(), code)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, joint)
}

// GetActiveJoint handles getting the active joint for the current business.
func (h *Handler) GetActiveJoint(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	joint, err := h.service.GetActiveByParent(r.Context(), userID, userType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if joint == nil {
		httputil.NotFound(w, "no active joint code found")
		return
	}

	httputil.Success(w, joint)
}

// ListJoints handles listing joints for the current user.
func (h *Handler) ListJoints(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()

	// Filter by parent or child based on role query param
	role := r.URL.Query().Get("role")
	if role == "child" {
		filter.ChildID = &userID
	} else {
		// Default to parent
		filter.ParentID = &userID
		filter.ParentType = &userType
	}

	if v := r.URL.Query().Get("status"); v != "" {
		status := JointStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("type"); v != "" {
		jointType := JointType(v)
		filter.Type = &jointType
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	joints, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, joints, filter.Page, filter.Limit(), total)
}

// RevokeJoint handles revoking a joint code.
func (h *Handler) RevokeJoint(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "joint id is required")
		return
	}

	joint, err := h.service.Revoke(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, joint)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrJointNotFound):
		httputil.NotFound(w, "joint not found")
	case errors.Is(err, ErrJointExpired):
		httputil.BadRequest(w, "joint code has expired")
	case errors.Is(err, ErrJointAlreadyUsed):
		httputil.Conflict(w, "joint code already used")
	case errors.Is(err, ErrJointRevoked):
		httputil.BadRequest(w, "joint code has been revoked")
	case errors.Is(err, ErrSelfLinking):
		httputil.BadRequest(w, "cannot link to self")
	case errors.Is(err, ErrUnauthorized):
		httputil.NotFound(w, "joint not found")
	case errors.Is(err, ErrActiveJointExists):
		httputil.Conflict(w, "active joint code already exists")
	default:
		httputil.PanicInternalError(err)
	}
}
