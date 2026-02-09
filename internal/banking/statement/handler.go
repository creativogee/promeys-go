package statement

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/promeys/promeys-go/internal/operations/notification"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for statement operations.
type Handler struct {
	service *Service
	outbox  notification.OutboxAppender
}

// NewHandler creates a new statement handler. outbox may be nil to skip document/email pipeline enqueue.
func NewHandler(service *Service, outbox notification.OutboxAppender) *Handler {
	return &Handler{
		service: service,
		outbox:  outbox,
	}
}

// generateRequest represents the request body for generating a statement.
type generateRequest struct {
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	Currency    string `json:"currency"`
	Format      string `json:"format,omitempty"`
}

// GenerateCustomerStatement handles generating a statement for a customer.
// POST /api/v1/customers/statements/generate
func (h *Handler) GenerateCustomerStatement(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req generateRequest
	if !httputil.BindRequest(w, r, &req) {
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

	format := StatementFormatPDF
	if req.Format != "" {
		format = StatementFormat(req.Format)
	}

	requestedBy := userID
	params := GenerateParams{
		OwnerID:     userID,
		OwnerType:   OwnerTypeCustomer,
		Currency:    req.Currency,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		Format:      format,
		RequestedBy: &requestedBy,
	}

	detail, err := h.service.Generate(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.enqueueStatementDocument(r.Context(), detail, OwnerTypeCustomer)

	httputil.Created(w, detail)
}

// ListCustomerStatements handles listing statements for a customer.
// GET /api/v1/customers/statements
func (h *Handler) ListCustomerStatements(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	h.parseFilterParams(r, &filter)

	statements, total, err := h.service.ListCustomerStatements(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, statements, filter.Page, filter.Limit(), total)
}

// GetCustomerStatement handles getting a customer's statement.
// GET /api/v1/customers/statements/{id}
func (h *Handler) GetCustomerStatement(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid statement ID")
		return
	}

	stmt, err := h.service.GetStatement(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if stmt.OwnerID != userID {
		httputil.NotFound(w, "statement not found")
		return
	}

	httputil.Success(w, stmt)
}

// GetCustomerStatementLines handles getting a customer's statement lines.
// GET /api/v1/customers/statements/{id}/lines
func (h *Handler) GetCustomerStatementLines(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid statement ID")
		return
	}

	// First verify ownership
	stmt, err := h.service.GetStatement(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if stmt.OwnerID != userID {
		httputil.NotFound(w, "statement not found")
		return
	}

	lines, err := h.service.GetStatementLines(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, lines)
}

// GetCustomerStatementDetail handles getting a customer's statement with lines.
// GET /api/v1/customers/statements/{id}/detail
func (h *Handler) GetCustomerStatementDetail(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid statement ID")
		return
	}

	detail, err := h.service.GetStatementDetail(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if detail.Statement.OwnerID != userID {
		httputil.NotFound(w, "statement not found")
		return
	}

	httputil.Success(w, detail)
}

// GenerateBusinessStatement handles generating a statement for a business.
// POST /api/v1/businesses/statements/generate
func (h *Handler) GenerateBusinessStatement(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req generateRequest
	if !httputil.BindRequest(w, r, &req) {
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

	format := StatementFormatPDF
	if req.Format != "" {
		format = StatementFormat(req.Format)
	}

	requestedBy := userID
	params := GenerateParams{
		OwnerID:     userID,
		OwnerType:   OwnerTypeBusiness,
		Currency:    req.Currency,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		Format:      format,
		RequestedBy: &requestedBy,
	}

	detail, err := h.service.Generate(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.enqueueStatementDocument(r.Context(), detail, OwnerTypeBusiness)

	httputil.Created(w, detail)
}

// ListBusinessStatements handles listing statements for a business.
// GET /api/v1/businesses/statements
func (h *Handler) ListBusinessStatements(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	h.parseFilterParams(r, &filter)

	statements, total, err := h.service.ListBusinessStatements(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, statements, filter.Page, filter.Limit(), total)
}

// GetBusinessStatement handles getting a business's statement.
// GET /api/v1/businesses/statements/{id}
func (h *Handler) GetBusinessStatement(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid statement ID")
		return
	}

	stmt, err := h.service.GetStatement(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if stmt.OwnerID != userID {
		httputil.NotFound(w, "statement not found")
		return
	}

	httputil.Success(w, stmt)
}

// GetBusinessStatementLines handles getting a business's statement lines.
// GET /api/v1/businesses/statements/{id}/lines
func (h *Handler) GetBusinessStatementLines(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid statement ID")
		return
	}

	// First verify ownership
	stmt, err := h.service.GetStatement(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if stmt.OwnerID != userID {
		httputil.NotFound(w, "statement not found")
		return
	}

	lines, err := h.service.GetStatementLines(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, lines)
}

// GetBusinessStatementDetail handles getting a business's statement with lines.
// GET /api/v1/businesses/statements/{id}/detail
func (h *Handler) GetBusinessStatementDetail(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid statement ID")
		return
	}

	detail, err := h.service.GetStatementDetail(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if detail.Statement.OwnerID != userID {
		httputil.NotFound(w, "statement not found")
		return
	}

	httputil.Success(w, detail)
}

// parseFilterParams parses common filter parameters from the request.
func (h *Handler) parseFilterParams(r *http.Request, filter *Filter) {
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := StatementStatus(v)
		filter.Status = &status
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

func (h *Handler) enqueueStatementDocument(ctx context.Context, detail *StatementDetail, ownerType OwnerType) {
	if h.outbox == nil || detail == nil || detail.Statement == nil {
		return
	}
	email, err := h.service.RecipientEmail(ctx, detail.Statement.OwnerID, ownerType)
	if err != nil || email == "" {
		return
	}
	_ = h.service.EnqueueStatementDocumentJob(ctx, h.outbox, detail, email)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "statement not found")
	case errors.Is(err, ErrInvalidDateRange):
		httputil.BadRequest(w, "end date must be after start date")
	case errors.Is(err, ErrFutureDateRange):
		httputil.BadRequest(w, "date range cannot extend into the future")
	case errors.Is(err, ErrNoTransactions):
		httputil.NotFound(w, "no transactions found in the specified period")
	case errors.Is(err, ErrWalletNotFound):
		httputil.NotFound(w, "wallet not found")
	case errors.Is(err, ErrInvalidOwnerType):
		httputil.BadRequest(w, "invalid owner type")
	case errors.Is(err, ErrStatementGenerating):
		httputil.Conflict(w, "statement generation already in progress")
	case errors.Is(err, ErrStatementFailed):
		httputil.InternalError(w, "statement generation failed")
	default:
		httputil.PanicInternalError(err)
	}
}
