package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/audit"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterAuditRoutes registers audit routes (admin only).
func RegisterAuditRoutes(
	mux *http.ServeMux,
	handler *audit.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin audit routes (requires audit:* permissions)
	auditGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "audit", "get"))
	auditList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "audit", "list"))

	// Database audit log endpoints (populated by database triggers)
	mux.Handle("GET /api/v1/audits/database", auditList(http.HandlerFunc(handler.ListDatabaseAuditLogs)))
	mux.Handle("GET /api/v1/audits/database/{id}", auditGet(http.HandlerFunc(handler.GetDatabaseAuditLog)))
	mux.Handle("GET /api/v1/audits/database/record/{table}/{record_id}", auditGet(http.HandlerFunc(handler.GetRecordAuditHistory)))

	// Application audit log endpoints (application-level events)
	mux.Handle("GET /api/v1/audits/app", auditList(http.HandlerFunc(handler.ListAppAuditLogs)))
	mux.Handle("GET /api/v1/audits/app/{id}", auditGet(http.HandlerFunc(handler.GetAppAuditLog)))

	// Console audit endpoint (accepts audit envelopes from promeys-console)
	// Requires audit:create permission
	auditCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "audit", "create"))
	mux.Handle("POST /api/v1/audits/console", auditCreate(http.HandlerFunc(handler.CreateConsoleAudit)))
}
