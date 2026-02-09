package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/discovery"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterDiscoveryRoutes registers discovery routes.
func RegisterDiscoveryRoutes(
	mux *http.ServeMux,
	discoveryHandler *discovery.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Public endpoints
	mux.HandleFunc("GET /api/v1/discovery/featured", discoveryHandler.ListActiveFeatured)
	mux.HandleFunc("GET /api/v1/discovery/top", discoveryHandler.GetTopBusinesses)

	// Authenticated hybrid search
	mux.Handle("GET /api/v1/discovery/search",
		protected(http.HandlerFunc(discoveryHandler.Search)))
	mux.Handle("GET /api/v1/discovery/nearby",
		protected(http.HandlerFunc(discoveryHandler.DiscoverAtLocation)))

	// Authenticated (for popularity tracking)
	mux.Handle("POST /api/v1/discovery/popularity",
		protected(http.HandlerFunc(discoveryHandler.LogPopularity)))

	// Admin endpoints for featured management (CUD operations)
	// Note: GET /api/v1/discovery/featured handles listing - use ?status=all for admins
	financeGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "get"))
	financeUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "update"))

	mux.Handle("POST /api/v1/discovery/featured",
		financeUpdate(http.HandlerFunc(discoveryHandler.CreateFeatured)))
	mux.Handle("GET /api/v1/discovery/featured/{id}",
		financeGet(http.HandlerFunc(discoveryHandler.GetFeatured)))
	mux.Handle("PATCH /api/v1/discovery/featured/{id}",
		financeUpdate(http.HandlerFunc(discoveryHandler.UpdateFeatured)))
	mux.Handle("DELETE /api/v1/discovery/featured/{id}",
		financeUpdate(http.HandlerFunc(discoveryHandler.DeleteFeatured)))
	mux.Handle("POST /api/v1/discovery/calculate-top",
		financeUpdate(http.HandlerFunc(discoveryHandler.CalculateTopBusinesses)))
}
