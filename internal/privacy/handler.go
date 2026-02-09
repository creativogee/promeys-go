package privacy

import (
	"errors"
	"net/http"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler provides HTTP handlers for privacy/NDPR operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new privacy handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ListDSRRequests handles listing DSR requests.
// GET /api/v1/privacy/dsr
func (h *Handler) ListDSRRequests(w http.ResponseWriter, r *http.Request) {
	filter := DefaultDSRFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("request_type"); v != "" {
		filter.RequestType = &v
	}
	if v := r.URL.Query().Get("priority"); v != "" {
		filter.Priority = &v
	}
	if v := r.URL.Query().Get("assigned_to"); v != "" {
		filter.AssignedTo = &v
	}
	if v := r.URL.Query().Get("customer_id"); v != "" {
		filter.CustomerID = &v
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

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	dsrs, total, err := h.service.ListDSRRequests(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, dsrs, filter.Page, filter.Limit(), total)
}

// GetDSRRequest handles getting a DSR request by ID.
// GET /api/v1/privacy/dsr/{id}
func (h *Handler) GetDSRRequest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "dsr id is required")
		return
	}

	dsr, err := h.service.GetDSRRequest(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, dsr)
}

// CreateDSR handles creating a new DSR request.
// POST /api/v1/privacy/dsr
func (h *Handler) CreateDSR(w http.ResponseWriter, r *http.Request) {
	var params CreateDSRParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	ipAddress := r.RemoteAddr
	params.IPAddress = &ipAddress

	dsr, err := h.service.CreateDSR(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, dsr)
}

// AssignDSR handles assigning a DSR request.
// POST /api/v1/privacy/dsr/{id}/assign
func (h *Handler) AssignDSR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "dsr id is required")
		return
	}

	var req struct {
		AssignedTo string `json:"assigned_to"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := AssignDSRParams{
		DSRID:      id,
		AssignedTo: req.AssignedTo,
	}

	dsr, err := h.service.AssignDSR(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, dsr)
}

// FulfillDSR handles fulfilling a DSR request.
// POST /api/v1/privacy/dsr/{id}/fulfill
func (h *Handler) FulfillDSR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "dsr id is required")
		return
	}

	var req struct {
		Resolution string  `json:"resolution"`
		ExportURL  *string `json:"export_url,omitempty"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	params := FulfillDSRParams{
		DSRID:      id,
		Resolution: req.Resolution,
		ExportURL:  req.ExportURL,
		ResolvedBy: userID,
	}

	dsr, err := h.service.FulfillDSR(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, dsr)
}

// GetDashboardStats handles getting NDPR dashboard statistics.
// GET /api/v1/privacy/stats
func (h *Handler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetDashboardStats(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, stats)
}

// ListConsents handles listing consent records for a customer.
// GET /api/v1/privacy/consents/{customer_id}
func (h *Handler) ListConsents(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("customer_id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	consents, err := h.service.ListConsents(r.Context(), customerID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, consents)
}

// UpdateConsent handles updating a customer's consent.
// POST /api/v1/privacy/consents/{customer_id}/{consent_type}
func (h *Handler) UpdateConsent(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("customer_id")
	consentType := r.PathValue("consent_type")
	if customerID == "" || consentType == "" {
		httputil.BadRequest(w, "customer id and consent type are required")
		return
	}

	var req struct {
		Granted             bool   `json:"granted"`
		Version             string `json:"version"`
		PolicyURI           string `json:"policy_uri"`
		PolicyContentSHA256 string `json:"policy_content_sha256"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	ipAddress := r.RemoteAddr

	consent, err := h.service.UpdateConsent(r.Context(), customerID, consentType, UpdateConsentParams{
		Granted:             req.Granted,
		Version:             req.Version,
		PolicyURI:           req.PolicyURI,
		PolicyContentSHA256: req.PolicyContentSHA256,
	}, &ipAddress)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, consent)
}

// CreateDataBreach handles creating a new data breach record.
// POST /api/v1/privacy/data-breaches
func (h *Handler) CreateDataBreach(w http.ResponseWriter, r *http.Request) {
	var params CreateDataBreachParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	breach, err := h.service.CreateDataBreach(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, breach)
}

// GetDataBreach handles getting a data breach by ID.
// GET /api/v1/privacy/data-breaches/{id}
func (h *Handler) GetDataBreach(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "breach id is required")
		return
	}

	breach, err := h.service.GetDataBreach(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, breach)
}

// ListDataBreaches handles listing data breaches.
// GET /api/v1/privacy/data-breaches
func (h *Handler) ListDataBreaches(w http.ResponseWriter, r *http.Request) {
	page := httputil.QueryParamInt(r, "page", 1)
	perPage := httputil.QueryParamInt(r, "per_page", 20)

	breaches, total, err := h.service.ListDataBreaches(r.Context(), page, perPage)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, breaches, page, perPage, total)
}

// ReportToNDPC handles reporting a data breach to NDPC.
// POST /api/v1/privacy/data-breaches/{id}/report-ndpc
func (h *Handler) ReportToNDPC(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "breach id is required")
		return
	}

	breach, err := h.service.ReportToNDPC(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, breach)
}

// ReportToCustomers handles reporting a data breach to affected customers.
// POST /api/v1/privacy/data-breaches/{id}/report-customers
func (h *Handler) ReportToCustomers(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "breach id is required")
		return
	}

	breach, err := h.service.ReportToCustomers(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, breach)
}

// GetPublishedPrivacyPolicy returns the configured pointer to the immutable policy document (object storage).
// GET /api/v1/privacy/privacy-policy
func (h *Handler) GetPublishedPrivacyPolicy(w http.ResponseWriter, r *http.Request) {
	httputil.Success(w, h.service.PublishedPolicy())
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrDSRNotFound):
		httputil.NotFound(w, "dsr request not found")
	case errors.Is(err, ErrDataBreachNotFound):
		httputil.NotFound(w, "data breach not found")
	case errors.Is(err, ErrConsentNotFound):
		httputil.NotFound(w, "consent record not found")
	case errors.Is(err, ErrInvalidDSRType):
		httputil.BadRequest(w, "invalid dsr type")
	case errors.Is(err, ErrInvalidDSRStatus):
		httputil.BadRequest(w, "invalid dsr status")
	case errors.Is(err, ErrDSRAlreadyFulfilled):
		httputil.BadRequest(w, "dsr already fulfilled")
	case errors.Is(err, ErrUnauthorizedAction):
		httputil.Forbidden(w, "unauthorized action")
	default:
		httputil.PanicInternalError(err)
	}
}
