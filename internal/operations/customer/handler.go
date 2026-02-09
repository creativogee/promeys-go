package customer

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for customer operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new customer handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Register handles customer registration.
//
// @Summary      Register a new customer
// @Description  Creates a new customer account. Phone number must be in E.164 format (e.g. +2348012345678). Country must be a two-letter ISO 3166-1 alpha-2 code.
// @Tags         customers
// @Accept       json
// @Produce      json
// @Param        body  body      CreateParams  true  "Registration payload"
// @Success      201   {object}  httputil.Response{data=Customer}
// @Failure      400   {object}  httputil.Response  "Validation error"
// @Failure      409   {object}  httputil.Response  "Email, phone number, BVN, NIN, or external ID already in use"
// @Failure      500   {object}  httputil.Response
// @Router       /api/v1/customers/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	customer, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, customer)
}

// GetMe handles getting the current customer's profile.
//
// @Summary      Get current customer profile
// @Description  Returns the profile of the authenticated customer.
// @Tags         customers
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  httputil.Response{data=Customer}
// @Failure      401  {object}  httputil.Response  "Missing or invalid token"
// @Failure      404  {object}  httputil.Response  "Customer not found"
// @Failure      500  {object}  httputil.Response
// @Router       /api/v1/customers/me [get]
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	customer, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, customer)
}

// UpdateMe handles updating the current customer's profile.
//
// @Summary      Update current customer profile
// @Description  Updates first name, last name, email, or metadata for the authenticated customer. All fields are optional.
// @Tags         customers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      UpdateParams  true  "Fields to update"
// @Success      200   {object}  httputil.Response{data=Customer}
// @Failure      400   {object}  httputil.Response  "Validation error"
// @Failure      401   {object}  httputil.Response  "Missing or invalid token"
// @Failure      409   {object}  httputil.Response  "Email already in use"
// @Failure      500   {object}  httputil.Response
// @Router       /api/v1/customers/me [patch]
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

	customer, err := h.service.Update(r.Context(), userID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, customer)
}

// GetByID handles getting a customer by ID (admin endpoint).
//
// @Summary      Get customer by ID
// @Description  Returns a customer by their ID. Requires the customer:get permission.
// @Tags         customers
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Customer ID"
// @Success      200  {object}  httputil.Response{data=Customer}
// @Failure      401  {object}  httputil.Response  "Missing or invalid token"
// @Failure      403  {object}  httputil.Response  "Insufficient permissions"
// @Failure      404  {object}  httputil.Response  "Customer not found"
// @Failure      500  {object}  httputil.Response
// @Router       /api/v1/customers/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	customer, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, customer)
}

// List handles listing customers (admin endpoint).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	// Parse query parameters
	if v := r.URL.Query().Get("business_id"); v != "" {
		filter.BusinessID = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("kyc_level"); v != "" {
		if level, err := strconv.Atoi(v); err == nil {
			filter.KYCLevel = &level
		}
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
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

	customers, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, customers, filter.Page, filter.Limit(), total)
}

// GetCustomerWallets handles getting wallets for a customer (admin).
func (h *Handler) GetCustomerWallets(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	wallets, err := h.service.GetCustomerWallets(r.Context(), customerID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, wallets)
}

// GetCustomerActivities handles getting activities for a customer (admin).
func (h *Handler) GetCustomerActivities(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	filter := DefaultActivityFilter()
	if v := r.URL.Query().Get("activity_type"); v != "" {
		filter.ActivityType = &v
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

	activities, total, err := h.service.GetCustomerActivities(r.Context(), customerID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, activities, filter.Page, filter.Limit(), total)
}

// GetCustomerTransactions handles getting transactions for a customer (admin).
func (h *Handler) GetCustomerTransactions(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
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

	transactions, total, err := h.service.GetCustomerTransactions(r.Context(), customerID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// GetCustomer360 handles GET /api/v1/admin/customers/{id}/360 (lifetime settled transaction aggregates).
func (h *Handler) GetCustomer360(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	stats, err := h.service.GetCustomer360(r.Context(), customerID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, stats)
}

// GetKYCStatus handles getting KYC status for a customer.
func (h *Handler) GetKYCStatus(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	status, err := h.service.GetKYCStatus(r.Context(), customerID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, status)
}

// GetKYCPendingSummary handles getting summary of pending KYC verifications.
func (h *Handler) GetKYCPendingSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetKYCPendingSummary(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, summary)
}

// RequestDocuments handles requesting documents from a customer for KYC.
func (h *Handler) RequestDocuments(w http.ResponseWriter, r *http.Request) {
	var params RequestDocumentsParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	if err := h.service.RequestDocuments(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "documents requested"})
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "customer not found")
	case errors.Is(err, ErrEmailExists):
		httputil.Conflict(w, "email already exists")
	case errors.Is(err, ErrPhoneExists):
		httputil.Conflict(w, "phone number already exists")
	case errors.Is(err, ErrBVNExists):
		httputil.Conflict(w, "BVN already registered")
	case errors.Is(err, ErrNINExists):
		httputil.Conflict(w, "NIN already registered")
	case errors.Is(err, ErrExternalIDExists):
		httputil.Conflict(w, "external ID already exists")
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
