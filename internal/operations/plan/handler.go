package plan

import (
	"errors"
	"net/http"

	"go.uber.org/zap"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for plan operations.
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new plan handler.
func NewHandler(service *Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// CreatePlan handles plan creation (admin only).
func (h *Handler) CreatePlan(w http.ResponseWriter, r *http.Request) {
	var params CreatePlanParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	plan, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, plan)
}

// GetPlan handles getting a plan by ID (admin only).
func (h *Handler) GetPlan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "plan id is required")
		return
	}

	plan, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, plan)
}

// GetPlanByCode handles getting a plan by code (public).
func (h *Handler) GetPlanByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		httputil.BadRequest(w, "plan code is required")
		return
	}

	plan, err := h.service.GetByCode(r.Context(), PlanCode(code))
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, plan)
}

// ListPlans handles listing plans with filters (admin only).
func (h *Handler) ListPlans(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("type"); v != "" {
		planType := PlanType(v)
		filter.Type = &planType
	}
	if v := r.URL.Query().Get("code"); v != "" {
		code := PlanCode(v)
		filter.Code = &code
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	plans, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, plans, filter.Page, filter.Limit(), total)
}

// ListActivePlans handles listing active plans by type (public).
func (h *Handler) ListActivePlans(w http.ResponseWriter, r *http.Request) {
	planType := r.URL.Query().Get("type")
	if planType == "" {
		planType = string(PlanTypeGeoPay)
	}

	plans, err := h.service.ListActive(r.Context(), PlanType(planType))
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, plans)
}

// UpdatePlan handles updating a plan (admin only).
func (h *Handler) UpdatePlan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "plan id is required")
		return
	}

	var params UpdatePlanParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	plan, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, plan)
}

// DeletePlan handles deleting a plan (admin only).
func (h *Handler) DeletePlan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "plan id is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPlanNotFound):
		httputil.NotFound(w, "plan not found")
	case errors.Is(err, ErrPlanAlreadyExists):
		httputil.Conflict(w, "plan with this code already exists")
	case errors.Is(err, ErrPlanInUse):
		httputil.Conflict(w, "plan is in use by active subscriptions")
	default:
		httputil.PanicInternalError(err)
	}
}
