package audit

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for audit operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new audit handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// --- Database Audit Log Endpoints ---

// ListDatabaseAuditLogs handles listing database audit logs (admin).
func (h *Handler) ListDatabaseAuditLogs(w http.ResponseWriter, r *http.Request) {
	filter := DefaultDatabaseAuditFilter()

	if v := r.URL.Query().Get("table_name"); v != "" {
		filter.TableName = &v
	}
	if v := r.URL.Query().Get("operation"); v != "" {
		op := Operation(v)
		filter.Operation = &op
	}
	if v := r.URL.Query().Get("record_id"); v != "" {
		filter.RecordID = &v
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

	logs, total, err := h.service.ListDatabaseAuditLogs(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, logs, filter.Page, filter.Limit(), total)
}

// GetDatabaseAuditLog handles getting a database audit log entry (admin).
func (h *Handler) GetDatabaseAuditLog(w http.ResponseWriter, r *http.Request) {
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

	log, err := h.service.GetDatabaseAuditLog(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, log)
}

// GetRecordAuditHistory handles getting audit history for a specific record (admin).
func (h *Handler) GetRecordAuditHistory(w http.ResponseWriter, r *http.Request) {
	tableName := r.PathValue("table")
	recordID := r.PathValue("record_id")

	if tableName == "" || recordID == "" {
		httputil.BadRequest(w, "table and record_id are required")
		return
	}

	logs, err := h.service.ListDatabaseAuditLogsByRecord(r.Context(), tableName, recordID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, logs)
}

// --- Application Audit Log Endpoints ---

// ListAppAuditLogs handles listing application audit logs (admin).
func (h *Handler) ListAppAuditLogs(w http.ResponseWriter, r *http.Request) {
	filter := DefaultAppAuditFilter()

	if v := r.URL.Query().Get("action"); v != "" {
		action := Action(v)
		filter.Action = &action
	}
	if v := r.URL.Query().Get("severity"); v != "" {
		severity := Severity(v)
		filter.Severity = &severity
	}
	if v := r.URL.Query().Get("actor_id"); v != "" {
		filter.ActorID = &v
	}
	if v := r.URL.Query().Get("actor_type"); v != "" {
		filter.ActorType = &v
	}
	if v := r.URL.Query().Get("target_id"); v != "" {
		filter.TargetID = &v
	}
	if v := r.URL.Query().Get("target_type"); v != "" {
		filter.TargetType = &v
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

	logs, total, err := h.service.ListAppAuditLogs(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, logs, filter.Page, filter.Limit(), total)
}

// GetAppAuditLog handles getting an application audit log entry (admin).
func (h *Handler) GetAppAuditLog(w http.ResponseWriter, r *http.Request) {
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

	log, err := h.service.GetAppAuditLog(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, log)
}

// CreateConsoleAuditRequest represents the request body for creating a console audit log.
type CreateConsoleAuditRequest struct {
	Timestamp       time.Time       `json:"timestamp"`
	ActionID        string          `json:"action_id"`
	Module          string          `json:"module"`
	Actor           ConsoleActor    `json:"actor"`
	Target          ConsoleTarget   `json:"target"`
	Before          json.RawMessage `json:"before,omitempty"`
	After           json.RawMessage `json:"after,omitempty"`
	Reason          ConsoleReason   `json:"reason"`
	Context         ConsoleContext  `json:"context"`
	RequestID       string          `json:"request_id"`
	ActionRequestID *string         `json:"action_request_id,omitempty"`
}

// CreateConsoleAudit handles creating a console audit log entry.
// This endpoint is called by the promeys-console to log privileged actions.
func (h *Handler) CreateConsoleAudit(w http.ResponseWriter, r *http.Request) {
	var req CreateConsoleAuditRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := CreateConsoleAuditParams{
		ActionID:        req.ActionID,
		Module:          req.Module,
		ActorID:         req.Actor.ID,
		ActorEmail:      req.Actor.Email,
		ActorType:       req.Actor.Type,
		ActorRoles:      req.Actor.Roles,
		TargetType:      req.Target.Type,
		TargetID:        req.Target.ID,
		BeforeState:     req.Before,
		AfterState:      req.After,
		ReasonCode:      req.Reason.Code,
		ReasonText:      req.Reason.Text,
		IPAddress:       req.Context.IPAddress,
		UserAgent:       req.Context.UserAgent,
		SessionID:       req.Context.SessionID,
		RequestID:       req.RequestID,
		ActionRequestID: req.ActionRequestID,
	}

	if err := h.service.LogConsoleAudit(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, map[string]string{"message": "console audit logged"})
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "audit log entry not found")
	case errors.Is(err, ErrInvalidAction):
		httputil.BadRequest(w, "invalid audit action")
	case errors.Is(err, ErrInvalidSeverity):
		httputil.BadRequest(w, "invalid audit severity")
	default:
		httputil.PanicInternalError(err)
	}
}
