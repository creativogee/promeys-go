package subscription

import (
	"errors"
	"net/http"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for subscription operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new subscription handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Subscribe handles subscription creation.
func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	// Only businesses can subscribe
	if userType != "business" {
		httputil.Forbidden(w, "only businesses can create subscriptions")
		return
	}

	var params SubscribeParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Set business from auth context
	params.BusinessID = userID

	subscription, err := h.service.Subscribe(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, subscription)
}

// GetSubscription handles getting a subscription by ID.
func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can access subscriptions")
		return
	}

	subscriptionID := r.PathValue("id")
	if subscriptionID == "" {
		httputil.BadRequest(w, "subscription id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), subscriptionID, userID); err != nil {
		h.handleError(w, err)
		return
	}

	subscription, err := h.service.Get(r.Context(), subscriptionID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, subscription)
}

// ListSubscriptions handles listing subscriptions for a business.
func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can access subscriptions")
		return
	}

	filter := DefaultSubscriptionFilter()
	filter.BusinessID = &userID

	if v := r.URL.Query().Get("type"); v != "" {
		subType := SubscriptionType(v)
		filter.Type = &subType
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := SubscriptionStatus(v)
		filter.Status = &status
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	subscriptions, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, subscriptions, filter.Page, filter.Limit(), total)
}

// UpdateSubscription handles updating a subscription.
func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can update subscriptions")
		return
	}

	subscriptionID := r.PathValue("id")
	if subscriptionID == "" {
		httputil.BadRequest(w, "subscription id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), subscriptionID, userID); err != nil {
		h.handleError(w, err)
		return
	}

	var params UpdateSubscriptionParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	subscription, err := h.service.Update(r.Context(), subscriptionID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, subscription)
}

// CancelSubscription handles subscription cancellation.
func (h *Handler) CancelSubscription(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can cancel subscriptions")
		return
	}

	subscriptionID := r.PathValue("id")
	if subscriptionID == "" {
		httputil.BadRequest(w, "subscription id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), subscriptionID, userID); err != nil {
		h.handleError(w, err)
		return
	}

	subscription, err := h.service.Cancel(r.Context(), subscriptionID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, subscription)
}

// GetInvoiceEstimate handles getting an invoice estimate for a subscription.
func (h *Handler) GetInvoiceEstimate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can access invoice estimates")
		return
	}

	subscriptionID := r.PathValue("id")
	if subscriptionID == "" {
		httputil.BadRequest(w, "subscription id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), subscriptionID, userID); err != nil {
		h.handleError(w, err)
		return
	}

	subscription, err := h.service.Get(r.Context(), subscriptionID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	estimate, err := h.service.EstimateInvoice(r.Context(), subscription)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, estimate)
}

// GetInvoice handles getting an invoice by ID.
func (h *Handler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can access invoices")
		return
	}

	invoiceID := r.PathValue("id")
	if invoiceID == "" {
		httputil.BadRequest(w, "invoice id is required")
		return
	}

	invoice, err := h.service.GetInvoice(r.Context(), invoiceID, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, invoice)
}

// ListInvoices handles listing invoices for a business.
func (h *Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can access invoices")
		return
	}

	filter := DefaultInvoiceFilter()
	filter.BusinessID = &userID

	if v := r.URL.Query().Get("subscription_id"); v != "" {
		filter.SubscriptionID = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := InvoiceStatus(v)
		filter.Status = &status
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

	invoices, total, err := h.service.ListInvoices(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, invoices, filter.Page, filter.Limit(), total)
}

// GetUpcomingInvoice returns the upcoming invoice preview for the business's active subscription.
// Query param: type (e.g. geopay) - defaults to geopay if not specified.
func (h *Handler) GetUpcomingInvoice(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "business" {
		httputil.Forbidden(w, "only businesses can access invoice previews")
		return
	}

	subType := SubscriptionType(r.URL.Query().Get("type"))
	if subType == "" {
		subType = SubscriptionTypeGeoPay
	}

	subscription, err := h.service.GetByBusiness(r.Context(), userID, subType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	estimate, err := h.service.EstimateInvoice(r.Context(), subscription)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, estimate)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSubscriptionNotFound):
		httputil.NotFound(w, "subscription not found")
	case errors.Is(err, ErrSubscriptionAlreadyExists):
		httputil.Conflict(w, "active subscription already exists")
	case errors.Is(err, ErrSubscriptionInactive):
		httputil.BadRequest(w, "subscription is not active")
	case errors.Is(err, ErrInvoiceNotFound):
		httputil.NotFound(w, "invoice not found")
	case errors.Is(err, ErrInsufficientKYBLevel):
		httputil.BadRequest(w, "insufficient KYB level for this feature")
	case errors.Is(err, ErrInvalidBillingCycle):
		httputil.BadRequest(w, "invalid billing cycle")
	case errors.Is(err, ErrBusinessNotActive):
		httputil.BadRequest(w, "business must be active")
	case errors.Is(err, ErrPolygonNotFound):
		httputil.BadRequest(w, "polygon not found")
	case errors.Is(err, ErrUnauthorized):
		httputil.NotFound(w, "subscription not found")
	default:
		httputil.PanicInternalError(err)
	}
}
