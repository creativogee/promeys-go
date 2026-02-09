package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/health"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterHealthRoutes registers system health monitoring routes.
func RegisterHealthRoutes(
	mux *http.ServeMux,
	handler *health.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// System health endpoint - requires system:monitor permission
	sysHealth := httputil.Chain(protected, httputil.RequirePermission(permChecker, "system", "monitor"))
	mux.Handle("GET /api/v1/system/health", sysHealth(http.HandlerFunc(handler.GetSystemHealth)))

	// Queue metrics endpoint - requires system:monitor permission
	queueMetrics := httputil.Chain(protected, httputil.RequirePermission(permChecker, "system", "monitor"))
	mux.Handle("GET /api/v1/queues/metrics", queueMetrics(http.HandlerFunc(handler.GetQueueMetrics)))
}
