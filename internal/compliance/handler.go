package compliance

import (
	"errors"
	"net/http"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler provides HTTP handlers for compliance operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new compliance handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ListAMLAlerts handles listing AML alerts.
// GET /api/v1/aml/alerts
func (h *Handler) ListAMLAlerts(w http.ResponseWriter, r *http.Request) {
	filter := DefaultAMLAlertFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("severity"); v != "" {
		filter.Severity = &v
	}
	if v := r.URL.Query().Get("alert_type"); v != "" {
		filter.AlertType = &v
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

	alerts, total, err := h.service.ListAMLAlerts(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, alerts, filter.Page, filter.Limit(), total)
}

// GetAMLAlert handles getting an AML alert by ID.
// GET /api/v1/aml/alerts/{id}
func (h *Handler) GetAMLAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	alert, err := h.service.GetAMLAlert(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, alert)
}

// AssignAMLAlert handles assigning an AML alert.
// POST /api/v1/aml/alerts/{id}/assign
func (h *Handler) AssignAMLAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	var req struct {
		AssignedTo string `json:"assigned_to"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := AssignAlertParams{
		AlertID:    id,
		AssignedTo: req.AssignedTo,
	}

	alert, err := h.service.AssignAMLAlert(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, alert)
}

// ResolveAMLAlert handles resolving an AML alert.
// POST /api/v1/aml/alerts/{id}/resolve
func (h *Handler) ResolveAMLAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	var req struct {
		Status     string `json:"status"`
		Resolution string `json:"resolution"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	params := ResolveAlertParams{
		AlertID:    id,
		Status:     req.Status,
		Resolution: req.Resolution,
		ResolvedBy: userID,
	}

	alert, err := h.service.ResolveAMLAlert(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, alert)
}

// ListSanctionsHits handles listing sanctions hits.
// GET /api/v1/compliance/sanctions-hits
func (h *Handler) ListSanctionsHits(w http.ResponseWriter, r *http.Request) {
	filter := DefaultSanctionsHitFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("list_name"); v != "" {
		filter.ListName = &v
	}
	if v := r.URL.Query().Get("screening_type"); v != "" {
		filter.ScreeningType = &v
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

	hits, total, err := h.service.ListSanctionsHits(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, hits, filter.Page, filter.Limit(), total)
}

// GetSanctionsHit handles getting a sanctions hit by ID.
// GET /api/v1/compliance/sanctions-hits/{id}
func (h *Handler) GetSanctionsHit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "hit id is required")
		return
	}

	hit, err := h.service.GetSanctionsHit(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, hit)
}

// ClearSanctionsHit handles clearing a sanctions hit.
// POST /api/v1/compliance/sanctions-hits/{id}/clear
func (h *Handler) ClearSanctionsHit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "hit id is required")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	hit, err := h.service.ClearSanctionsHit(r.Context(), id, userID, req.Reason)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, hit)
}

// ListFraudAlerts handles listing fraud alerts.
// GET /api/v1/risk/fraud-queue
func (h *Handler) ListFraudAlerts(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFraudAlertFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("severity"); v != "" {
		filter.Severity = &v
	}
	if v := r.URL.Query().Get("alert_type"); v != "" {
		filter.AlertType = &v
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

	alerts, total, err := h.service.ListFraudAlerts(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, alerts, filter.Page, filter.Limit(), total)
}

// GetFraudAlert handles getting a fraud alert by ID.
// GET /api/v1/risk/fraud-queue/{id}
func (h *Handler) GetFraudAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	alert, err := h.service.GetFraudAlert(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, alert)
}

// AssignFraudAlert handles assigning a fraud alert.
// POST /api/v1/risk/fraud-queue/{id}/assign
func (h *Handler) AssignFraudAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	var req struct {
		AssignedTo string `json:"assigned_to"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := AssignAlertParams{
		AlertID:    id,
		AssignedTo: req.AssignedTo,
	}

	alert, err := h.service.AssignFraudAlert(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, alert)
}

// ResolveFraudAlert handles resolving a fraud alert.
// POST /api/v1/risk/fraud-queue/{id}/resolve
func (h *Handler) ResolveFraudAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	var req struct {
		Status     string `json:"status"`
		Resolution string `json:"resolution"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	params := ResolveAlertParams{
		AlertID:    id,
		Status:     req.Status,
		Resolution: req.Resolution,
		ResolvedBy: userID,
	}

	alert, err := h.service.ResolveFraudAlert(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, alert)
}

// GetComplianceStats handles getting compliance statistics.
// GET /api/v1/compliance/stats
func (h *Handler) GetComplianceStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetComplianceStats(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, stats)
}

// EscalateAMLAlert handles escalating an AML alert.
// POST /api/v1/aml/alerts/{id}/escalate
func (h *Handler) EscalateAMLAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "alert id is required")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	alert, err := h.service.EscalateAMLAlert(r.Context(), id, userID, req.Reason)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]interface{}{
		"case_id": id,
		"alert":   alert,
	})
}

// EscalateSanctionsHit handles escalating a sanctions hit.
// POST /api/v1/compliance/sanctions-hits/{id}/escalate
func (h *Handler) EscalateSanctionsHit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "hit id is required")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	hit, err := h.service.EscalateSanctionsHit(r.Context(), id, userID, req.Reason)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, hit)
}

// ListAMLRules handles listing AML rules.
// GET /api/v1/aml/rules
func (h *Handler) ListAMLRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.service.ListAMLRules(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, rules)
}

// ListPEPMatches handles listing PEP matches.
// GET /api/v1/compliance/pep-matches
func (h *Handler) ListPEPMatches(w http.ResponseWriter, r *http.Request) {
	matches, err := h.service.ListPEPMatches(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, matches)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrAMLAlertNotFound):
		httputil.NotFound(w, "aml alert not found")
	case errors.Is(err, ErrSanctionsHitNotFound):
		httputil.NotFound(w, "sanctions hit not found")
	case errors.Is(err, ErrFraudAlertNotFound):
		httputil.NotFound(w, "fraud alert not found")
	case errors.Is(err, ErrInvalidStatus):
		httputil.BadRequest(w, "invalid alert status")
	case errors.Is(err, ErrAlertAlreadyResolved):
		httputil.BadRequest(w, "alert already resolved")
	case errors.Is(err, ErrUnauthorizedAction):
		httputil.Forbidden(w, "unauthorized to perform this action")
	default:
		httputil.PanicInternalError(err)
	}
}

// ListComplianceCases handles listing compliance cases.
// GET /api/v1/compliance/cases
func (h *Handler) ListComplianceCases(w http.ResponseWriter, r *http.Request) {
	filter := DefaultComplianceCaseFilter()

	if v := r.URL.Query().Get("case_type"); v != "" {
		filter.CaseType = &v
	}
	if v := r.URL.Query().Get("priority"); v != "" {
		filter.Priority = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("subject_id"); v != "" {
		filter.SubjectID = &v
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

	cases, total, err := h.service.ListComplianceCases(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, cases, filter.Page, filter.Limit(), total)
}

// GetComplianceCase handles getting a compliance case by ID.
// GET /api/v1/compliance/cases/{id}
func (h *Handler) GetComplianceCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "case id is required")
		return
	}

	c, err := h.service.GetComplianceCase(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, c)
}

// CreateComplianceCase handles creating a compliance case.
// POST /api/v1/compliance/cases
func (h *Handler) CreateComplianceCase(w http.ResponseWriter, r *http.Request) {
	var params CreateComplianceCaseParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	c, err := h.service.CreateComplianceCase(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, c)
}

// UpdateComplianceCase handles updating a compliance case.
// PATCH /api/v1/compliance/cases/{id}
func (h *Handler) UpdateComplianceCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "case id is required")
		return
	}

	var params UpdateComplianceCaseParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	c, err := h.service.UpdateComplianceCase(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, c)
}

// ListSTRRecords handles listing STR records.
// GET /api/v1/compliance/strs
func (h *Handler) ListSTRRecords(w http.ResponseWriter, r *http.Request) {
	filter := DefaultSTRRecordFilter()

	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("customer_id"); v != "" {
		filter.CustomerID = &v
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

	records, total, err := h.service.ListSTRRecords(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, records, filter.Page, filter.Limit(), total)
}

// GetSTRRecord handles getting an STR record by ID.
// GET /api/v1/compliance/strs/{id}
func (h *Handler) GetSTRRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "str id is required")
		return
	}

	record, err := h.service.GetSTRRecord(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, record)
}

// CreateSTRRecord handles creating an STR record.
// POST /api/v1/compliance/strs
func (h *Handler) CreateSTRRecord(w http.ResponseWriter, r *http.Request) {
	var params CreateSTRParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	record, err := h.service.CreateSTRRecord(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, record)
}

// SubmitSTR handles submitting an STR.
// POST /api/v1/compliance/strs/{id}/submit
func (h *Handler) SubmitSTR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "str id is required")
		return
	}

	userID := httputil.GetUserID(r.Context())

	params := SubmitSTRParams{
		SubmittedBy: userID,
	}

	record, err := h.service.SubmitSTR(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, record)
}

// CloseSTR handles closing an STR.
// POST /api/v1/compliance/strs/{id}/close
func (h *Handler) CloseSTR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "str id is required")
		return
	}

	var req struct {
		ClosureReason string `json:"closure_reason"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	userID := httputil.GetUserID(r.Context())

	params := CloseSTRParams{
		ClosureReason: req.ClosureReason,
		ClosedBy:      userID,
	}

	record, err := h.service.CloseSTR(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, record)
}
