package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/analytics"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterAnalyticsRoutes registers analytics routes.
func RegisterAnalyticsRoutes(
	mux *http.ServeMux,
	analyticsHandler *analytics.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Internal/authenticated event tracking
	mux.Handle("POST /api/v1/analytics/events",
		protected(http.HandlerFunc(analyticsHandler.TrackEvent)))
	mux.Handle("POST /api/v1/analytics/metrics",
		protected(http.HandlerFunc(analyticsHandler.RecordMetric)))

	// Admin endpoints
	financeGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "get"))

	mux.Handle("GET /api/v1/analytics/events",
		financeGet(http.HandlerFunc(analyticsHandler.ListEvents)))
	mux.Handle("GET /api/v1/analytics/events/{id}",
		financeGet(http.HandlerFunc(analyticsHandler.GetEvent)))
	mux.Handle("GET /api/v1/analytics/events/count",
		financeGet(http.HandlerFunc(analyticsHandler.CountEvents)))
	mux.Handle("GET /api/v1/analytics/metrics",
		financeGet(http.HandlerFunc(analyticsHandler.ListMetrics)))
	mux.Handle("GET /api/v1/analytics/metrics/aggregate",
		financeGet(http.HandlerFunc(analyticsHandler.AggregateMetrics)))

	// Executive KPI dashboard - requires admin permission
	execKPI := httputil.Chain(protected, httputil.RequirePermission(permChecker, "admin", "get"))
	mux.Handle("GET /api/v1/kpi/dashboard",
		execKPI(http.HandlerFunc(analyticsHandler.GetDashboardKPIs)))

	// Finance stats endpoint - requires finance permission
	mux.Handle("GET /api/v1/analytics/finance",
		financeGet(http.HandlerFunc(analyticsHandler.GetFinanceStats)))
}
