package funding

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for funding operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new funding handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// --- Customer Handlers ---

// InitiateCustomerFunding handles initiating funding for a customer.
func (h *Handler) InitiateCustomerFunding(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req struct {
		Amount          string  `json:"amount" validate:"required"`
		FundingMethodID string  `json:"funding_method_id" validate:"required"`
		ConsumerRef     *string `json:"consumer_reference,omitempty"`
	}

	if !httputil.BindRequest(w, r, &req) {
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		httputil.BadRequest(w, "invalid amount format")
		return
	}

	params := InitiateParams{
		CustomerID:        &userID,
		Amount:            amount,
		FundingMethodID:   req.FundingMethodID,
		ConsumerReference: req.ConsumerRef,
	}

	result, err := h.service.Initiate(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, result)
}

// GetCustomerFundingDetails handles getting funding details for a customer.
func (h *Handler) GetCustomerFundingDetails(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	details, err := h.service.GetFundingDetails(r.Context(), reference, userID, "customer")
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, details)
}

// GetCustomerFundingStatus handles getting funding status for a customer.
func (h *Handler) GetCustomerFundingStatus(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	status, err := h.service.GetFundingStatus(r.Context(), reference, userID, "customer")
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, status)
}

// ListCustomerMethods handles listing funding methods for a customer.
func (h *Handler) ListCustomerMethods(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	methods, err := h.service.ListMethods(r.Context(), userID, "customer")
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, methods)
}

// CreateCustomerMethod handles creating a funding method for a customer.
func (h *Handler) CreateCustomerMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateMethodParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.CustomerID = &userID

	method, err := h.service.CreateMethod(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, method)
}

// DeleteCustomerMethod handles deactivating a funding method for a customer.
func (h *Handler) DeleteCustomerMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.DeactivateMethod(r.Context(), id, userID, "customer"); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// SetDefaultCustomerMethod handles setting a funding method as default for a customer.
func (h *Handler) SetDefaultCustomerMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.SetDefaultMethod(r.Context(), id, userID, "customer"); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "funding method set as default"})
}

// --- Business Handlers ---

// InitiateBusinessFunding handles initiating funding for a business.
func (h *Handler) InitiateBusinessFunding(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req struct {
		Amount          string  `json:"amount" validate:"required"`
		FundingMethodID string  `json:"funding_method_id" validate:"required"`
		ConsumerRef     *string `json:"consumer_reference,omitempty"`
	}

	if !httputil.BindRequest(w, r, &req) {
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		httputil.BadRequest(w, "invalid amount format")
		return
	}

	params := InitiateParams{
		BusinessID:        &userID,
		Amount:            amount,
		FundingMethodID:   req.FundingMethodID,
		ConsumerReference: req.ConsumerRef,
	}

	result, err := h.service.Initiate(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, result)
}

// GetBusinessFundingDetails handles getting funding details for a business.
func (h *Handler) GetBusinessFundingDetails(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	details, err := h.service.GetFundingDetails(r.Context(), reference, userID, "business")
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, details)
}

// GetBusinessFundingStatus handles getting funding status for a business.
func (h *Handler) GetBusinessFundingStatus(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	status, err := h.service.GetFundingStatus(r.Context(), reference, userID, "business")
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, status)
}

// SettleFunding posts the settlement journal entry and marks the funding transaction completed.
// Used by webhooks or internal processes when payment is confirmed.
func (h *Handler) SettleFunding(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	result, err := h.service.SettleFunding(r.Context(), reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, result)
}

// ListBusinessMethods handles listing funding methods for a business.
func (h *Handler) ListBusinessMethods(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	methods, err := h.service.ListMethods(r.Context(), userID, "business")
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, methods)
}

// CreateBusinessMethod handles creating a funding method for a business.
func (h *Handler) CreateBusinessMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateMethodParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.BusinessID = &userID

	method, err := h.service.CreateMethod(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, method)
}

// DeleteBusinessMethod handles deactivating a funding method for a business.
func (h *Handler) DeleteBusinessMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.DeactivateMethod(r.Context(), id, userID, "business"); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// SetDefaultBusinessMethod handles setting a funding method as default for a business.
func (h *Handler) SetDefaultBusinessMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.SetDefaultMethod(r.Context(), id, userID, "business"); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "funding method set as default"})
}

// --- SSE Streaming Handlers ---

// StreamCustomerFundingStatus handles SSE streaming of funding status updates for a customer.
// Clients connect via EventSource and receive real-time status updates for a specific funding reference.
func (h *Handler) StreamCustomerFundingStatus(w http.ResponseWriter, r *http.Request) {
	h.streamFundingStatus(w, r, "customer")
}

// StreamBusinessFundingStatus handles SSE streaming of funding status updates for a business.
func (h *Handler) StreamBusinessFundingStatus(w http.ResponseWriter, r *http.Request) {
	h.streamFundingStatus(w, r, "business")
}

// streamFundingStatus is the shared implementation for SSE funding status streaming.
func (h *Handler) streamFundingStatus(w http.ResponseWriter, r *http.Request, ownerType string) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	// Validate ownership and get initial status
	initialStatus, err := h.service.GetFundingStatus(r.Context(), reference, userID, ownerType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	// Flush headers immediately
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	flusher := http.NewResponseController(w)

	// Send initial connected event with current status
	if err := h.writeSSEEvent(w, "connected", reference, map[string]interface{}{
		"message":  "SSE connection established",
		"reference": reference,
		"status":   initialStatus.Status,
		"timestamp": time.Now().UTC(),
	}); err != nil {
		return
	}
	flusher.Flush()

	// If already in a terminal state, send final event and close
	if isTerminalStatus(initialStatus.Status) {
		data, _ := json.Marshal(initialStatus)
		h.writeSSEEvent(w, "status_update", reference, data)
		flusher.Flush()
		return
	}

	// Set up tickers
	heartbeatTicker := time.NewTicker(30 * time.Second)
	defer heartbeatTicker.Stop()

	pollTicker := time.NewTicker(2 * time.Second)
	defer pollTicker.Stop()

	lastStatus := initialStatus.Status

	// Stream loop
	for {
		select {
		case <-r.Context().Done():
			return // Client disconnected

		case <-heartbeatTicker.C:
			if _, err := fmt.Fprintf(w, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()

		case <-pollTicker.C:
			status, err := h.service.GetFundingStatus(r.Context(), reference, userID, ownerType)
			if err != nil {
				// Log error but continue polling
				continue
			}

			// Only emit if status changed
			if status.Status != lastStatus {
				data, err := json.Marshal(status)
				if err != nil {
					continue
				}

				eventType := "status_update"
				if isTerminalStatus(status.Status) {
					eventType = string(status.Status) // "settled", "failed", etc.
				}

				if err := h.writeSSEEvent(w, eventType, reference, data); err != nil {
					return
				}
				flusher.Flush()

				lastStatus = status.Status

				// Exit if terminal status reached
				if isTerminalStatus(status.Status) {
					return
				}
			}
		}
	}
}

// isTerminalStatus returns true if the funding status is terminal (no more updates expected).
func isTerminalStatus(status Status) bool {
	switch status {
	case StatusSettled, StatusFailed, StatusReversed, StatusExpired:
		return true
	default:
		return false
	}
}

// writeSSEEvent writes a properly formatted SSE event to the response.
func (h *Handler) writeSSEEvent(w http.ResponseWriter, eventType, eventID string, data interface{}) error {
	if eventID != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", eventID); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(w, "event: %s\n", eventType); err != nil {
		return err
	}

	switch d := data.(type) {
	case []byte:
		if _, err := fmt.Fprintf(w, "data: %s\n", d); err != nil {
			return err
		}
	case string:
		if _, err := fmt.Fprintf(w, "data: %s\n", d); err != nil {
			return err
		}
	default:
		jsonData, err := json.Marshal(d)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "data: %s\n", jsonData); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprint(w, "\n"); err != nil {
		return err
	}

	return nil
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrMethodNotFound):
		httputil.NotFound(w, "funding method not found")
	case errors.Is(err, ErrFundingMethodRequired):
		httputil.BadRequest(w, "funding_method_id is required")
	case errors.Is(err, ErrMethodInactive):
		httputil.UnprocessableEntity(w, "funding method is inactive")
	case errors.Is(err, ErrMethodExpired):
		httputil.UnprocessableEntity(w, "funding method has expired")
	case errors.Is(err, ErrDuplicateMethod):
		httputil.Conflict(w, "duplicate funding method")
	case errors.Is(err, ErrInvalidAmount):
		httputil.BadRequest(w, "invalid funding amount")
	case errors.Is(err, ErrInvalidChannel):
		httputil.BadRequest(w, "invalid or unsupported funding channel")
	case errors.Is(err, ErrInvalidCurrency):
		httputil.BadRequest(w, "invalid currency")
	case errors.Is(err, ErrWalletNotFound):
		httputil.NotFound(w, "wallet not found")
	case errors.Is(err, ErrFundingNotFound):
		httputil.NotFound(w, "funding request not found")
	case errors.Is(err, ErrFundingAlreadyCompleted):
		httputil.Conflict(w, "funding request already completed")
	case errors.Is(err, ErrFundingAlreadyFailed):
		httputil.Conflict(w, "funding request already failed")
	case errors.Is(err, ErrOwnerMismatch):
		httputil.Forbidden(w, "funding resource does not belong to you")
	case errors.Is(err, ErrMandateRequired):
		httputil.UnprocessableEntity(w, "mandate required for bank account funding")
	case errors.Is(err, ErrDuplicateTransaction):
		httputil.Conflict(w, "transaction with same reference already exists")
	case errors.Is(err, ErrProviderUnavailable):
		httputil.ServiceUnavailable(w, "payment provider unavailable")
	case errors.Is(err, ErrVerificationFailed):
		httputil.UnprocessableEntity(w, "funding verification failed")
	case errors.Is(err, ErrKYCLimitExceeded):
		httputil.UnprocessableEntity(w, "limits exceeded. Please complete KYC.")
	default:
		httputil.PanicInternalError(err)
	}
}
