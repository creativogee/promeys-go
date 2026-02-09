package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/business"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterBusinessRoutes registers business routes.
func RegisterBusinessRoutes(
	mux *http.ServeMux,
	handler *business.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	business := httputil.Chain(protected, httputil.RequireBusiness())
	businessGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "business", "get"))
	businessList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "business", "list"))

	// --- Public ---
	mux.HandleFunc("POST /api/v1/businesses/register", handler.Register)

	// --- Business profile (requires business auth) ---
	mux.Handle("GET /api/v1/businesses/me", business(http.HandlerFunc(handler.GetMe)))
	mux.Handle("PATCH /api/v1/businesses/me", business(http.HandlerFunc(handler.UpdateMe)))

	// --- Admin (requires business:* permissions) ---
	mux.Handle("GET /api/v1/businesses/{id}", businessGet(http.HandlerFunc(handler.GetByID)))
	mux.Handle("GET /api/v1/businesses", businessList(http.HandlerFunc(handler.List)))

	// --- Admin business subresources (avoid overlapping generic {id} patterns) ---
	mux.Handle("GET /api/v1/admin/businesses/{id}/wallets", businessGet(http.HandlerFunc(handler.GetBusinessWallets)))
	mux.Handle("GET /api/v1/admin/businesses/{id}/transactions", businessGet(http.HandlerFunc(handler.GetBusinessTransactions)))
	mux.Handle("GET /api/v1/admin/businesses/{id}/360", businessGet(http.HandlerFunc(handler.GetBusiness360)))
	mux.Handle("GET /api/v1/admin/businesses/{id}/kyb", businessGet(http.HandlerFunc(handler.GetBusinessKYB)))
}
