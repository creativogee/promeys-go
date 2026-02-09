package reconciliation

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for reconciliation operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new reconciliation handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// createSessionRequest represents the request body for creating a session.
type createSessionRequest struct {
	SponsorID       int64  `json:"sponsor_id"`
	NostroAccountID int64  `json:"nostro_account_id"`
	AccountCode     string `json:"account_code"`
	PeriodStart     string `json:"period_start"`
	PeriodEnd       string `json:"period_end"`
	Country         string `json:"country"`
	Currency        string `json:"currency"`
	CreatedBy       string `json:"created_by"`
}

// manualMatchRequest represents the request body for manual matching.
type manualMatchRequest struct {
	InternalItemID int64  `json:"internal_item_id"`
	ExternalItemID int64  `json:"external_item_id"`
	MatchedBy      string `json:"matched_by"`
}

// exceptionRequest represents the request body for marking an exception.
type exceptionRequest struct {
	Reason   string `json:"reason"`
	MarkedBy string `json:"marked_by"`
}

// completeRequest represents the request body for completing a session.
type completeRequest struct {
	CompletedBy string `json:"completed_by"`
}

// approveRequest represents the request body for approving matches.
type approveRequest struct {
	ApprovedBy string `json:"approved_by"`
}

// CreateSession handles creating a new reconciliation session.
// POST /api/v1/reconciliations/sessions
func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var req createSessionRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.SponsorID == 0 {
		httputil.BadRequest(w, "sponsor_id is required")
		return
	}
	if req.NostroAccountID == 0 {
		httputil.BadRequest(w, "nostro_account_id is required")
		return
	}
	if req.AccountCode == "" {
		httputil.BadRequest(w, "account_code is required")
		return
	}
	if req.CreatedBy == "" {
		httputil.BadRequest(w, "created_by is required")
		return
	}

	periodStart, err := time.Parse("2006-01-02", req.PeriodStart)
	if err != nil {
		httputil.BadRequest(w, "invalid period_start format, use YYYY-MM-DD")
		return
	}

	periodEnd, err := time.Parse("2006-01-02", req.PeriodEnd)
	if err != nil {
		httputil.BadRequest(w, "invalid period_end format, use YYYY-MM-DD")
		return
	}

	if req.Currency == "" {
		req.Currency = "NGN"
	}
	if req.Country == "" {
		req.Country = "NG"
	}

	params := CreateSessionParams{
		SponsorID:       req.SponsorID,
		NostroAccountID: req.NostroAccountID,
		AccountCode:     req.AccountCode,
		PeriodStart:     periodStart,
		PeriodEnd:       periodEnd,
		Country:         req.Country,
		Currency:        req.Currency,
		CreatedBy:       req.CreatedBy,
	}

	session, err := h.service.CreateSession(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, session)
}

// ListSessions handles listing reconciliation sessions.
// GET /api/v1/reconciliations/sessions
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	filter := DefaultSessionFilter()
	h.parseSessionFilterParams(r, &filter)

	sessions, total, err := h.service.ListSessions(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, sessions, filter.Page, filter.Limit(), total)
}

// GetSession handles getting a reconciliation session by ID.
// GET /api/v1/reconciliations/sessions/{id}
func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	session, err := h.service.GetSession(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, session)
}

// ImportInternalTransactions handles importing internal transactions.
// POST /api/v1/reconciliations/sessions/{id}/import
func (h *Handler) ImportInternalTransactions(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	count, err := h.service.ImportInternalTransactions(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]any{
		"message": "internal transactions imported",
		"count":   count,
	})
}

// ImportExternalTransactions handles importing external statement entries.
// POST /api/v1/reconciliations/sessions/{id}/import-external
func (h *Handler) ImportExternalTransactions(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	count, err := h.service.ImportExternalTransactions(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]any{
		"message": "external transactions imported",
		"count":   count,
	})
}

// RunAutoMatch handles running auto-match on a session.
// POST /api/v1/reconciliations/sessions/{id}/auto-match
func (h *Handler) RunAutoMatch(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	matches, err := h.service.RunAutoMatch(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]any{
		"message": "auto-match completed",
		"matches": len(matches),
		"results": matches,
	})
}

// CompleteSession handles completing a reconciliation session.
// POST /api/v1/reconciliations/sessions/{id}/complete
func (h *Handler) CompleteSession(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	var req completeRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.CompletedBy == "" {
		httputil.BadRequest(w, "completed_by is required")
		return
	}

	if err := h.service.CompleteSession(r.Context(), id, req.CompletedBy); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "session completed"})
}

// CancelSession handles cancelling a reconciliation session.
// POST /api/v1/reconciliations/sessions/{id}/cancel
func (h *Handler) CancelSession(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	if err := h.service.CancelSession(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "session cancelled"})
}

// ListItems handles listing reconciliation items for a session.
// GET /api/v1/reconciliations/sessions/{id}/items
func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	filter := DefaultItemFilter()
	h.parseItemFilterParams(r, &filter)

	items, total, err := h.service.ListItems(r.Context(), id, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, items, filter.Page, filter.Limit(), total)
}

// ManualMatch handles manually matching two items.
// POST /api/v1/reconciliations/sessions/{id}/items/match
func (h *Handler) ManualMatch(w http.ResponseWriter, r *http.Request) {
	var req manualMatchRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.InternalItemID == 0 || req.ExternalItemID == 0 {
		httputil.BadRequest(w, "internal_item_id and external_item_id are required")
		return
	}
	if req.MatchedBy == "" {
		httputil.BadRequest(w, "matched_by is required")
		return
	}

	params := ManualMatchParams{
		InternalItemID: req.InternalItemID,
		ExternalItemID: req.ExternalItemID,
		MatchedBy:      req.MatchedBy,
	}

	if err := h.service.ManualMatch(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "items matched"})
}

// UnmatchItem handles unmatching an item.
// POST /api/v1/reconciliations/items/{id}/unmatch
func (h *Handler) UnmatchItem(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseItemID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid item ID")
		return
	}

	if err := h.service.UnmatchItem(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "item unmatched"})
}

// MarkException handles marking an item as exception.
// POST /api/v1/reconciliations/items/{id}/exception
func (h *Handler) MarkException(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseItemID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid item ID")
		return
	}

	var req exceptionRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Reason == "" {
		httputil.BadRequest(w, "reason is required")
		return
	}

	params := ExceptionParams{
		ItemID:   id,
		Reason:   req.Reason,
		MarkedBy: req.MarkedBy,
	}

	if err := h.service.MarkException(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "item marked as exception"})
}

// ApproveMatches handles approving all matches in a session.
// POST /api/v1/reconciliations/sessions/{id}/approve
func (h *Handler) ApproveMatches(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	var req approveRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.ApprovedBy == "" {
		httputil.BadRequest(w, "approved_by is required")
		return
	}

	if err := h.service.ApproveMatches(r.Context(), id, req.ApprovedBy); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "matches approved"})
}

// GetSummary handles getting reconciliation summary for a session.
// GET /api/v1/reconciliations/sessions/{id}/summary
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseSessionID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid session ID")
		return
	}

	summary, err := h.service.GetSummary(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, summary)
}

// Helper methods

func (h *Handler) parseSessionID(r *http.Request) (int64, error) {
	idStr := r.PathValue("id")
	return strconv.ParseInt(idStr, 10, 64)
}

func (h *Handler) parseItemID(r *http.Request) (int64, error) {
	idStr := r.PathValue("id")
	return strconv.ParseInt(idStr, 10, 64)
}

func (h *Handler) parseSessionFilterParams(r *http.Request, filter *SessionFilter) {
	if v := r.URL.Query().Get("sponsor_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.SponsorID = &id
		}
	}
	if v := r.URL.Query().Get("nostro_account_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.NostroAccountID = &id
		}
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := SessionStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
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

func (h *Handler) parseItemFilterParams(r *http.Request, filter *ItemFilter) {
	if v := r.URL.Query().Get("source"); v != "" {
		source := ItemSource(v)
		filter.Source = &source
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := ItemStatus(v)
		filter.Status = &status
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
	case errors.Is(err, ErrSessionNotFound):
		httputil.NotFound(w, "reconciliation session not found")
	case errors.Is(err, ErrItemNotFound):
		httputil.NotFound(w, "reconciliation item not found")
	case errors.Is(err, ErrAlreadyMatched):
		httputil.Conflict(w, "item is already matched")
	case errors.Is(err, ErrAlreadyCompleted):
		httputil.Conflict(w, "reconciliation session is already completed")
	case errors.Is(err, ErrApprovalRequired):
		httputil.Conflict(w, "reconciliation session must be approved before completion")
	case errors.Is(err, ErrInvalidDateRange):
		httputil.BadRequest(w, "invalid date range")
	case errors.Is(err, ErrItemSourceMismatch):
		httputil.BadRequest(w, "cannot match items of the same source")
	case errors.Is(err, ErrCrossSessionMatch):
		httputil.BadRequest(w, "cannot match items from different sessions")
	case errors.Is(err, ErrSessionImmutable):
		httputil.Conflict(w, "reconciliation session is immutable")
	case errors.Is(err, ErrInvalidItemTransition):
		httputil.Conflict(w, "invalid reconciliation item transition")
	case errors.Is(err, ErrNoItemsToReconcile):
		httputil.BadRequest(w, "no items to reconcile")
	case errors.Is(err, ErrInvalidImportFile):
		httputil.BadRequest(w, "invalid import file format")
	case errors.Is(err, ErrNostroAccountNotFound):
		httputil.NotFound(w, "nostro account not found")
	default:
		httputil.PanicInternalError(err)
	}
}
