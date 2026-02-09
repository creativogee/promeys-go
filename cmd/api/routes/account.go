package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/account"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterAccountRoutes registers chart of accounts routes.
func RegisterAccountRoutes(
	mux *http.ServeMux,
	handler *account.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Read-only routes (any authenticated user)
	mux.Handle("GET /api/v1/accounts", protected(http.HandlerFunc(handler.List)))
	mux.Handle("GET /api/v1/accounts/hierarchy", protected(http.HandlerFunc(handler.GetHierarchy)))
	mux.Handle("GET /api/v1/accounts/{code}", protected(http.HandlerFunc(handler.GetByCode)))

	// Admin-only routes (requires account:* permissions)
	accountCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "account", "create"))
	accountUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "account", "update"))
	accountDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "account", "delete"))

	mux.Handle("POST /api/v1/accounts", accountCreate(http.HandlerFunc(handler.Create)))
	mux.Handle("PATCH /api/v1/accounts/{code}", accountUpdate(http.HandlerFunc(handler.Update)))
	mux.Handle("DELETE /api/v1/accounts/{code}", accountDelete(http.HandlerFunc(handler.Deactivate)))
}
