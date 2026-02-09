package journal

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for journal operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new journal handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// ListEntries handles listing journal entries (admin).
func (h *Handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("reference"); v != "" {
		filter.Reference = &v
	}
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
	if v := r.URL.Query().Get("customer_id"); v != "" {
		filter.CustomerID = &v
	}
	if v := r.URL.Query().Get("business_id"); v != "" {
		filter.BusinessID = &v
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

	entries, total, err := h.service.ListEntries(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// GetEntry handles getting a journal entry by ID (admin).
func (h *Handler) GetEntry(w http.ResponseWriter, r *http.Request) {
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

	entry, err := h.service.GetEntryWithLines(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, entry)
}

// GetEntryByReference handles getting a journal entry by reference (admin).
func (h *Handler) GetEntryByReference(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	entry, err := h.service.GetEntryByReference(r.Context(), reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Get lines as well
	lines, err := h.service.GetLines(r.Context(), entry.ID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	entry.Lines = lines

	httputil.Success(w, entry)
}

// GetLines handles getting lines for a journal entry (admin).
func (h *Handler) GetLines(w http.ResponseWriter, r *http.Request) {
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

	// Verify entry exists
	_, err = h.service.GetEntry(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	lines, err := h.service.GetLines(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, lines)
}

// TraceEntry handles tracing a journal entry through the system (admin).
// Shows the journal entry, GL impact, and wallet ledger entries.
func (h *Handler) TraceEntry(w http.ResponseWriter, r *http.Request) {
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

	trace, err := h.service.TraceEntry(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, trace)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "journal entry not found")
	case errors.Is(err, ErrUnbalanced):
		httputil.UnprocessableEntity(w, "journal entry not balanced")
	case errors.Is(err, ErrPostingFailed):
		httputil.InternalError(w, "posting failed")
	case errors.Is(err, ErrWalletNotFound):
		httputil.UnprocessableEntity(w, "wallet not found")
	case errors.Is(err, ErrPocketNotFound):
		httputil.UnprocessableEntity(w, "pocket not found")
	case errors.Is(err, ErrDuplicateReference):
		httputil.Conflict(w, "duplicate reference")
	case errors.Is(err, ErrInvalidLines):
		httputil.BadRequest(w, "invalid journal entry lines")
	case errors.Is(err, ErrAlreadyReversed):
		httputil.Conflict(w, "journal entry already reversed")
	default:
		httputil.PanicInternalError(err)
	}
}
