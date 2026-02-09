package mandate

import (
	"errors"
	"net/http"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for mandate operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new mandate handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateCustomerMandate handles creating a mandate for a customer.
func (h *Handler) CreateCustomerMandate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.OwnerID = userID
	params.OwnerType = OwnerTypeCustomer

	m, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, m.Response())
}

// GetCustomerMandate handles getting a mandate for a customer.
func (h *Handler) GetCustomerMandate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "mandate id is required")
		return
	}

	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	m, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, m.Response())
}

// ListCustomerMandates handles listing mandates for a customer.
func (h *Handler) ListCustomerMandates(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	filter.CustomerID = &userID

	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	mandates, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	responses := make([]Response, len(mandates))
	for i, m := range mandates {
		responses[i] = m.Response()
	}

	httputil.Paginated(w, responses, filter.Page, filter.Limit(), total)
}

// CancelCustomerMandate handles cancelling a mandate for a customer.
func (h *Handler) CancelCustomerMandate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "mandate id is required")
		return
	}

	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	if err := h.service.Cancel(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// CreateBusinessMandate handles creating a mandate for a business.
func (h *Handler) CreateBusinessMandate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.OwnerID = userID
	params.OwnerType = OwnerTypeBusiness

	m, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, m.Response())
}

// GetBusinessMandate handles getting a mandate for a business.
func (h *Handler) GetBusinessMandate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "mandate id is required")
		return
	}

	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	m, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, m.Response())
}

// ListBusinessMandates handles listing mandates for a business.
func (h *Handler) ListBusinessMandates(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	filter.BusinessID = &userID

	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	mandates, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	responses := make([]Response, len(mandates))
	for i, m := range mandates {
		responses[i] = m.Response()
	}

	httputil.Paginated(w, responses, filter.Page, filter.Limit(), total)
}

// CancelBusinessMandate handles cancelling a mandate for a business.
func (h *Handler) CancelBusinessMandate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "mandate id is required")
		return
	}

	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	if err := h.service.Cancel(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "mandate not found")
	case errors.Is(err, ErrAlreadyExists):
		httputil.Conflict(w, "mandate already exists for this funding method")
	case errors.Is(err, ErrFundingMethodNotFound):
		httputil.NotFound(w, "funding method not found")
	case errors.Is(err, ErrExpired):
		httputil.BadRequest(w, "mandate authorization has expired")
	case errors.Is(err, ErrCancelled):
		httputil.BadRequest(w, "mandate authorization is cancelled")
	case errors.Is(err, ErrInactive):
		httputil.BadRequest(w, "mandate authorization is inactive")
	case errors.Is(err, ErrUnauthorized):
		httputil.NotFound(w, "mandate not found")
	default:
		httputil.PanicInternalError(err)
	}
}
