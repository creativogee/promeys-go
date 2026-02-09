package ledger

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for ledger operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new ledger handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// ListGL handles listing General Ledger entries (admin).
func (h *Handler) ListGL(w http.ResponseWriter, r *http.Request) {
	filter := DefaultGLFilter()

	if v := r.URL.Query().Get("account_code"); v != "" {
		filter.AccountCode = &v
	}
	if v := r.URL.Query().Get("account_type"); v != "" {
		filter.AccountType = &v
	}
	if v := r.URL.Query().Get("account_class"); v != "" {
		filter.AccountClass = &v
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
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

	entries, total, err := h.service.ListGL(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// GetGLAccount handles getting a GL account by code (admin).
func (h *Handler) GetGLAccount(w http.ResponseWriter, r *http.Request) {
	accountCode := r.PathValue("code")
	if accountCode == "" {
		httputil.BadRequest(w, "account code is required")
		return
	}

	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	entry, err := h.service.GetGLByAccountCodeAndCurrency(r.Context(), accountCode, currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, entry)
}

// GetTrialBalance handles getting a trial balance report (admin).
func (h *Handler) GetTrialBalance(w http.ResponseWriter, r *http.Request) {
	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	tb, err := h.service.GetTrialBalance(r.Context(), currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, tb)
}

// GetBalanceSheet handles getting a balance sheet report (admin).
func (h *Handler) GetBalanceSheet(w http.ResponseWriter, r *http.Request) {
	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	bs, err := h.service.GetBalanceSheet(r.Context(), currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, bs)
}

// GetIncomeStatement handles getting an income statement report (admin).
func (h *Handler) GetIncomeStatement(w http.ResponseWriter, r *http.Request) {
	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	// Default to current month
	now := time.Now()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0).Add(-time.Second)

	if v := r.URL.Query().Get("period_start"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			periodStart = t
		}
	}
	if v := r.URL.Query().Get("period_end"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			periodEnd = t
		}
	}

	is, err := h.service.GetIncomeStatement(r.Context(), currency, periodStart, periodEnd)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, is)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrAccountNotFound):
		httputil.NotFound(w, "GL account not found")
	case errors.Is(err, ErrInvalidAccountCode):
		httputil.BadRequest(w, "invalid account code")
	case errors.Is(err, ErrInvalidCurrency):
		httputil.BadRequest(w, "invalid currency")
	case errors.Is(err, ErrInvalidPeriod):
		httputil.BadRequest(w, "invalid reporting period")
	default:
		httputil.PanicInternalError(err)
	}
}
