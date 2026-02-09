package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/platform/sse"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterSSERoutes registers Server-Sent Events routes.
func RegisterSSERoutes(
	mux *http.ServeMux,
	handler *sse.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// SSE connect endpoint - requires authentication (token via header or access_token query for EventSource)
	// Note: Relaxed from system:monitor to any valid auth. Per-channel ACLs can be added later if needed.
	sseConnect := httputil.Chain(
		httputil.BearerFallbackFromQuery("access_token"),
		protected,
	)
	mux.Handle("GET /api/v1/sse/connect", sseConnect(http.HandlerFunc(handler.Connect)))

	// SSE stats endpoint - admin only
	sseStats := httputil.Chain(protected, httputil.RequirePermission(permChecker, "system", "admin"))
	mux.Handle("GET /api/v1/sse/stats", sseStats(http.HandlerFunc(handler.GetStats)))

	// SSE publish endpoint - internal use only (requires admin permission)
	ssePublish := httputil.Chain(protected, httputil.RequirePermission(permChecker, "system", "admin"))
	mux.Handle("POST /api/v1/sse/publish", ssePublish(http.HandlerFunc(handler.Publish)))
}
