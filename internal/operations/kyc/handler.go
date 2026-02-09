package kyc

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for KYC operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new KYC handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetStatus handles getting the current KYC status.
func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	status, err := h.service.GetStatus(r.Context(), userID, userType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, status)
}

// GetTierRequirements handles getting requirements for a specific tier.
func (h *Handler) GetTierRequirements(w http.ResponseWriter, r *http.Request) {
	tierStr := r.PathValue("tier")
	if tierStr == "" {
		httputil.BadRequest(w, "tier is required")
		return
	}

	tier, err := strconv.Atoi(tierStr)
	if err != nil {
		httputil.BadRequest(w, "tier must be a number")
		return
	}

	requirements, err := h.service.GetTierRequirements(r.Context(), tier)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Convert requirements to display format
	reqInfos := make([]RequirementInfo, len(requirements.Requirements))
	for i, req := range requirements.Requirements {
		reqInfos[i] = GetRequirementInfo(req)
	}

	response := map[string]interface{}{
		"tier": requirements.Tier,
		"limits": map[string]interface{}{
			"daily_deposit_limit":      requirements.DailyDepositLimit,
			"daily_withdrawal_limit":   requirements.DailyWithdrawalLimit,
			"cumulative_balance_limit": requirements.CumulativeBalanceLimit,
			"token_redemption_limit":   requirements.TokenRedemptionLimit,
		},
		"requirements": reqInfos,
		"description":  requirements.Description,
	}

	httputil.Success(w, response)
}

// SubmitKYC handles KYC data submission.
func (h *Handler) SubmitKYC(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "customer" {
		httputil.Forbidden(w, "only customers can submit KYC data")
		return
	}

	var params SubmitKYCParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Extract IP and User-Agent
	ipAddress := getClientIP(r)
	userAgent := r.UserAgent()

	if err := h.service.SubmitKYC(r.Context(), userID, params, ipAddress, &userAgent); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{
		"message": "KYC data submitted successfully",
	})
}

// SubmitConsent handles consent submission.
func (h *Handler) SubmitConsent(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "customer" {
		httputil.Forbidden(w, "only customers can submit consent")
		return
	}

	var params SubmitConsentParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Extract IP
	ipAddress := getClientIP(r)

	if err := h.service.SubmitConsent(r.Context(), userID, params, ipAddress); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{
		"message": "Consent recorded successfully",
	})
}

// GetDailyLimits handles getting daily transaction limits.
func (h *Handler) GetDailyLimits(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	limits, err := h.service.GetDailyLimits(r.Context(), userID, userType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, limits)
}

// GetKYCReviewQueue handles getting the KYC review queue for admin users.
// GET /api/v1/kyc/review-queue
func (h *Handler) GetKYCReviewQueue(w http.ResponseWriter, r *http.Request) {
	filter := DefaultReviewFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("priority"); v != "" {
		filter.Priority = &v
	}
	if v := r.URL.Query().Get("tier_requested"); v != "" {
		filter.TierRequested = &v
	}
	if v := r.URL.Query().Get("assigned_to"); v != "" {
		filter.AssignedTo = &v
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

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	reviews, total, err := h.service.ListKYCReviews(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, reviews, filter.Page, filter.Limit(), total)
}

// GetKYCReview handles getting a specific KYC review.
// GET /api/v1/kyc/review-queue/{id}
func (h *Handler) GetKYCReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "review id is required")
		return
	}

	review, err := h.service.GetKYCReview(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, review)
}

// AssignKYCReview handles assigning a KYC review to an admin.
// POST /api/v1/kyc/review-queue/{id}/assign
func (h *Handler) AssignKYCReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "review id is required")
		return
	}

	var req struct {
		AssignedTo string `json:"assigned_to"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	review, err := h.service.AssignKYCReview(r.Context(), id, req.AssignedTo)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, review)
}

// ApproveKYC handles approving a KYC review.
// POST /api/v1/kyc/review-queue/{id}/approve
func (h *Handler) ApproveKYC(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "review id is required")
		return
	}

	var req struct {
		Tier     int    `json:"tier"`
		Comments string `json:"comments"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	adminID := httputil.GetUserID(r.Context())

	review, err := h.service.ApproveKYC(r.Context(), id, adminID, req.Tier, req.Comments)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, review)
}

// RejectKYC handles rejecting a KYC review.
// POST /api/v1/kyc/review-queue/{id}/reject
func (h *Handler) RejectKYC(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "review id is required")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	adminID := httputil.GetUserID(r.Context())

	review, err := h.service.RejectKYC(r.Context(), id, adminID, req.Reason)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, review)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidTier):
		httputil.BadRequest(w, "invalid KYC tier")
	case errors.Is(err, ErrBVNAlreadyExists):
		httputil.Conflict(w, "BVN already registered")
	case errors.Is(err, ErrNINAlreadyExists):
		httputil.Conflict(w, "NIN already registered")
	case errors.Is(err, ErrKYCDataRequired):
		httputil.BadRequest(w, "at least one KYC field must be provided")
	case errors.Is(err, ErrTransactionLimitExceeded):
		httputil.UnprocessableEntity(w, "transaction limit exceeded")
	case errors.Is(err, ErrCustomerNotFound):
		httputil.NotFound(w, "customer not found")
	case errors.Is(err, ErrBusinessNotFound):
		httputil.NotFound(w, "business not found")
	default:
		httputil.PanicInternalError(err)
	}
}

// getClientIP extracts the client IP from the request.
func getClientIP(r *http.Request) *string {
	// Check X-Forwarded-For header first (for proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// X-Forwarded-For can contain multiple IPs, use the first one
		ip := forwarded
		for i, c := range forwarded {
			if c == ',' {
				ip = forwarded[:i]
				break
			}
		}
		return &ip
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return &realIP
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	for i := len(ip) - 1; i >= 0; i-- {
		if ip[i] == ':' {
			ip = ip[:i]
			break
		}
	}

	return &ip
}
