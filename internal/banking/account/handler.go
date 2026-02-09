package account

import (
	"errors"
	"net/http"
	"strconv"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for chart of accounts operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new account handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Create handles creating a new account (admin only).
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	account, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, account)
}

// GetByCode handles getting an account by code.
func (h *Handler) GetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		httputil.BadRequest(w, "account code is required")
		return
	}

	account, err := h.service.GetByCode(r.Context(), code)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, account)
}

// Update handles updating an account (admin only).
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		httputil.BadRequest(w, "account code is required")
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	account, err := h.service.Update(r.Context(), code, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, account)
}

// List handles listing accounts.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	// Parse query parameters
	if v := r.URL.Query().Get("account_type"); v != "" {
		accountType := AccountType(v)
		filter.AccountType = &accountType
	}
	if v := r.URL.Query().Get("account_class"); v != "" {
		filter.AccountClass = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
	}
	if v := r.URL.Query().Get("is_control_account"); v != "" {
		isControl := v == "true"
		filter.IsControlAccount = &isControl
	}
	if v := r.URL.Query().Get("is_system_account"); v != "" {
		isSystem := v == "true"
		filter.IsSystemAccount = &isSystem
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("parent_code"); v != "" {
		filter.ParentCode = &v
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

	accounts, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, accounts, filter.Page, filter.Limit(), total)
}

// GetHierarchy handles getting the account hierarchy.
func (h *Handler) GetHierarchy(w http.ResponseWriter, r *http.Request) {
	var parentCode *string
	if v := r.URL.Query().Get("parent_code"); v != "" {
		parentCode = &v
	}

	accounts, err := h.service.GetHierarchy(r.Context(), parentCode)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, accounts)
}

// Deactivate handles deactivating an account (admin only).
func (h *Handler) Deactivate(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		httputil.BadRequest(w, "account code is required")
		return
	}

	if err := h.service.Deactivate(r.Context(), code); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "account not found")
	case errors.Is(err, ErrCodeExists):
		httputil.Conflict(w, "account code already exists")
	case errors.Is(err, ErrParentNotFound):
		httputil.BadRequest(w, "parent account not found")
	case errors.Is(err, ErrInvalidHierarchy):
		httputil.BadRequest(w, "invalid account hierarchy")
	case errors.Is(err, ErrSystemAccount):
		httputil.Forbidden(w, "cannot modify system account")
	case errors.Is(err, ErrHasChildren):
		httputil.Conflict(w, "cannot delete account with children")
	case errors.Is(err, ErrHasTransactions):
		httputil.Conflict(w, "cannot delete account with transactions")
	default:
		httputil.PanicInternalError(err)
	}
}
