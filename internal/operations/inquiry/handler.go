package inquiry

import (
	"errors"
	"net/http"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler serves inquiry HTTP API.
type Handler struct {
	svc *Service
}

// NewHandler creates an inquiry handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Create POST /api/v1/inquiries
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}
	params.RequesterID = userID
	switch userType {
	case "customer":
		params.RequesterType = RequesterCustomer
	case "business":
		params.RequesterType = RequesterBusiness
	default:
		httputil.Forbidden(w, "only customers and businesses can create inquiries")
		return
	}

	in, err := h.svc.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Created(w, in)
}

// List GET /api/v1/inquiries?role=requester|target
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}
	roleStr := r.URL.Query().Get("role")
	if roleStr == "" {
		httputil.BadRequest(w, "role is required (requester or target)")
		return
	}
	var role ListRole
	switch roleStr {
	case "requester":
		role = RoleRequester
	case "target":
		if userType != "business" {
			httputil.Forbidden(w, "target role is for business accounts only")
			return
		}
		role = RoleTarget
	default:
		httputil.BadRequest(w, "invalid role")
		return
	}

	filter := DefaultFilter()
	filter.Role = role
	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)
	if v := r.URL.Query().Get("status"); v != "" {
		st := Status(v)
		filter.Status = &st
	}

	var rt RequesterType
	if userType == "business" {
		rt = RequesterBusiness
	} else {
		rt = RequesterCustomer
	}

	list, total, err := h.svc.List(r.Context(), userID, rt, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Paginated(w, list, filter.Page, filter.Limit(), total)
}

// Get GET /api/v1/inquiries/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	isVendor := userType == "business"
	in, err := h.svc.GetByID(r.Context(), id, userID, userType, isVendor)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, in)
}

// Patch PATCH /api/v1/inquiries/{id}
func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "id is required")
		return
	}
	var params PatchParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	switch params.Status {
	case StatusClosed:
		if userType != "business" {
			httputil.Forbidden(w, "only the vendor can close")
			return
		}
		if err := h.svc.Close(r.Context(), id, userID); err != nil {
			h.handleError(w, err)
			return
		}
	case StatusCancelled:
		var rt RequesterType
		if userType == "business" {
			rt = RequesterBusiness
		} else {
			rt = RequesterCustomer
		}
		if err := h.svc.Cancel(r.Context(), id, userID, rt); err != nil {
			h.handleError(w, err)
			return
		}
	default:
		httputil.BadRequest(w, "status must be closed or cancelled")
		return
	}

	in, err := h.svc.GetByID(r.Context(), id, userID, userType, false)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, in)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "inquiry not found")
	case errors.Is(err, ErrUnauthorized):
		httputil.Forbidden(w, "not allowed")
	case errors.Is(err, ErrTargetNotFound):
		httputil.BadRequest(w, "target business not found")
	case errors.Is(err, ErrTargetNotActive):
		httputil.BadRequest(w, "target business is not active")
	case errors.Is(err, ErrAlreadyTerminal):
		httputil.Conflict(w, "inquiry cannot be updated")
	case errors.Is(err, ErrContactRequired):
		httputil.BadRequest(w, "at least one contact method (phone or email) must be shared")
	case errors.Is(err, ErrContactMissing):
		httputil.BadRequest(w, "selected contact not available in your profile; please update your profile first")
	default:
		httputil.PanicInternalError(err)
	}
}
