package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/reconciliation"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterReconciliationRoutes registers reconciliation routes (admin only).
func RegisterReconciliationRoutes(
	mux *http.ServeMux,
	handler *reconciliation.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin reconciliation routes (requires reconciliation:* permissions)
	reconciliationCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "reconciliation", "create"))
	reconciliationList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "reconciliation", "list"))
	reconciliationGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "reconciliation", "get"))
	reconciliationUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "reconciliation", "update"))

	// Session management routes
	mux.Handle("POST /api/v1/reconciliations/sessions", reconciliationCreate(http.HandlerFunc(handler.CreateSession)))
	mux.Handle("GET /api/v1/reconciliations/sessions", reconciliationList(http.HandlerFunc(handler.ListSessions)))
	mux.Handle("GET /api/v1/reconciliations/sessions/{id}", reconciliationGet(http.HandlerFunc(handler.GetSession)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/import", reconciliationUpdate(http.HandlerFunc(handler.ImportInternalTransactions)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/import-external", reconciliationUpdate(http.HandlerFunc(handler.ImportExternalTransactions)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/auto-match", reconciliationUpdate(http.HandlerFunc(handler.RunAutoMatch)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/complete", reconciliationUpdate(http.HandlerFunc(handler.CompleteSession)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/cancel", reconciliationUpdate(http.HandlerFunc(handler.CancelSession)))
	mux.Handle("GET /api/v1/reconciliations/sessions/{id}/items", reconciliationList(http.HandlerFunc(handler.ListItems)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/items/match", reconciliationUpdate(http.HandlerFunc(handler.ManualMatch)))
	mux.Handle("POST /api/v1/reconciliations/sessions/{id}/approve", reconciliationUpdate(http.HandlerFunc(handler.ApproveMatches)))
	mux.Handle("GET /api/v1/reconciliations/sessions/{id}/summary", reconciliationGet(http.HandlerFunc(handler.GetSummary)))

	// Item-level routes
	mux.Handle("POST /api/v1/reconciliations/items/{id}/unmatch", reconciliationUpdate(http.HandlerFunc(handler.UnmatchItem)))
	mux.Handle("POST /api/v1/reconciliations/items/{id}/exception", reconciliationUpdate(http.HandlerFunc(handler.MarkException)))
}
