package polygon

import (
	"errors"
	"net/http"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for polygon operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new polygon handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CreatePolygon handles creating a polygon.
func (h *Handler) CreatePolygon(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.BusinessID = userID

	polygon, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, polygon)
}

// GetPolygon handles getting a polygon by ID.
func (h *Handler) GetPolygon(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "polygon id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID); err != nil {
		h.handleError(w, err)
		return
	}

	polygon, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, polygon)
}

// GetMyPolygon handles getting the current business's polygon.
func (h *Handler) GetMyPolygon(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	polygon, err := h.service.GetByBusiness(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, polygon)
}

// ListPolygons handles listing polygons.
func (h *Handler) ListPolygons(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	filter.BusinessID = &userID

	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	polygons, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, polygons, filter.Page, filter.Limit(), total)
}

// UpdatePolygon handles updating a polygon (creates approval request).
func (h *Handler) UpdatePolygon(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "polygon id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID); err != nil {
		h.handleError(w, err)
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	approval, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]interface{}{
		"message":  "polygon update submitted for approval",
		"approval": approval,
	})
}

// DeletePolygon handles deleting a polygon.
func (h *Handler) DeletePolygon(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "polygon id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID); err != nil {
		h.handleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// RequestVerification handles requesting physical verification.
func (h *Handler) RequestVerification(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params struct {
		PolygonID       string     `json:"polygon_id" validate:"required"`
		PreferredDate   *time.Time `json:"preferred_date,omitempty"`
		ContactPhone    string     `json:"contact_phone" validate:"required"`
		AdditionalNotes *string    `json:"additional_notes,omitempty"`
	}
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), params.PolygonID, userID); err != nil {
		h.handleError(w, err)
		return
	}

	request, err := h.service.RequestVerification(r.Context(), RequestVerificationParams{
		PolygonID:       params.PolygonID,
		BusinessID:      userID,
		PreferredDate:   params.PreferredDate,
		ContactPhone:    params.ContactPhone,
		AdditionalNotes: params.AdditionalNotes,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, request)
}

// ListVerifications handles listing verification requests.
// Business users see only their own requests; admin users with polygon list permission see all (with optional filters).
func (h *Handler) ListVerifications(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultVerificationRequestFilter()

	if userType == "business" {
		filter.BusinessID = &userID
	} else if userType == "admin" {
		if v := r.URL.Query().Get("business_id"); v != "" {
			filter.BusinessID = &v
		}
		if v := r.URL.Query().Get("polygon_id"); v != "" {
			filter.PolygonID = &v
		}
		if v := r.URL.Query().Get("status"); v != "" {
			status := VerificationRequestStatus(v)
			filter.Status = &status
		}
		if v := r.URL.Query().Get("agent_id"); v != "" {
			filter.AgentID = &v
		}
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	requests, total, err := h.service.ListVerificationRequests(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, requests, filter.Page, filter.Limit(), total)
}

// ListApprovals handles listing approvals (admin).
func (h *Handler) ListApprovals(w http.ResponseWriter, r *http.Request) {
	filter := DefaultApprovalFilter()

	if v := r.URL.Query().Get("business_id"); v != "" {
		filter.BusinessID = &v
	}
	if v := r.URL.Query().Get("polygon_id"); v != "" {
		filter.PolygonID = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := ApprovalStatus(v)
		filter.Status = &status
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	approvals, total, err := h.service.ListApprovals(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, approvals, filter.Page, filter.Limit(), total)
}

// GetApproval handles getting an approval by ID (admin).
func (h *Handler) GetApproval(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "approval id is required")
		return
	}

	approval, err := h.service.GetApproval(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, approval)
}

// ProcessApproval handles processing an approval (admin).
func (h *Handler) ProcessApproval(w http.ResponseWriter, r *http.Request) {
	adminID := httputil.GetUserID(r.Context())
	if adminID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "approval id is required")
		return
	}

	var params struct {
		Approved        bool    `json:"approved"`
		RejectionReason *string `json:"rejection_reason,omitempty"`
	}
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	approval, err := h.service.ProcessApproval(r.Context(), ProcessApprovalParams{
		ApprovalID:      id,
		Approved:        params.Approved,
		RejectionReason: params.RejectionReason,
		ApprovedBy:      adminID,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, approval)
}

// AssignVerificationAgent handles assigning an agent to a verification request (admin).
func (h *Handler) AssignVerificationAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "request id is required")
		return
	}

	var params struct {
		AgentID     string    `json:"agent_id" validate:"required"`
		ScheduledAt time.Time `json:"scheduled_at" validate:"required"`
	}
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	if err := h.service.AssignVerificationAgent(r.Context(), AssignAgentParams{
		RequestID:   id,
		AgentID:     params.AgentID,
		ScheduledAt: params.ScheduledAt,
	}); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "agent assigned"})
}

// SubmitVerification handles submitting verification results (admin/agent).
func (h *Handler) SubmitVerification(w http.ResponseWriter, r *http.Request) {
	agentID := httputil.GetUserID(r.Context())
	if agentID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "request id is required")
		return
	}

	var params SubmitVerificationParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.RequestID = id
	params.VerifiedBy = agentID

	verification, err := h.service.SubmitVerification(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, verification)
}

// CreatePricingConfig handles creating a pricing config (admin).
func (h *Handler) CreatePricingConfig(w http.ResponseWriter, r *http.Request) {
	var params CreatePricingConfigParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	config, err := h.service.CreatePricingConfig(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, config)
}

// ListPricingConfigs handles listing pricing configs (admin).
func (h *Handler) ListPricingConfigs(w http.ResponseWriter, r *http.Request) {
	filter := DefaultPricingConfigFilter()

	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}
	if v := r.URL.Query().Get("tier_name"); v != "" {
		filter.TierName = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	configs, total, err := h.service.ListPricingConfigs(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, configs, filter.Page, filter.Limit(), total)
}

// GetPricingConfig handles getting a pricing config by ID (admin).
func (h *Handler) GetPricingConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "pricing config id is required")
		return
	}

	config, err := h.service.GetPricingConfig(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, config)
}

// UpdatePricingConfig handles updating a pricing config (admin).
func (h *Handler) UpdatePricingConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "pricing config id is required")
		return
	}

	var params UpdatePricingConfigParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	config, err := h.service.UpdatePricingConfig(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, config)
}

// DeactivatePricingConfig handles deactivating a pricing config (admin).
func (h *Handler) DeactivatePricingConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "pricing config id is required")
		return
	}

	if err := h.service.DeactivatePricingConfig(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPolygonNotFound):
		httputil.NotFound(w, "polygon not found")
	case errors.Is(err, ErrPolygonAlreadyExists):
		httputil.Conflict(w, "polygon already exists for this business")
	case errors.Is(err, ErrInvalidGeometry):
		httputil.BadRequest(w, "invalid polygon geometry")
	case errors.Is(err, ErrPolygonOverlap):
		httputil.Conflict(w, "polygon overlaps with existing polygon")
	case errors.Is(err, ErrApprovalNotFound):
		httputil.NotFound(w, "approval not found")
	case errors.Is(err, ErrApprovalAlreadyProcessed):
		httputil.Conflict(w, "approval already processed")
	case errors.Is(err, ErrVerificationNotFound):
		httputil.NotFound(w, "verification request not found")
	case errors.Is(err, ErrVerificationAlreadyCompleted):
		httputil.Conflict(w, "verification already completed")
	case errors.Is(err, ErrPricingConfigNotFound):
		httputil.NotFound(w, "pricing config not found")
	case errors.Is(err, ErrUnauthorized):
		httputil.NotFound(w, "polygon not found")
	case errors.Is(err, ErrAreaExceedsMax):
		httputil.BadRequest(w, "polygon area cannot exceed 100,000 square meters")
	case errors.Is(err, ErrAreaBelowMin):
		httputil.BadRequest(w, "polygon area below minimum required")
	case errors.Is(err, ErrPendingApprovalExists):
		httputil.Conflict(w, "pending approval already exists for this polygon")
	default:
		httputil.PanicInternalError(err)
	}
}
