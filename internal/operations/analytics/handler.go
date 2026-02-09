package analytics

import (
	"errors"
	"net/http"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for analytics operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new analytics handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// TrackEvent handles tracking an analytics event.
func (h *Handler) TrackEvent(w http.ResponseWriter, r *http.Request) {
	var params CreateEventParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Get user info from context if available
	userID := httputil.GetUserID(r.Context())
	if userID != "" && params.UserID == nil {
		params.UserID = &userID
	}

	// Get IP and user agent from request
	if params.IPAddress == nil {
		ip := r.RemoteAddr
		params.IPAddress = &ip
	}
	if params.UserAgent == nil {
		ua := r.UserAgent()
		params.UserAgent = &ua
	}

	event, err := h.service.TrackEvent(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, event)
}

// GetEvent handles getting an event by ID.
func (h *Handler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "event id is required")
		return
	}

	event, err := h.service.GetEvent(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, event)
}

// ListEvents handles listing events with filters.
func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	filter := DefaultEventFilter()

	if v := r.URL.Query().Get("event_type"); v != "" {
		filter.EventType = &v
	}
	if v := r.URL.Query().Get("event_category"); v != "" {
		cat := EventCategory(v)
		filter.EventCategory = &cat
	}
	if v := r.URL.Query().Get("user_id"); v != "" {
		filter.UserID = &v
	}
	if v := r.URL.Query().Get("session_id"); v != "" {
		filter.SessionID = &v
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

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	events, total, err := h.service.ListEvents(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, events, filter.Page, filter.Limit(), total)
}

// CountEvents handles counting events by type.
func (h *Handler) CountEvents(w http.ResponseWriter, r *http.Request) {
	eventType := r.URL.Query().Get("event_type")
	if eventType == "" {
		httputil.BadRequest(w, "event_type is required")
		return
	}

	country := r.URL.Query().Get("country")
	if country == "" {
		httputil.BadRequest(w, "country is required")
		return
	}

	fromStr := r.URL.Query().Get("from_date")
	toStr := r.URL.Query().Get("to_date")

	from := time.Now().AddDate(0, 0, -30) // Default to last 30 days
	to := time.Now()

	if fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = t
		}
	}

	count, err := h.service.CountEventsByType(r.Context(), eventType, country, from, to)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, EventCountResult{
		EventType: eventType,
		Country:   country,
		Count:     count,
	})
}

// RecordMetric handles recording a metric.
func (h *Handler) RecordMetric(w http.ResponseWriter, r *http.Request) {
	var params CreateMetricParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	metric, err := h.service.RecordMetric(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, metric)
}

// ListMetrics handles listing metrics with filters.
func (h *Handler) ListMetrics(w http.ResponseWriter, r *http.Request) {
	filter := DefaultMetricFilter()

	if v := r.URL.Query().Get("metric_name"); v != "" {
		filter.MetricName = &v
	}
	if v := r.URL.Query().Get("metric_type"); v != "" {
		mt := MetricType(v)
		filter.MetricType = &mt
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

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	metrics, total, err := h.service.ListMetrics(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, metrics, filter.Page, filter.Limit(), total)
}

// AggregateMetrics handles aggregating metrics.
func (h *Handler) AggregateMetrics(w http.ResponseWriter, r *http.Request) {
	metricName := r.URL.Query().Get("metric_name")
	if metricName == "" {
		httputil.BadRequest(w, "metric_name is required")
		return
	}

	country := r.URL.Query().Get("country")
	if country == "" {
		httputil.BadRequest(w, "country is required")
		return
	}

	fromStr := r.URL.Query().Get("from_date")
	toStr := r.URL.Query().Get("to_date")

	from := time.Now().AddDate(0, 0, -30) // Default to last 30 days
	to := time.Now()

	if fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = t
		}
	}

	agg, err := h.service.AggregateMetrics(r.Context(), metricName, country, from, to)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, agg)
}

// GetDashboardKPIs handles getting executive dashboard KPIs.
// GET /api/v1/kpi/dashboard
func (h *Handler) GetDashboardKPIs(w http.ResponseWriter, r *http.Request) {
	kpis, err := h.service.GetDashboardKPIs(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, kpis)
}

// GetFinanceStats handles getting finance-specific statistics.
// GET /api/v1/analytics/finance?period_start=YYYY-MM-DD&period_end=YYYY-MM-DD
//
// Phase 5: period_start / period_end are accepted as plain dates (YYYY-MM-DD).
// The repository scopes by je.posting_date (the accounting date), so dates are
// the natural unit and unambiguous for finance teams. RFC3339 timestamps are
// still accepted for backward compatibility.
func (h *Handler) GetFinanceStats(w http.ResponseWriter, r *http.Request) {
	periodEnd := time.Now()
	periodStart := periodEnd.AddDate(0, 0, -30)

	if v := r.URL.Query().Get("period_start"); v != "" {
		if t, ok := parsePeriodDate(v); ok {
			periodStart = t
		}
	}
	if v := r.URL.Query().Get("period_end"); v != "" {
		if t, ok := parsePeriodDate(v); ok {
			periodEnd = t
		}
	}

	stats, err := h.service.GetFinanceStats(r.Context(), periodStart, periodEnd)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, stats)
}

// parsePeriodDate accepts YYYY-MM-DD or RFC3339 (back-compat). The repository
// queries cast both to ::date, so the time-of-day component is irrelevant.
func parsePeriodDate(v string) (time.Time, bool) {
	if t, err := time.Parse("2006-01-02", v); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrEventNotFound):
		httputil.NotFound(w, "event not found")
	case errors.Is(err, ErrMetricNotFound):
		httputil.NotFound(w, "metric not found")
	case errors.Is(err, ErrInvalidMetricType):
		httputil.BadRequest(w, "invalid metric type")
	default:
		httputil.PanicInternalError(err)
	}
}
