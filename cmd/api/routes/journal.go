package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/journal"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterJournalRoutes registers journal routes (admin only).
func RegisterJournalRoutes(
	mux *http.ServeMux,
	handler *journal.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin journal routes (requires journal:* permissions)
	journalGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "journal", "get"))
	journalList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "journal", "list"))

	mux.Handle("GET /api/v1/journals/entries", journalList(http.HandlerFunc(handler.ListEntries)))
	mux.Handle("GET /api/v1/journals/entries/{id}", journalGet(http.HandlerFunc(handler.GetEntry)))
	mux.Handle("GET /api/v1/journals/entries/{id}/lines", journalGet(http.HandlerFunc(handler.GetLines)))
	// Use separate /lookup/ path to avoid conflict with /{id}/lines pattern
	mux.Handle("GET /api/v1/journals/lookup/reference/{reference}", journalGet(http.HandlerFunc(handler.GetEntryByReference)))
	// Journal trace endpoint
	mux.Handle("GET /api/v1/journals/entries/{id}/trace", journalGet(http.HandlerFunc(handler.TraceEntry)))
}
