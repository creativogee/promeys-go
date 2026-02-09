package report

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for report operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new report handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GenerateReport handles report generation requests.
func (h *Handler) GenerateReport(w http.ResponseWriter, r *http.Request) {
	var params GenerateReportParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Set requested_by from auth context
	userID := httputil.GetUserID(r.Context())
	if userID != "" {
		params.RequestedBy = userID
	}

	report, err := h.service.GenerateReport(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, report)
}

// GetReport handles getting a report by ID.
func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid report id")
		return
	}

	report, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, report)
}

// GetReportByReference handles getting a report by reference.
func (h *Handler) GetReportByReference(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	report, err := h.service.GetByReference(r.Context(), reference)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, report)
}

// ListReports handles listing reports with filters.
func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("report_type"); v != "" {
		rt := ReportType(v)
		filter.ReportType = &rt
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := ReportStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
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
	if v := r.URL.Query().Get("requested_by"); v != "" {
		filter.RequestedBy = &v
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	reports, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, reports, filter.Page, filter.Limit(), total)
}

// GetTrialBalance handles getting a trial balance report.
func (h *Handler) GetTrialBalance(w http.ResponseWriter, r *http.Request) {
	fromDate, toDate, err := parseDateRange(r)
	if err != nil {
		httputil.BadRequest(w, err.Error())
		return
	}

	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	trialBalance, err := h.service.GetTrialBalance(r.Context(), fromDate, toDate, currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, trialBalance)
}

// GetBalanceSheet handles getting a balance sheet report.
func (h *Handler) GetBalanceSheet(w http.ResponseWriter, r *http.Request) {
	asOfDateStr := r.URL.Query().Get("as_of_date")
	var asOfDate time.Time
	if asOfDateStr != "" {
		var err error
		asOfDate, err = time.Parse(time.RFC3339, asOfDateStr)
		if err != nil {
			httputil.BadRequest(w, "invalid as_of_date format")
			return
		}
	} else {
		asOfDate = time.Now()
	}

	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	balanceSheet, err := h.service.GetBalanceSheet(r.Context(), asOfDate, currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, balanceSheet)
}

// GetIncomeStatement handles getting an income statement report.
func (h *Handler) GetIncomeStatement(w http.ResponseWriter, r *http.Request) {
	fromDate, toDate, err := parseDateRange(r)
	if err != nil {
		httputil.BadRequest(w, err.Error())
		return
	}

	currency := r.URL.Query().Get("currency")
	if currency == "" {
		currency = "NGN"
	}

	incomeStatement, err := h.service.GetIncomeStatement(r.Context(), fromDate, toDate, currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, incomeStatement)
}

// GetTransactionVolume handles getting a transaction volume report.
func (h *Handler) GetTransactionVolume(w http.ResponseWriter, r *http.Request) {
	fromDate, toDate, err := parseDateRange(r)
	if err != nil {
		httputil.BadRequest(w, err.Error())
		return
	}

	report, err := h.service.GetTransactionVolumeReport(r.Context(), fromDate, toDate)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, report)
}

// parseDateRange parses from_date and to_date query parameters.
func parseDateRange(r *http.Request) (time.Time, time.Time, error) {
	fromDateStr := r.URL.Query().Get("from_date")
	toDateStr := r.URL.Query().Get("to_date")

	if fromDateStr == "" || toDateStr == "" {
		return time.Time{}, time.Time{}, errors.New("from_date and to_date are required")
	}

	fromDate, err := time.Parse(time.RFC3339, fromDateStr)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid from_date format")
	}

	toDate, err := time.Parse(time.RFC3339, toDateStr)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid to_date format")
	}

	return fromDate, toDate, nil
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrReportNotFound):
		httputil.NotFound(w, "report not found")
	case errors.Is(err, ErrTrialBalanceImbalanced):
		httputil.BadRequest(w, "trial balance is not balanced - cannot generate financial statement")
	case errors.Is(err, ErrInvalidReportType):
		httputil.BadRequest(w, "invalid report type")
	case errors.Is(err, ErrInvalidDateRange):
		httputil.BadRequest(w, "invalid date range")
	case errors.Is(err, ErrReportGenerationFailed):
		httputil.InternalError(w, "report generation failed")
	default:
		httputil.PanicInternalError(err)
	}
}
