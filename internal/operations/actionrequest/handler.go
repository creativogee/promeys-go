package actionrequest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for action request operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new action request handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateRequest represents the request body for creating an action request.
type CreateRequest struct {
	RequestID       string          `json:"request_id"`
	ActionID        string          `json:"action_id"`
	Module          string          `json:"module"`
	Description     string          `json:"description"`
	RiskClass       string          `json:"risk_class"`
	TargetType      string          `json:"target_type"`
	TargetID        *string         `json:"target_id,omitempty"`
	BeforeState     json.RawMessage `json:"before_state,omitempty"`
	AfterState      json.RawMessage `json:"after_state,omitempty"`
	ReasonCode      string          `json:"reason_code"`
	ReasonText      string          `json:"reason_text"`
	SLAMinutes      int             `json:"sla_minutes"`
	StepUpVerified  bool            `json:"step_up_verified"`
}

// ApproveRequest represents the request body for approving an action request.
type ApproveRequest struct {
	StepUpVerified bool `json:"step_up_verified"`
}

// DeclineRequest represents the request body for declining an action request.
type DeclineRequest struct {
	Reason string `json:"reason"`
}

// Create handles creating a new action request.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	// Get user context from request (set by auth middleware)
	makerID := httputil.GetUserID(r.Context())
	if makerID == "" {
		httputil.Unauthorized(w, "authentication required")
		return
	}

	// Build params
	params := CreateParams{
		RequestID:       req.RequestID,
		ActionID:        req.ActionID,
		Module:          req.Module,
		Description:     req.Description,
		RiskClass:       req.RiskClass,
		MakerID:         makerID,
		MakerEmail:      r.Header.Get("X-User-Email"), // Set by auth middleware
		MakerRoles:      []string{},                   // Set by auth middleware
		StepUpVerified:  req.StepUpVerified,
		TargetType:      req.TargetType,
		TargetID:        req.TargetID,
		BeforeState:     req.BeforeState,
		AfterState:      req.AfterState,
		ReasonCode:      req.ReasonCode,
		ReasonText:      req.ReasonText,
		RequestIP:       r.RemoteAddr,
		RequestIDHeader: httputil.GetRequestID(r.Context()),
		UserAgent:       r.UserAgent(),
		SLAMinutes:      req.SLAMinutes,
	}

	actionReq, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, actionReq)
}

// Get handles getting an action request by ID.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	requestID := r.PathValue("request_id")
	if requestID == "" {
		httputil.BadRequest(w, "request_id is required")
		return
	}

	actionReq, err := h.service.Get(r.Context(), requestID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, actionReq)
}

// List handles listing action requests with filtering.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("action_id"); v != "" {
		filter.ActionID = &v
	}
	if v := r.URL.Query().Get("module"); v != "" {
		filter.Module = &v
	}
	if v := r.URL.Query().Get("maker_id"); v != "" {
		filter.MakerID = &v
	}
	if v := r.URL.Query().Get("target_type"); v != "" {
		filter.TargetType = &v
	}
	if v := r.URL.Query().Get("risk_class"); v != "" {
		filter.RiskClass = &v
	}
	if v := r.URL.Query().Get("sla_breached_only"); v == "true" {
		t := true
		filter.SLABreachedOnly = &t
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

	actionReqs, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, actionReqs, filter.Page, filter.Limit(), total)
}

// ListPendingForChecker handles listing pending requests for the current checker.
func (h *Handler) ListPendingForChecker(w http.ResponseWriter, r *http.Request) {
	// Get current user
	checkerID := httputil.GetUserID(r.Context())
	if checkerID == "" {
		httputil.Unauthorized(w, "authentication required")
		return
	}

	// Get user roles from context (set by auth middleware)
	var checkerRoles []string
	// TODO: Parse roles from context

	filter := DefaultFilter()
	filter.AssignedToRoles = checkerRoles

	actionReqs, total, err := h.service.ListPendingForChecker(r.Context(), checkerID, checkerRoles, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, actionReqs, filter.Page, filter.Limit(), total)
}

// Approve handles approving an action request.
func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {
	requestID := r.PathValue("request_id")
	if requestID == "" {
		httputil.BadRequest(w, "request_id is required")
		return
	}

	var req ApproveRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	// Get current user
	checkerID := httputil.GetUserID(r.Context())
	if checkerID == "" {
		httputil.Unauthorized(w, "authentication required")
		return
	}

	params := ApproveParams{
		RequestID:      requestID,
		CheckerID:      checkerID,
		CheckerEmail:   r.Header.Get("X-User-Email"), // Set by auth middleware
		CheckerRoles:   []string{},                   // Set by auth middleware
		StepUpVerified: req.StepUpVerified,
		DecisionIP:     r.RemoteAddr,
		UserAgent:      r.UserAgent(),
	}

	actionReq, err := h.service.Approve(r.Context(), requestID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, actionReq)
}

// Decline handles declining an action request.
func (h *Handler) Decline(w http.ResponseWriter, r *http.Request) {
	requestID := r.PathValue("request_id")
	if requestID == "" {
		httputil.BadRequest(w, "request_id is required")
		return
	}

	var req DeclineRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	// Get current user
	checkerID := httputil.GetUserID(r.Context())
	if checkerID == "" {
		httputil.Unauthorized(w, "authentication required")
		return
	}

	params := DeclineParams{
		RequestID:      requestID,
		CheckerID:      checkerID,
		CheckerEmail:   r.Header.Get("X-User-Email"), // Set by auth middleware
		CheckerRoles:   []string{},                   // Set by auth middleware
		StepUpVerified: false,                        // TODO: Look up from request
		DecisionIP:     r.RemoteAddr,
		UserAgent:      r.UserAgent(),
		DeclineReason:  req.Reason,
	}

	actionReq, err := h.service.Decline(r.Context(), requestID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, actionReq)
}

// Cancel handles cancelling an action request.
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	requestID := r.PathValue("request_id")
	if requestID == "" {
		httputil.BadRequest(w, "request_id is required")
		return
	}

	// Get current user
	makerID := httputil.GetUserID(r.Context())
	if makerID == "" {
		httputil.Unauthorized(w, "authentication required")
		return
	}

	actionReq, err := h.service.Cancel(r.Context(), requestID, makerID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, actionReq)
}

// GetSummary handles getting summary statistics.
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetSummary(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, summary)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "action request not found")
	case errors.Is(err, ErrDuplicateRequestID):
		httputil.Conflict(w, "action request with this ID already exists")
	case errors.Is(err, ErrInvalidStatus):
		httputil.BadRequest(w, "invalid action request status")
	case errors.Is(err, ErrInvalidActionID):
		httputil.BadRequest(w, "invalid action ID")
	case errors.Is(err, ErrMakerCannotBeChecker):
		httputil.Forbidden(w, "you cannot approve your own request")
	case errors.Is(err, ErrAlreadyDecided):
		httputil.Conflict(w, "action request has already been decided")
	case errors.Is(err, ErrExpired):
		httputil.Conflict(w, "action request has expired")
	case errors.Is(err, ErrCancelled):
		httputil.Conflict(w, "action request has been cancelled")
	case errors.Is(err, ErrInvalidChecker):
		httputil.Forbidden(w, "you do not have permission to review this request")
	case errors.Is(err, ErrStepUpRequired):
		httputil.Forbidden(w, "step-up authentication required")
	case errors.Is(err, ErrEffectAlreadyApplied):
		httputil.Conflict(w, "action effect has already been applied")
	default:
		httputil.PanicInternalError(err)
	}
}
