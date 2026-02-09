package posting

import (
	"errors"
	"net/http"
	"strconv"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for posting rule operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new posting handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// ListRules handles listing posting rules (admin).
func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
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

	rules, total, err := h.service.ListRules(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, rules, filter.Page, filter.Limit(), total)
}

// GetRule handles getting a posting rule by ID (admin).
func (h *Handler) GetRule(w http.ResponseWriter, r *http.Request) {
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

	rule, err := h.service.GetRule(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rule)
}

// CreateRule handles creating a posting rule (admin).
func (h *Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	rule, err := h.service.CreateRule(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, rule)
}

// UpdateRule handles updating a posting rule (admin).
func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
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

	rule, err := h.service.UpdateRule(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rule)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRuleNotFound):
		httputil.NotFound(w, "posting rule not found")
	case errors.Is(err, ErrNoActiveRule):
		httputil.NotFound(w, "no active posting rule found")
	case errors.Is(err, ErrInvalidConfig):
		httputil.BadRequest(w, "invalid posting rule configuration")
	case errors.Is(err, ErrDuplicateTransactionType):
		httputil.Conflict(w, "posting rule for transaction type already exists")
	case errors.Is(err, ErrTemplateEvaluation):
		httputil.InternalError(w, "template evaluation failed")
	case errors.Is(err, ErrMissingAccountCode):
		httputil.BadRequest(w, "missing account code")
	default:
		httputil.PanicInternalError(err)
	}
}
