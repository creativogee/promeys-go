package risk

import (
	"errors"
	"net/http"
	"strconv"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler provides HTTP handlers for risk operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new risk handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ListRiskLimits handles listing risk limits.
// GET /api/v1/risk/limits
func (h *Handler) ListRiskLimits(w http.ResponseWriter, r *http.Request) {
	filter := DefaultLimitFilter()

	if v := r.URL.Query().Get("limit_type"); v != "" {
		lt := LimitType(v)
		filter.LimitType = &lt
	}
	if v := r.URL.Query().Get("entity_type"); v != "" {
		filter.EntityType = &v
	}
	if v := r.URL.Query().Get("entity_id"); v != "" {
		filter.EntityID = &v
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		active := v == "true"
		filter.IsActive = &active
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

	limits, total, err := h.service.ListLimits(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, limits, filter.Page, filter.Limit(), total)
}

// CreateRiskLimit handles creating a risk limit.
// POST /api/v1/risk/limits
func (h *Handler) CreateRiskLimit(w http.ResponseWriter, r *http.Request) {
	var params CreateLimitParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	limit, err := h.service.CreateLimit(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, limit)
}

// GetRiskLimit handles getting a risk limit by ID.
// GET /api/v1/risk/limits/{id}
func (h *Handler) GetRiskLimit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "risk limit id is required")
		return
	}

	limit, err := h.service.GetLimit(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, limit)
}

// UpdateRiskLimit handles updating a risk limit.
// PATCH /api/v1/risk/limits/{id}
func (h *Handler) UpdateRiskLimit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "risk limit id is required")
		return
	}

	var params UpdateLimitParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	limit, err := h.service.UpdateLimit(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, limit)
}

// DeleteRiskLimit handles deleting a risk limit.
// DELETE /api/v1/risk/limits/{id}
func (h *Handler) DeleteRiskLimit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "risk limit id is required")
		return
	}

	if err := h.service.DeleteLimit(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// GetCustomerRiskAssessment handles getting a customer's risk assessment.
// GET /api/v1/risk/customer/{id}/assessment
func (h *Handler) GetCustomerRiskAssessment(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("id")
	if customerID == "" {
		httputil.BadRequest(w, "customer id is required")
		return
	}

	assessment, err := h.service.GetCustomerAssessment(r.Context(), customerID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, assessment)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRiskLimitNotFound):
		httputil.NotFound(w, "risk limit not found")
	case errors.Is(err, ErrCustomerRiskNotFound):
		httputil.NotFound(w, "customer not found")
	case errors.Is(err, ErrRiskLimitExists):
		httputil.Conflict(w, "risk limit already exists")
	case errors.Is(err, ErrInvalidRiskLevel):
		httputil.BadRequest(w, "invalid risk level")
	case errors.Is(err, ErrInvalidLimitType):
		httputil.BadRequest(w, "invalid limit type")
	default:
		httputil.PanicInternalError(err)
	}
}
