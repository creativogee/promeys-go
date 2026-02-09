package business

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for business operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new business handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Register handles business registration.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	business, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, business)
}

// GetMe handles getting the current business's profile.
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	business, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, business)
}

// UpdateMe handles updating the current business's profile.
func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	business, err := h.service.Update(r.Context(), userID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, business)
}

// GetByID handles getting a business by ID (admin endpoint).
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "business id is required")
		return
	}

	business, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, business)
}

// List handles listing businesses (admin endpoint).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	// Parse query parameters
	if v := r.URL.Query().Get("holding_id"); v != "" {
		filter.HoldingID = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("kyb_level"); v != "" {
		if level, err := strconv.Atoi(v); err == nil {
			filter.KYBLevel = &level
		}
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}
	if v := r.URL.Query().Get("category"); v != "" {
		category := Category(v)
		filter.Category = &category
	}
	if v := r.URL.Query().Get("search"); v != "" {
		filter.Search = &v
	}
	if v := r.URL.Query().Get("page"); v != "" {
		if page, err := strconv.Atoi(v); err == nil && page > 0 {
			filter.Page = page
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if perPage, err := strconv.Atoi(v); err == nil && perPage > 0 {
			filter.PerPage = perPage
		}
	}

	businesses, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, businesses, filter.Page, filter.Limit(), total)
}

// GetBusinessWallets handles GET /api/v1/admin/businesses/{id}/wallets.
func (h *Handler) GetBusinessWallets(w http.ResponseWriter, r *http.Request) {
	businessID := r.PathValue("id")
	if businessID == "" {
		httputil.BadRequest(w, "business id is required")
		return
	}
	wallets, err := h.service.GetBusinessWallets(r.Context(), businessID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, wallets)
}

// GetBusinessTransactions handles GET /api/v1/admin/businesses/{id}/transactions.
func (h *Handler) GetBusinessTransactions(w http.ResponseWriter, r *http.Request) {
	businessID := r.PathValue("id")
	if businessID == "" {
		httputil.BadRequest(w, "business id is required")
		return
	}

	filter := DefaultTransactionFilter()
	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("from_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.FromDate = &t
		}
	}
	if v := r.URL.Query().Get("to_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.ToDate = &t
		}
	}
	if v := r.URL.Query().Get("page"); v != "" {
		if page, err := strconv.Atoi(v); err == nil && page > 0 {
			filter.Page = page
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if perPage, err := strconv.Atoi(v); err == nil && perPage > 0 {
			filter.PerPage = perPage
		}
	}
	if v := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("include_satellites"))); v == "0" || v == "false" || v == "no" {
		filter.ExcludeSatellites = true
	}

	transactions, total, err := h.service.GetBusinessTransactions(r.Context(), businessID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// GetBusiness360 handles GET /api/v1/admin/businesses/{id}/360.
func (h *Handler) GetBusiness360(w http.ResponseWriter, r *http.Request) {
	businessID := r.PathValue("id")
	if businessID == "" {
		httputil.BadRequest(w, "business id is required")
		return
	}
	stats, err := h.service.GetBusiness360(r.Context(), businessID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, stats)
}

// GetBusinessKYB handles GET /api/v1/admin/businesses/{id}/kyb.
func (h *Handler) GetBusinessKYB(w http.ResponseWriter, r *http.Request) {
	businessID := r.PathValue("id")
	if businessID == "" {
		httputil.BadRequest(w, "business id is required")
		return
	}
	st, err := h.service.GetBusinessKYBStatus(r.Context(), businessID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, st)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "business not found")
	case errors.Is(err, ErrEmailExists):
		httputil.Conflict(w, "email already exists")
	case errors.Is(err, ErrPhoneExists):
		httputil.Conflict(w, "phone number already exists")
	case errors.Is(err, ErrNameExists):
		httputil.Conflict(w, "business name already exists")
	case errors.Is(err, ErrRCNumberExists):
		httputil.Conflict(w, "RC number already registered")
	case errors.Is(err, ErrRegistrationNumberExists):
		httputil.Conflict(w, "registration number already exists for this country")
	case errors.Is(err, ErrExternalIDExists):
		httputil.Conflict(w, "external ID already exists")
	case errors.Is(err, ErrHoldingNotFound):
		httputil.BadRequest(w, "holding company not found")
	case errors.Is(err, ErrAccountSuspended):
		httputil.Forbidden(w, "account is suspended")
	case errors.Is(err, ErrAccountDeleted):
		httputil.Forbidden(w, "account is deleted")
	case errors.Is(err, ErrInvalidCredentials):
		httputil.Unauthorized(w, "invalid credentials")
	default:
		httputil.PanicInternalError(err)
	}
}
