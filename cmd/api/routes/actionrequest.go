package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/actionrequest"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterActionRequestRoutes registers action request (maker-checker) routes (admin only).
func RegisterActionRequestRoutes(
	mux *http.ServeMux,
	handler *actionrequest.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin action request routes (requires action_request:* permissions)
	actionRequestCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "action_request", "create"))
	actionRequestList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "action_request", "list"))
	actionRequestGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "action_request", "get"))
	actionRequestApprove := httputil.Chain(protected, httputil.RequirePermission(permChecker, "action_request", "approve"))
	actionRequestDecline := httputil.Chain(protected, httputil.RequirePermission(permChecker, "action_request", "decline"))
	actionRequestCancel := httputil.Chain(protected, httputil.RequirePermission(permChecker, "action_request", "cancel"))

	// Action request CRUD
	mux.Handle("POST /api/v1/action-requests", actionRequestCreate(http.HandlerFunc(handler.Create)))
	mux.Handle("GET /api/v1/action-requests", actionRequestList(http.HandlerFunc(handler.List)))
	mux.Handle("GET /api/v1/action-requests/summary", actionRequestGet(http.HandlerFunc(handler.GetSummary)))
	mux.Handle("GET /api/v1/action-requests/pending-for-checker", actionRequestGet(http.HandlerFunc(handler.ListPendingForChecker)))
	mux.Handle("GET /api/v1/action-requests/{request_id}", actionRequestGet(http.HandlerFunc(handler.Get)))

	// Action request lifecycle
	mux.Handle("POST /api/v1/action-requests/{request_id}/approve", actionRequestApprove(http.HandlerFunc(handler.Approve)))
	mux.Handle("POST /api/v1/action-requests/{request_id}/decline", actionRequestDecline(http.HandlerFunc(handler.Decline)))
	mux.Handle("DELETE /api/v1/action-requests/{request_id}", actionRequestCancel(http.HandlerFunc(handler.Cancel)))
}
