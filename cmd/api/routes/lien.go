package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/lien"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterLienRoutes registers lien routes (admin only).
func RegisterLienRoutes(
	mux *http.ServeMux,
	handler *lien.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin lien routes (requires lien:* permissions)
	lienCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "lien", "create"))
	lienList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "lien", "list"))
	lienGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "lien", "get"))
	lienUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "lien", "update"))

	// Lien management routes
	mux.Handle("POST /api/v1/liens", lienCreate(http.HandlerFunc(handler.PlaceLien)))
	mux.Handle("GET /api/v1/liens", lienList(http.HandlerFunc(handler.ListLiens)))
	mux.Handle("GET /api/v1/liens/{id}", lienGet(http.HandlerFunc(handler.GetLien)))
	// Use /lookup/ to avoid conflict with /{id}/release pattern
	mux.Handle("GET /api/v1/liens/lookup/reference/{reference}", lienGet(http.HandlerFunc(handler.GetLienByReference)))
	mux.Handle("POST /api/v1/liens/{id}/release", lienUpdate(http.HandlerFunc(handler.ReleaseLien)))
	mux.Handle("PATCH /api/v1/liens/{id}/extend", lienUpdate(http.HandlerFunc(handler.ExtendLien)))

	// Wallet lien routes
	mux.Handle("GET /api/v1/wallets/{id}/liens", lienList(http.HandlerFunc(handler.ListWalletLiens)))
	mux.Handle("GET /api/v1/wallets/{id}/liens/summary", lienGet(http.HandlerFunc(handler.GetWalletLienSummary)))

	// Admin global lien routes
	mux.Handle("GET /api/v1/admin/liens/summary", lienGet(http.HandlerFunc(handler.GetGlobalSummary)))
	mux.Handle("GET /api/v1/admin/liens", lienList(http.HandlerFunc(handler.ListGlobalLiens)))
}
