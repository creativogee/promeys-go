package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/posting"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterPostingRoutes registers posting rule routes (admin only).
func RegisterPostingRoutes(
	mux *http.ServeMux,
	handler *posting.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin posting rule routes (requires posting:* permissions)
	postingCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "posting", "create"))
	postingList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "posting", "list"))
	postingGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "posting", "get"))
	postingUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "posting", "update"))

	mux.Handle("GET /api/v1/postings/rules", postingList(http.HandlerFunc(handler.ListRules)))
	mux.Handle("GET /api/v1/postings/rules/{id}", postingGet(http.HandlerFunc(handler.GetRule)))
	mux.Handle("POST /api/v1/postings/rules", postingCreate(http.HandlerFunc(handler.CreateRule)))
	mux.Handle("PATCH /api/v1/postings/rules/{id}", postingUpdate(http.HandlerFunc(handler.UpdateRule)))
}
