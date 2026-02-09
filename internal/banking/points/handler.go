package points

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for points operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new points handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// redeemRequest represents the request body for redeeming points.
type redeemRequest struct {
	Points    decimal.Decimal `json:"points"`
	Narration *string         `json:"narration,omitempty"`
}

// adjustRequest represents the request body for adjusting points (admin).
type adjustRequest struct {
	OwnerID     string          `json:"owner_id"`
	OwnerType   string          `json:"owner_type"`
	Points      decimal.Decimal `json:"points"`
	Description string          `json:"description"`
	AdjustedBy  string          `json:"adjusted_by"`
}

// createRuleRequest represents the request body for creating an earn rule.
type createRuleRequest struct {
	Name            string           `json:"name"`
	Description     *string          `json:"description,omitempty"`
	TransactionType string           `json:"transaction_type"`
	PointsAmount    decimal.Decimal  `json:"points_amount"`
	Multiplier      decimal.Decimal  `json:"multiplier"`
	MinAmount       *decimal.Decimal `json:"min_amount,omitempty"`
	MaxAmount       *decimal.Decimal `json:"max_amount,omitempty"`
	StartsAt        *time.Time       `json:"starts_at,omitempty"`
	EndsAt          *time.Time       `json:"ends_at,omitempty"`
}

// updateRuleRequest represents the request body for updating an earn rule.
type updateRuleRequest struct {
	Name         *string          `json:"name,omitempty"`
	Description  *string          `json:"description,omitempty"`
	PointsAmount *decimal.Decimal `json:"points_amount,omitempty"`
	Multiplier   *decimal.Decimal `json:"multiplier,omitempty"`
	MinAmount    *decimal.Decimal `json:"min_amount,omitempty"`
	MaxAmount    *decimal.Decimal `json:"max_amount,omitempty"`
	IsActive     *bool            `json:"is_active,omitempty"`
	StartsAt     *time.Time       `json:"starts_at,omitempty"`
	EndsAt       *time.Time       `json:"ends_at,omitempty"`
}

// Customer endpoints

// GetCustomerBalance handles getting a customer's points balance.
// GET /api/v1/customers/points/balance
func (h *Handler) GetCustomerBalance(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	balance, err := h.service.GetCustomerBalance(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrBalanceNotFound) {
			// Return zero balance if not found
			httputil.Success(w, &PointsBalance{
				OwnerID:        userID,
				OwnerType:      OwnerTypeCustomer,
				CurrentBalance: decimal.Zero,
			})
			return
		}
		h.handleError(w, err)
		return
	}

	httputil.Success(w, balance)
}

// ListCustomerTransactions handles listing a customer's points transactions.
// GET /api/v1/customers/points/transactions
func (h *Handler) ListCustomerTransactions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultTransactionFilter()
	h.parseTransactionFilterParams(r, &filter)

	transactions, total, err := h.service.ListCustomerTransactions(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// RedeemCustomerPoints handles redeeming points for a customer.
// POST /api/v1/customers/points/redeem
func (h *Handler) RedeemCustomerPoints(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req redeemRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Points.LessThanOrEqual(decimal.Zero) {
		httputil.BadRequest(w, "points must be greater than zero")
		return
	}

	params := RedeemParams{
		OwnerID:   userID,
		OwnerType: OwnerTypeCustomer,
		Points:    req.Points,
		Narration: req.Narration,
	}

	txn, err := h.service.Redeem(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, txn)
}

// Business endpoints

// GetBusinessBalance handles getting a business's points balance.
// GET /api/v1/businesses/points/balance
func (h *Handler) GetBusinessBalance(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	balance, err := h.service.GetBusinessBalance(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrBalanceNotFound) {
			// Return zero balance if not found
			httputil.Success(w, &PointsBalance{
				OwnerID:        userID,
				OwnerType:      OwnerTypeBusiness,
				CurrentBalance: decimal.Zero,
			})
			return
		}
		h.handleError(w, err)
		return
	}

	httputil.Success(w, balance)
}

// ListBusinessTransactions handles listing a business's points transactions.
// GET /api/v1/businesses/points/transactions
func (h *Handler) ListBusinessTransactions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultTransactionFilter()
	h.parseTransactionFilterParams(r, &filter)

	transactions, total, err := h.service.ListBusinessTransactions(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, transactions, filter.Page, filter.Limit(), total)
}

// RedeemBusinessPoints handles redeeming points for a business.
// POST /api/v1/businesses/points/redeem
func (h *Handler) RedeemBusinessPoints(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req redeemRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Points.LessThanOrEqual(decimal.Zero) {
		httputil.BadRequest(w, "points must be greater than zero")
		return
	}

	params := RedeemParams{
		OwnerID:   userID,
		OwnerType: OwnerTypeBusiness,
		Points:    req.Points,
		Narration: req.Narration,
	}

	txn, err := h.service.Redeem(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, txn)
}

// Admin endpoints

// AdjustPoints handles adjusting points for any owner (admin).
// POST /api/v1/points/adjust
func (h *Handler) AdjustPoints(w http.ResponseWriter, r *http.Request) {
	var req adjustRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.OwnerID == "" {
		httputil.BadRequest(w, "owner_id is required")
		return
	}
	if req.OwnerType == "" {
		httputil.BadRequest(w, "owner_type is required")
		return
	}
	if req.Description == "" {
		httputil.BadRequest(w, "description is required")
		return
	}
	if req.AdjustedBy == "" {
		httputil.BadRequest(w, "adjusted_by is required")
		return
	}

	ownerType := OwnerType(req.OwnerType)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	params := AdjustParams{
		OwnerID:     req.OwnerID,
		OwnerType:   ownerType,
		Points:      req.Points,
		Description: req.Description,
		AdjustedBy:  req.AdjustedBy,
	}

	txn, err := h.service.Adjust(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, txn)
}

// CreateRule handles creating a new earn rule (admin).
// POST /api/v1/points/rules
func (h *Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var req createRuleRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Name == "" {
		httputil.BadRequest(w, "name is required")
		return
	}
	if req.TransactionType == "" {
		httputil.BadRequest(w, "transaction_type is required")
		return
	}

	params := CreateRuleParams{
		Name:            req.Name,
		Description:     req.Description,
		TransactionType: req.TransactionType,
		PointsAmount:    req.PointsAmount,
		Multiplier:      req.Multiplier,
		MinAmount:       req.MinAmount,
		MaxAmount:       req.MaxAmount,
		StartsAt:        req.StartsAt,
		EndsAt:          req.EndsAt,
	}

	rule, err := h.service.CreateRule(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, rule)
}

// ListRules handles listing earn rules (admin).
// GET /api/v1/points/rules
func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	filter := DefaultRuleFilter()
	h.parseRuleFilterParams(r, &filter)

	rules, total, err := h.service.ListRules(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, rules, filter.Page, filter.Limit(), total)
}

// GetRule handles getting an earn rule by ID (admin).
// GET /api/v1/points/rules/{id}
func (h *Handler) GetRule(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid rule ID")
		return
	}

	rule, err := h.service.GetRule(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rule)
}

// UpdateRule handles updating an earn rule (admin).
// PATCH /api/v1/points/rules/{id}
func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid rule ID")
		return
	}

	var req updateRuleRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := UpdateRuleParams{
		Name:         req.Name,
		Description:  req.Description,
		PointsAmount: req.PointsAmount,
		Multiplier:   req.Multiplier,
		MinAmount:    req.MinAmount,
		MaxAmount:    req.MaxAmount,
		IsActive:     req.IsActive,
		StartsAt:     req.StartsAt,
		EndsAt:       req.EndsAt,
	}

	rule, err := h.service.UpdateRule(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rule)
}

// Helper methods

func (h *Handler) parseTransactionFilterParams(r *http.Request, filter *TransactionFilter) {
	if v := r.URL.Query().Get("type"); v != "" {
		txnType := TransactionType(v)
		filter.Type = &txnType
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
}

func (h *Handler) parseRuleFilterParams(r *http.Request, filter *RuleFilter) {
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
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInsufficientPoints):
		httputil.UnprocessableEntity(w, "insufficient points balance")
	case errors.Is(err, ErrRuleNotFound):
		httputil.NotFound(w, "earn rule not found")
	case errors.Is(err, ErrBalanceNotFound):
		httputil.NotFound(w, "points balance not found")
	case errors.Is(err, ErrTransactionNotFound):
		httputil.NotFound(w, "points transaction not found")
	case errors.Is(err, ErrInvalidOwnerType):
		httputil.BadRequest(w, "invalid owner type")
	case errors.Is(err, ErrInvalidPointsAmount):
		httputil.BadRequest(w, "invalid points amount")
	case errors.Is(err, ErrRuleInactive):
		httputil.Conflict(w, "earn rule is inactive")
	case errors.Is(err, ErrRuleExpired):
		httputil.Conflict(w, "earn rule has expired")
	case errors.Is(err, ErrSubscriptionNotFound):
		httputil.NotFound(w, "no active subscription found")
	case errors.Is(err, ErrSubscriptionInactive):
		httputil.Conflict(w, "subscription is not active")
	default:
		httputil.PanicInternalError(err)
	}
}
