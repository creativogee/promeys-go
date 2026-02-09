package exchange

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for exchange rate operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new exchange rate handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Create handles creating a new exchange rate.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Validate required fields
	if params.Country == "" {
		httputil.BadRequest(w, "country is required")
		return
	}
	if len(params.Country) != 2 {
		httputil.BadRequest(w, "country must be 2 characters")
		return
	}
	if params.BaseCurrency == "" {
		httputil.BadRequest(w, "base_currency is required")
		return
	}
	if len(params.BaseCurrency) != 3 {
		httputil.BadRequest(w, "base_currency must be 3 characters")
		return
	}
	if params.TargetCurrency == "" {
		httputil.BadRequest(w, "target_currency is required")
		return
	}
	if len(params.TargetCurrency) != 3 {
		httputil.BadRequest(w, "target_currency must be 3 characters")
		return
	}
	if params.RateDate.IsZero() {
		httputil.BadRequest(w, "rate_date is required")
		return
	}

	rate, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, rate)
}

// GetByID handles getting an exchange rate by ID.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	rate, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rate)
}

// GetLatestRate handles getting the latest exchange rate.
func (h *Handler) GetLatestRate(w http.ResponseWriter, r *http.Request) {
	country := r.URL.Query().Get("country")
	if country == "" {
		httputil.BadRequest(w, "country is required")
		return
	}

	baseCurrency := r.URL.Query().Get("base_currency")
	if baseCurrency == "" {
		httputil.BadRequest(w, "base_currency is required")
		return
	}

	targetCurrency := r.URL.Query().Get("target_currency")
	if targetCurrency == "" {
		httputil.BadRequest(w, "target_currency is required")
		return
	}

	rate, err := h.service.GetLatestRate(r.Context(), country, baseCurrency, targetCurrency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rate)
}

// List handles listing exchange rates.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter := h.parseFilter(r)

	rates, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, rates, filter.Page, filter.Limit(), total)
}

// Update handles updating an exchange rate.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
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

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	rate, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rate)
}

// Delete handles deleting an exchange rate.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// parseFilter parses filter parameters from the request.
func (h *Handler) parseFilter(r *http.Request) Filter {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}
	if v := r.URL.Query().Get("base_currency"); v != "" {
		filter.BaseCurrency = &v
	}
	if v := r.URL.Query().Get("target_currency"); v != "" {
		filter.TargetCurrency = &v
	}
	if v := r.URL.Query().Get("from_date"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			filter.FromDate = &t
		}
	}
	if v := r.URL.Query().Get("to_date"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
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

	return filter
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "exchange rate not found")
	case errors.Is(err, ErrDuplicateRate):
		httputil.Conflict(w, "duplicate exchange rate for date and currency pair")
	case errors.Is(err, ErrInvalidRate):
		httputil.BadRequest(w, "invalid exchange rate value")
	case errors.Is(err, ErrInvalidCurrency):
		httputil.BadRequest(w, "invalid currency code")
	case errors.Is(err, ErrInvalidCountry):
		httputil.BadRequest(w, "invalid country code")
	default:
		httputil.PanicInternalError(err)
	}
}
