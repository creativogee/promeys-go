package pocket

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/promeys/promeys-go/internal/operations/notification"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for pocket operations.
type Handler struct {
	service         *Service
	notificationSvc *notification.Service
	outbox          notification.OutboxAppender
}

// NewHandler creates a new pocket handler.
func NewHandler(service *Service, notificationSvc *notification.Service, outbox notification.OutboxAppender) *Handler {
	return &Handler{
		service:         service,
		notificationSvc: notificationSvc,
		outbox:          outbox,
	}
}

// Create handles creating a pocket.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req struct {
		Name        string  `json:"name" validate:"required"`
		Currency    string  `json:"currency"`
		Description *string `json:"description,omitempty"`
	}

	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Currency == "" {
		req.Currency = "NGN" // Default currency
	}

	pocket, err := h.service.Create(r.Context(), CreateParams{
		CustomerID:  userID,
		PocketName:  req.Name,
		Currency:    req.Currency,
		Description: req.Description,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, pocket)
}

// List handles listing customer's pockets.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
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

	pockets, total, err := h.service.ListByCustomer(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, pockets, filter.Page, filter.Limit(), total)
}

// Get handles getting a pocket by ID.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	pocket, err := h.service.GetByIDAndCustomer(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, pocket)
}

// Update handles updating a pocket.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	pocket, err := h.service.Update(r.Context(), id, userID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, pocket)
}

// GetBalance handles getting a pocket's balance.
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	balance, err := h.service.GetBalance(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, balance)
}

// Fund handles funding a pocket.
func (h *Handler) Fund(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	var params FundParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	if params.Amount.IsZero() || params.Amount.IsNegative() {
		httputil.BadRequest(w, "amount must be positive")
		return
	}

	res, err := h.service.Fund(r.Context(), id, userID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if h.notificationSvc != nil && h.outbox != nil && res != nil {
		_ = EnqueuePocketFundingSuccessPush(r.Context(), h.notificationSvc, h.outbox, &PocketFundingNotifParams{
			Reference:          res.Reference,
			Amount:             res.Amount,
			Currency:           res.Currency,
			Country:            "NG",
			PocketName:         res.PocketName,
			PocketBalanceAfter: res.PocketBalanceAfter,
			WalletBalanceAfter: res.WalletBalanceAfter,
			CustomerID:         res.CustomerID,
			Narration:          res.Narration,
		})
	}

	httputil.Success(w, map[string]string{"message": "pocket funded successfully"})
}

// Withdraw handles withdrawing from a pocket.
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	var params WithdrawParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	if params.Amount.IsZero() || params.Amount.IsNegative() {
		httputil.BadRequest(w, "amount must be positive")
		return
	}

	res, err := h.service.Withdraw(r.Context(), id, userID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if h.notificationSvc != nil && h.outbox != nil && res != nil {
		_ = EnqueuePocketWithdrawalSuccessPush(r.Context(), h.notificationSvc, h.outbox, &PocketWithdrawalNotifParams{
			Reference:          res.Reference,
			Amount:             res.Amount,
			Currency:           res.Currency,
			Country:            "NG",
			PocketName:         res.PocketName,
			PocketBalanceAfter: res.PocketBalanceAfter,
			WalletBalanceAfter: res.WalletBalanceAfter,
			CustomerID:         res.CustomerID,
			Narration:          res.Narration,
		})
	}

	httputil.Success(w, map[string]string{"message": "withdrawal successful"})
}

// Close handles closing a pocket.
func (h *Handler) Close(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	err = h.service.Close(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "pocket closed successfully"})
}

// Delete handles deleting a pocket.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	err = h.service.Delete(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// GetLedger handles getting ledger entries for a pocket.
func (h *Handler) GetLedger(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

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

	filter := DefaultLedgerFilter()
	if v := r.URL.Query().Get("transaction_type"); v != "" {
		tt := TransactionType(v)
		filter.TransactionType = &tt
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

	entries, total, err := h.service.GetLedger(r.Context(), id, userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "pocket not found")
	case errors.Is(err, ErrAlreadyExists):
		httputil.Conflict(w, "pocket with this name already exists")
	case errors.Is(err, ErrInsufficientBalance):
		httputil.UnprocessableEntity(w, "insufficient pocket balance")
	case errors.Is(err, ErrPocketClosed):
		httputil.Forbidden(w, "pocket is closed")
	case errors.Is(err, ErrPocketDeleted):
		httputil.NotFound(w, "pocket not found")
	case errors.Is(err, ErrInvalidAmount):
		httputil.BadRequest(w, "invalid amount")
	case errors.Is(err, ErrWalletNotFound):
		httputil.UnprocessableEntity(w, "wallet not found")
	case errors.Is(err, ErrPostingFailed):
		httputil.InternalError(w, "transaction failed")
	case errors.Is(err, ErrHasBalance):
		httputil.UnprocessableEntity(w, "cannot delete pocket with balance")
	default:
		httputil.PanicInternalError(err)
	}
}
