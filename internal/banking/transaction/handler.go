package transaction

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for transaction operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new transaction handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// ListCustomerTransactions handles listing transactions for a customer.
func (h *Handler) ListCustomerTransactions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := h.parseFilter(r)

	transactions, total, err := h.service.ListBySender(r.Context(), userID, OwnerTypeCustomer, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// ListBusinessTransactions handles listing transactions for a business.
func (h *Handler) ListBusinessTransactions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := h.parseFilter(r)

	transactions, total, err := h.service.ListBySender(r.Context(), userID, OwnerTypeBusiness, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// GetCustomerTransaction handles getting a customer's transaction by reference.
func (h *Handler) GetCustomerTransaction(w http.ResponseWriter, r *http.Request) {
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

	tx, err := h.service.GetByReference(r.Context(), reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if tx.SenderID != userID && (tx.RecipientID == nil || *tx.RecipientID != userID) {
		httputil.NotFound(w, "transaction not found")
		return
	}

	httputil.Success(w, tx)
}

// GetBusinessTransaction handles getting a business's transaction by reference.
func (h *Handler) GetBusinessTransaction(w http.ResponseWriter, r *http.Request) {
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

	tx, err := h.service.GetByReference(r.Context(), reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if tx.SenderID != userID && (tx.RecipientID == nil || *tx.RecipientID != userID) {
		httputil.NotFound(w, "transaction not found")
		return
	}

	httputil.Success(w, tx)
}

// GetTransactionHistory handles getting the history of a transaction.
func (h *Handler) GetTransactionHistory(w http.ResponseWriter, r *http.Request) {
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

	tx, err := h.service.GetByReference(r.Context(), reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if tx.SenderID != userID && (tx.RecipientID == nil || *tx.RecipientID != userID) {
		httputil.NotFound(w, "transaction not found")
		return
	}

	history, err := h.service.GetHistory(r.Context(), tx.Reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, history)
}

// parseFilter parses filter parameters from the request.
func (h *Handler) parseFilter(r *http.Request) Filter {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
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
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	// Counterparty filter: with ListBySender, restricts to transfers where the other party is this id
	// (outbound: recipient_id matches; used by app "thread" with a business/customer).
	if v := r.URL.Query().Get("recipient_id"); v != "" {
		filter.RecipientID = &v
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
	if v := r.URL.Query().Get("include_satellites"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			filter.IncludeSatellites = b
		}
	}

	return filter
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "transaction not found")
	case errors.Is(err, ErrDuplicateReference):
		httputil.Conflict(w, "duplicate transaction reference")
	case errors.Is(err, ErrInvalidStatus):
		httputil.UnprocessableEntity(w, "invalid status transition")
	case errors.Is(err, ErrAlreadyCompleted):
		httputil.Conflict(w, "transaction already completed")
	case errors.Is(err, ErrAlreadyFailed):
		httputil.Conflict(w, "transaction already failed")
	case errors.Is(err, ErrAlreadyReversed):
		httputil.Conflict(w, "transaction already reversed")
	case errors.Is(err, ErrInvalidAmount):
		httputil.BadRequest(w, "invalid transaction amount")
	default:
		httputil.PanicInternalError(err)
	}
}

// ListAllTransactions handles listing all transactions (admin use).
func (h *Handler) ListAllTransactions(w http.ResponseWriter, r *http.Request) {
	filter := DefaultAdminFilter()

	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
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
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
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

	transactions, total, err := h.service.ListAll(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// GetTodayTransactionCount handles getting today's transaction count and amount.
func (h *Handler) GetTodayTransactionCount(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetTodayCount(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, result)
}
